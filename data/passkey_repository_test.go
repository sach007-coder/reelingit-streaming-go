package data

import (
	"fmt"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

func TestPasskeys(t *testing.T) {
	db := testDB(t)
	repo, err := NewPasskeyRepository(db)
	if err != nil {
		t.Fatal(err)
	}
	newUser := func(name string) int {
		user, err := NewAccountRepository(db).Register(name, fmt.Sprintf("test-%s-%d@example.com", name, time.Now().UnixNano()), "password1")
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { db.Exec(`DELETE FROM users WHERE id = $1`, user.ID) })
		return user.ID
	}
	me, other := newUser("passkey-me"), newUser("passkey-other")

	passkey := webauthn.Credential{ID: fmt.Appendf(nil, "test-%d", me), PublicKey: []byte("key")}
	if err := repo.SavePasskey(me, passkey); err != nil {
		t.Fatal(err)
	}
	passkey.Authenticator.SignCount = 7
	if err := repo.SavePasskey(me, passkey); err != nil {
		t.Fatal(err)
	}

	user, err := repo.GetPasskeyUser(me)
	if err != nil || len(user.Passkeys) != 1 || user.Passkeys[0].Authenticator.SignCount != 7 || string(user.Passkeys[0].PublicKey) != "key" {
		t.Errorf("want one updated passkey, got %+v, %v", user.Passkeys, err)
	}
	if err := repo.SavePasskey(other, passkey); err == nil {
		t.Error("another user could take over the passkey")
	}
}
