package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"strconv"
	"strings"

	"frontendmaster.com/reelingit/data"
	"frontendmaster.com/reelingit/logger"
	"frontendmaster.com/reelingit/models"
	"frontendmaster.com/reelingit/token"
)

type AccountHandler struct {
	storage data.AccountStorage
	secret  []byte
	logger  *logger.Logger
}

func NewAccountHandler(storage data.AccountStorage, secret []byte, log *logger.Logger) *AccountHandler {
	return &AccountHandler{storage: storage, secret: secret, logger: log}
}

type credentials struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// readCredentials parses the body and normalises the email, so Me@x.com and me@x.com are one account.
func readCredentials(w http.ResponseWriter, r *http.Request) (credentials, bool) {
	var c credentials
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&c); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return c, false
	}
	c.Name = strings.TrimSpace(c.Name)
	c.Email = strings.ToLower(strings.TrimSpace(c.Email))
	if !validText(c.Name) || !validText(c.Email) {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return c, false
	}
	return c, true
}

// registrationProblem returns a message for the user, or "" if the details are acceptable.
func registrationProblem(c credentials) string {
	address, err := mail.ParseAddress(c.Email)
	switch {
	case c.Name == "" || len(c.Name) > 100:
		return "Enter a name of up to 100 characters"
	case err != nil || address.Address != c.Email || len(c.Email) > 254:
		return "Enter a valid email address"
	case len(c.Password) < 8:
		return "Use a password with at least 8 characters"
	case len(c.Password) > 72: // bcrypt cannot hash more than 72 bytes
		return "Use a shorter password (up to 72 characters)"
	}
	return ""
}

func (h *AccountHandler) Register(w http.ResponseWriter, r *http.Request) {
	c, ok := readCredentials(w, r)
	if !ok {
		return
	}
	if problem := registrationProblem(c); problem != "" {
		http.Error(w, problem, http.StatusBadRequest)
		return
	}
	user, err := h.storage.Register(c.Name, c.Email, c.Password)
	h.respondWithToken(w, user, err)
}

func (h *AccountHandler) Authenticate(w http.ResponseWriter, r *http.Request) {
	c, ok := readCredentials(w, r)
	if !ok {
		return
	}
	user, err := h.storage.Authenticate(c.Email, c.Password)
	h.respondWithToken(w, user, err)
}

func (h *AccountHandler) respondWithToken(w http.ResponseWriter, user models.User, err error) {
	if h.handleError(w, err) {
		return
	}
	jwt, err := token.Create(h.secret, user.ID)
	if h.handleError(w, err) {
		return
	}
	if writeJSONResponse(w, h.logger, map[string]string{"jwt": jwt}) == nil {
		h.logger.Info("Logged in user " + strconv.Itoa(user.ID))
	}
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	user, err := h.storage.GetUser(userID(r))
	if h.handleError(w, err) {
		return
	}
	writeJSONResponse(w, h.logger, user)
}

// relationTypes maps the collection names in URLs to the values in the database.
var relationTypes = map[string]string{"favorites": "favorite", "watchlist": "watchlist"}

func (h *AccountHandler) GetCollection(w http.ResponseWriter, r *http.Request) {
	relation, ok := relationTypes[r.PathValue("collection")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	movies, err := h.storage.GetCollection(userID(r), relation)
	if h.handleError(w, err) {
		return
	}
	writeJSONResponse(w, h.logger, movies)
}

func (h *AccountHandler) SaveToCollection(w http.ResponseWriter, r *http.Request) {
	h.changeCollection(w, r, h.storage.SaveToCollection)
}

func (h *AccountHandler) RemoveFromCollection(w http.ResponseWriter, r *http.Request) {
	h.changeCollection(w, r, h.storage.RemoveFromCollection)
}

func (h *AccountHandler) changeCollection(w http.ResponseWriter, r *http.Request, change func(userID, movieID int, collection string) error) {
	relation, ok := relationTypes[r.PathValue("collection")]
	if !ok {
		http.NotFound(w, r)
		return
	}
	movieID, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	if h.handleError(w, change(userID(r), movieID, relation)) {
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *AccountHandler) handleError(w http.ResponseWriter, err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, data.ErrUserAlreadyExists):
		http.Error(w, "An account with this email already exists", http.StatusConflict)
	case errors.Is(err, data.ErrInvalidCredentials):
		http.Error(w, "Wrong email or password", http.StatusUnauthorized)
	case errors.Is(err, data.ErrUserNotFound): // valid token, but the account is gone
		http.Error(w, "Please log in again", http.StatusUnauthorized)
	case errors.Is(err, data.ErrMovieNotFound):
		http.Error(w, "Movie not found", http.StatusNotFound)
	default:
		h.logger.Error("Account request failed", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
	return true
}

type userIDKey struct{}

// RequireLogin only calls next for requests with a valid token, and passes on the user's ID.
func (h *AccountHandler) RequireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := token.Validate(h.secret, strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer "))
		if err != nil {
			http.Error(w, "Please log in again", http.StatusUnauthorized)
			return
		}
		next(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, id)))
	}
}

// userID is only for handlers behind RequireLogin.
func userID(r *http.Request) int {
	return r.Context().Value(userIDKey{}).(int)
}
