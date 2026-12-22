package handlers

import (
	"crypto/rand"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"time"

	"frontendmaster.com/reelingit/data"
	"frontendmaster.com/reelingit/models"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// PasskeyHandler reuses the account handler for tokens and errors.
type PasskeyHandler struct {
	storage  data.PasskeyStorage
	accounts *AccountHandler
	webauthn *webauthn.WebAuthn

	// Challenges that were sent out and not answered yet, by session cookie.
	// shortcut: kept in memory, move to the database when running more than one server
	mu       sync.Mutex
	sessions map[string]webauthn.SessionData
}

const (
	passkeyCookie  = "passkey_session"
	passkeyTimeout = 5 * time.Minute
)

// NewPasskeyHandler takes the domain and full origin that passkeys are tied to.
func NewPasskeyHandler(storage data.PasskeyStorage, accounts *AccountHandler, domain, origin string) (*PasskeyHandler, error) {
	timeout := webauthn.TimeoutConfig{Enforce: true, Timeout: passkeyTimeout, TimeoutUVD: passkeyTimeout}
	wa, err := webauthn.New(&webauthn.Config{
		RPDisplayName: "ReelingIt",
		RPID:          domain,
		RPOrigins:     []string{origin},
		AuthenticatorSelection: protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementRequired, // lets users log in without typing an email
			UserVerification: protocol.VerificationRequired,           // fingerprint, face or PIN
		},
		Timeouts: webauthn.TimeoutsConfig{Login: timeout, Registration: timeout},
	})
	return &PasskeyHandler{
		storage:  storage,
		accounts: accounts,
		webauthn: wa,
		sessions: map[string]webauthn.SessionData{},
	}, err
}

func (h *PasskeyHandler) startSession(w http.ResponseWriter, session webauthn.SessionData) {
	id := rand.Text()

	h.mu.Lock()
	defer h.mu.Unlock()
	for old, s := range h.sessions {
		if time.Now().After(s.Expires) {
			delete(h.sessions, old)
		}
	}
	h.sessions[id] = session

	// shortcut: not marked Secure because the app runs on http://localhost, set it when served over https
	http.SetCookie(w, &http.Cookie{
		Name:     passkeyCookie,
		Value:    id,
		Path:     "/api/passkey/",
		MaxAge:   int(passkeyTimeout.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

// takeSession removes the session as it reads it, so each challenge can be answered only once.
func (h *PasskeyHandler) takeSession(r *http.Request) (webauthn.SessionData, error) {
	cookie, err := r.Cookie(passkeyCookie)
	if err != nil {
		return webauthn.SessionData{}, err
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	session, ok := h.sessions[cookie.Value]
	if !ok {
		return webauthn.SessionData{}, errors.New("unknown passkey session")
	}
	delete(h.sessions, cookie.Value)
	return session, nil
}

func (h *PasskeyHandler) BeginRegistration(w http.ResponseWriter, r *http.Request) {
	user, err := h.storage.GetPasskeyUser(userID(r))
	if h.accounts.handleError(w, err) {
		return
	}
	options, session, err := h.webauthn.BeginRegistration(user,
		// Stops a device from adding a second passkey for the same account.
		webauthn.WithExclusions(webauthn.Credentials(user.Passkeys).CredentialDescriptors()))
	if h.accounts.handleError(w, err) {
		return
	}
	h.startSession(w, *session)
	writeJSONResponse(w, h.accounts.logger, options.Response)
}

func (h *PasskeyHandler) EndRegistration(w http.ResponseWriter, r *http.Request) {
	user, err := h.storage.GetPasskeyUser(userID(r))
	if h.accounts.handleError(w, err) {
		return
	}
	session, err := h.takeSession(r)
	if err != nil {
		h.reject(w, http.StatusBadRequest, "The passkey couldn't be saved. Please try again.", err)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	// This also checks that the challenge was issued to this user.
	passkey, err := h.webauthn.FinishRegistration(user, session, r)
	if err != nil {
		h.reject(w, http.StatusBadRequest, "The passkey couldn't be saved. Please try again.", err)
		return
	}
	if h.accounts.handleError(w, h.storage.SavePasskey(user.ID, *passkey)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PasskeyHandler) BeginLogin(w http.ResponseWriter, r *http.Request) {
	options, session, err := h.webauthn.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if h.accounts.handleError(w, err) {
		return
	}
	h.startSession(w, *session)
	writeJSONResponse(w, h.accounts.logger, options.Response)
}

func (h *PasskeyHandler) EndLogin(w http.ResponseWriter, r *http.Request) {
	const message = "This passkey didn't work. Please log in with your password."
	session, err := h.takeSession(r)
	if err != nil {
		h.reject(w, http.StatusUnauthorized, message, err)
		return
	}

	var user models.PasskeyUser
	r.Body = http.MaxBytesReader(w, r.Body, 1<<16)
	// The passkey itself says which user it belongs to; its signature then proves it.
	_, passkey, err := h.webauthn.FinishPasskeyLogin(func(_, userHandle []byte) (webauthn.User, error) {
		id, err := strconv.Atoi(string(userHandle))
		if err != nil {
			return nil, err
		}
		user, err = h.storage.GetPasskeyUser(id)
		return user, err
	}, session, r)
	if err == nil && passkey.Authenticator.CloneWarning {
		err = errors.New("passkey may have been copied")
	}
	if err != nil {
		h.reject(w, http.StatusUnauthorized, message, err)
		return
	}

	err = h.storage.SavePasskey(user.ID, *passkey)
	h.accounts.respondWithToken(w, user.User, err)
}

func (h *PasskeyHandler) reject(w http.ResponseWriter, status int, message string, err error) {
	h.accounts.logger.Error("Passkey rejected", err)
	http.Error(w, message, status)
}
