package handlers

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"frontendmaster.com/reelingit/data"
	"frontendmaster.com/reelingit/models"
	"frontendmaster.com/reelingit/token"
	"github.com/go-webauthn/webauthn/protocol/webauthncbor"
	"github.com/go-webauthn/webauthn/protocol/webauthncose"
	"github.com/go-webauthn/webauthn/webauthn"
)

const testOrigin = "http://localhost:9835"

// fakePasskeys holds one passkey, which belongs to testUser.
type fakePasskeys struct{ passkey webauthn.Credential }

func (f *fakePasskeys) GetPasskeyUser(id int) (models.PasskeyUser, error) {
	if id != testUser.ID {
		return models.PasskeyUser{}, data.ErrUserNotFound
	}
	return models.PasskeyUser{User: testUser, Passkeys: []webauthn.Credential{f.passkey}}, nil
}

func (f *fakePasskeys) SavePasskey(userID int, passkey webauthn.Credential) error {
	f.passkey = passkey
	return nil
}

// assertion plays the part of the user's device: it signs the challenge like a real authenticator.
func assertion(t *testing.T, key *ecdsa.PrivateKey, challenge, origin, userHandle string, flags, counter byte) string {
	t.Helper()
	b64 := base64.RawURLEncoding.EncodeToString
	clientData, _ := json.Marshal(map[string]string{"type": "webauthn.get", "challenge": challenge, "origin": origin})
	domain := sha256.Sum256([]byte("localhost"))
	authData := append(domain[:], flags, 0, 0, 0, counter)
	clientHash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(authData[:len(authData):len(authData)], clientHash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, key, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	id := b64([]byte("test-passkey"))
	body, _ := json.Marshal(map[string]any{
		"id": id, "rawId": id, "type": "public-key",
		"response": map[string]string{
			"clientDataJSON": b64(clientData), "authenticatorData": b64(authData),
			"signature": b64(signature), "userHandle": b64([]byte(userHandle)),
		},
	})
	return string(body)
}

func TestPasskeyLogin(t *testing.T) {
	newKey := func() *ecdsa.PrivateKey {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	key := newKey()
	point, err := key.PublicKey.Bytes() // 0x04, then X and Y
	if err != nil {
		t.Fatal(err)
	}
	publicKey, err := webauthncbor.Marshal(webauthncose.EC2PublicKeyData{
		PublicKeyData: webauthncose.PublicKeyData{KeyType: int64(webauthncose.EllipticKey), Algorithm: int64(webauthncose.AlgES256)},
		Curve:         int64(webauthncose.P256), XCoord: point[1:33], YCoord: point[33:],
	})
	if err != nil {
		t.Fatal(err)
	}

	store := &fakePasskeys{webauthn.Credential{ID: []byte("test-passkey"), PublicKey: publicKey}}
	h, err := NewPasskeyHandler(store, newTestAccountHandler(t), "localhost", testOrigin)
	if err != nil {
		t.Fatal(err)
	}
	begin := func() (challenge string, cookie *http.Cookie) {
		rec := httptest.NewRecorder()
		h.BeginLogin(rec, httptest.NewRequest(http.MethodPost, "/", nil))
		var options struct{ Challenge string }
		if err := json.Unmarshal(rec.Body.Bytes(), &options); err != nil || options.Challenge == "" {
			t.Fatalf("begin: %d %s", rec.Code, rec.Body)
		}
		return options.Challenge, rec.Result().Cookies()[0]
	}
	end := func(body string, cookie *http.Cookie) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
		if cookie != nil {
			req.AddCookie(cookie)
		}
		rec := httptest.NewRecorder()
		h.EndLogin(rec, req)
		return rec
	}
	const verified, onlyPresent = 0x05, 0x01

	challenge, cookie := begin()
	good := assertion(t, key, challenge, testOrigin, "5", verified, 1)
	rec := end(good, cookie)
	var res struct{ JWT string }
	json.Unmarshal(rec.Body.Bytes(), &res)
	if id, err := token.Validate(testSecret, res.JWT); rec.Code != 200 || id != testUser.ID || err != nil {
		t.Fatalf("valid login: %d %s (%v)", rec.Code, rec.Body, err)
	}
	if store.passkey.Authenticator.SignCount != 1 {
		t.Error("usage counter was not saved")
	}
	if rec := end(good, cookie); rec.Code != 401 {
		t.Errorf("replayed login: status %d, want 401", rec.Code)
	}

	for name, answer := range map[string]func(challenge string) string{
		"wrong key":      func(c string) string { return assertion(t, newKey(), c, testOrigin, "5", verified, 9) },
		"old challenge":  func(string) string { return assertion(t, key, challenge, testOrigin, "5", verified, 9) },
		"other website":  func(c string) string { return assertion(t, key, c, "http://evil.example", "5", verified, 9) },
		"no fingerprint": func(c string) string { return assertion(t, key, c, testOrigin, "5", onlyPresent, 9) },
		"unknown user":   func(c string) string { return assertion(t, key, c, testOrigin, "6", verified, 9) },
		"copied passkey": func(c string) string { return assertion(t, key, c, testOrigin, "5", verified, 1) },
		"not JSON":       func(string) string { return "hello" },
	} {
		c, cookie := begin()
		if rec := end(answer(c), cookie); rec.Code != 401 {
			t.Errorf("%s: status %d, want 401", name, rec.Code)
		}
	}
	c, _ := begin()
	if rec := end(assertion(t, key, c, testOrigin, "5", verified, 9), nil); rec.Code != 401 {
		t.Errorf("no session cookie: status %d, want 401", rec.Code)
	}
}
