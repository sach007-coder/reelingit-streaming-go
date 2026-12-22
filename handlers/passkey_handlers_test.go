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

const secondUserID = 7

// fakePasskeys holds one passkey, which belongs to testUser. The second user has none.
type fakePasskeys struct{ passkey webauthn.Credential }

func (f *fakePasskeys) GetPasskeyUser(id int) (models.PasskeyUser, error) {
	if id == secondUserID {
		return models.PasskeyUser{User: models.User{ID: id, Name: "Two", Email: "two@example.com"}}, nil
	}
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

func newTestKey(t *testing.T) *ecdsa.PrivateKey {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return key
}

func encodePublicKey(t *testing.T, key *ecdsa.PrivateKey) []byte {
	t.Helper()
	point, err := key.PublicKey.Bytes() // 0x04, then X and Y
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := webauthncbor.Marshal(webauthncose.EC2PublicKeyData{
		PublicKeyData: webauthncose.PublicKeyData{KeyType: int64(webauthncose.EllipticKey), Algorithm: int64(webauthncose.AlgES256)},
		Curve:         int64(webauthncose.P256), XCoord: point[1:33], YCoord: point[33:],
	})
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

func TestPasskeyLogin(t *testing.T) {
	key := newTestKey(t)
	publicKey := encodePublicKey(t, key)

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
		"wrong key":      func(c string) string { return assertion(t, newTestKey(t), c, testOrigin, "5", verified, 9) },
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

func TestPasskeyRegistration(t *testing.T) {
	const verified, onlyPresent = 0x45, 0x41 // both also say that a new key is attached
	b64 := base64.RawURLEncoding.EncodeToString
	publicKey := encodePublicKey(t, newTestKey(t))

	attestation := func(challenge string, flags byte) string {
		clientData, _ := json.Marshal(map[string]string{"type": "webauthn.create", "challenge": challenge, "origin": testOrigin})
		id := []byte("new-passkey")
		domain := sha256.Sum256([]byte("localhost"))
		authData := append(domain[:], flags, 0, 0, 0, 0)
		authData = append(authData, make([]byte, 16)...) // device model: unknown
		authData = append(authData, 0, byte(len(id)))
		authData = append(append(authData, id...), publicKey...)
		object, err := webauthncbor.Marshal(map[string]any{"fmt": "none", "attStmt": map[string]any{}, "authData": authData})
		if err != nil {
			t.Fatal(err)
		}
		body, _ := json.Marshal(map[string]any{
			"id": b64(id), "rawId": b64(id), "type": "public-key",
			"response": map[string]string{"clientDataJSON": b64(clientData), "attestationObject": b64(object)},
		})
		return string(body)
	}

	for _, tt := range []struct {
		name              string
		startedBy, sentBy int
		flags             byte
		status            int
	}{
		{"valid", testUser.ID, testUser.ID, verified, 204},
		{"no fingerprint", testUser.ID, testUser.ID, onlyPresent, 400},
		{"challenge of another user", testUser.ID, secondUserID, verified, 400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakePasskeys{webauthn.Credential{ID: []byte("old-passkey")}}
			accounts := newTestAccountHandler(t)
			h, err := NewPasskeyHandler(store, accounts, "localhost", testOrigin)
			if err != nil {
				t.Fatal(err)
			}
			call := func(handler http.HandlerFunc, user int, body string, cookies []*http.Cookie) *httptest.ResponseRecorder {
				req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
				jwt, _ := token.Create(testSecret, user)
				req.Header.Set("Authorization", "Bearer "+jwt)
				for _, c := range cookies {
					req.AddCookie(c)
				}
				rec := httptest.NewRecorder()
				accounts.RequireLogin(handler)(rec, req)
				return rec
			}

			begin := call(h.BeginRegistration, tt.startedBy, "", nil)
			var options struct {
				Challenge          string
				ExcludeCredentials []struct{ ID string }
			}
			json.Unmarshal(begin.Body.Bytes(), &options)
			if len(options.ExcludeCredentials) != 1 || options.ExcludeCredentials[0].ID != b64([]byte("old-passkey")) {
				t.Errorf("existing passkey is not excluded: %s", begin.Body)
			}

			end := call(h.EndRegistration, tt.sentBy, attestation(options.Challenge, tt.flags), begin.Result().Cookies())
			if end.Code != tt.status {
				t.Fatalf("status %d %s, want %d", end.Code, end.Body, tt.status)
			}
			if saved := string(store.passkey.ID) == "new-passkey"; saved != (tt.status == 204) {
				t.Errorf("passkey saved = %v", saved)
			}
		})
	}
}
