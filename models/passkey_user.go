package models

import (
	"strconv"

	"github.com/go-webauthn/webauthn/webauthn"
)

// PasskeyUser is a user in the form the webauthn library needs.
type PasskeyUser struct {
	User
	Passkeys []webauthn.Credential
}

func (u PasskeyUser) WebAuthnID() []byte                         { return []byte(strconv.Itoa(u.ID)) }
func (u PasskeyUser) WebAuthnName() string                       { return u.Email }
func (u PasskeyUser) WebAuthnDisplayName() string                { return u.Name }
func (u PasskeyUser) WebAuthnCredentials() []webauthn.Credential { return u.Passkeys }
