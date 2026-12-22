package token

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestToken(t *testing.T) {
	secret := []byte("test-secret")
	sign := func(method jwt.SigningMethod, key any, expires *jwt.NumericDate) string {
		s, err := jwt.NewWithClaims(method, jwt.RegisteredClaims{Subject: "42", ExpiresAt: expires}).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	later := jwt.NewNumericDate(time.Now().Add(time.Hour))

	good, err := Create(secret, 42)
	if err != nil {
		t.Fatal(err)
	}
	if id, err := Validate(secret, good); id != 42 || err != nil {
		t.Errorf("valid token: got %d, %v", id, err)
	}

	bad := map[string]string{
		"empty":        "",
		"other secret": sign(jwt.SigningMethodHS256, []byte("other"), later),
		"expired":      sign(jwt.SigningMethodHS256, secret, jwt.NewNumericDate(time.Now().Add(-time.Hour))),
		"no expiry":    sign(jwt.SigningMethodHS256, secret, nil),
		"alg none":     sign(jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, later),
	}
	for name, tok := range bad {
		if _, err := Validate(secret, tok); err == nil {
			t.Errorf("%s: token was accepted", name)
		}
	}
}
