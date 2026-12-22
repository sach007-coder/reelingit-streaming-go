package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"frontendmaster.com/reelingit/data"
	"frontendmaster.com/reelingit/logger"
	"frontendmaster.com/reelingit/models"
	"frontendmaster.com/reelingit/token"
)

var testSecret = []byte("test-secret")

// fakeAccounts knows one user: ID 5, me@example.com, password "password1".
type fakeAccounts struct{}

var testUser = models.User{ID: 5, Name: "Me", Email: "me@example.com"}

func (fakeAccounts) Register(name, email, password string) (models.User, error) {
	switch email {
	case testUser.Email:
		return models.User{}, data.ErrUserAlreadyExists
	case "broken@example.com":
		return models.User{}, errors.New("secret database detail")
	}
	return models.User{ID: 6, Name: name, Email: email}, nil
}

func (fakeAccounts) Authenticate(email, password string) (models.User, error) {
	if email != testUser.Email || password != "password1" {
		return models.User{}, data.ErrInvalidCredentials
	}
	return testUser, nil
}

func (fakeAccounts) GetUser(id int) (models.User, error) {
	if id != testUser.ID {
		return models.User{}, data.ErrUserNotFound
	}
	return testUser, nil
}

func (fakeAccounts) GetCollection(userID int, collection string) ([]models.Movie, error) {
	return []models.Movie{{ID: 1, Title: collection}}, nil
}

func (fakeAccounts) SaveToCollection(userID, movieID int, collection string) error {
	if movieID != 1 {
		return data.ErrMovieNotFound
	}
	return nil
}

func (fakeAccounts) RemoveFromCollection(userID, movieID int, collection string) error {
	return nil
}

func newTestAccountHandler(t *testing.T) *AccountHandler {
	t.Helper()
	log, err := logger.NewLogger(filepath.Join(t.TempDir(), "test.log"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(log.Close)
	return NewAccountHandler(fakeAccounts{}, testSecret, log)
}

func TestRegisterAndAuthenticate(t *testing.T) {
	h := newTestAccountHandler(t)
	long := strings.Repeat("x", 73)
	tests := []struct {
		name    string
		handler http.HandlerFunc
		body    string
		status  int
		userID  int
	}{
		{"register", h.Register, `{"name":"New","email":"new@example.com","password":"password1"}`, 200, 6},
		{"no name", h.Register, `{"name":" ","email":"new@example.com","password":"password1"}`, 400, 0},
		{"bad email", h.Register, `{"name":"New","email":"new","password":"password1"}`, 400, 0},
		{"email with display name", h.Register, `{"name":"New","email":"x <new@example.com>","password":"password1"}`, 400, 0},
		{"short password", h.Register, `{"name":"New","email":"new@example.com","password":"short"}`, 400, 0},
		{"long password", h.Register, `{"name":"New","email":"new@example.com","password":"` + long + `"}`, 400, 0},
		{"null byte", h.Register, `{"name":"a\u0000b","email":"new@example.com","password":"password1"}`, 400, 0},
		{"taken email", h.Register, `{"name":"New","email":"ME@example.com","password":"password1"}`, 409, 0},
		{"database error", h.Register, `{"name":"New","email":"broken@example.com","password":"password1"}`, 500, 0},
		{"not JSON", h.Register, `hello`, 400, 0},
		{"login", h.Authenticate, `{"email":" Me@Example.com ","password":"password1"}`, 200, 5},
		{"wrong password", h.Authenticate, `{"email":"me@example.com","password":"password2"}`, 401, 0},
		{"unknown email", h.Authenticate, `{"email":"no@example.com","password":"password1"}`, 401, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			tt.handler(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tt.body)))
			if rec.Code != tt.status {
				t.Fatalf("status = %d %s, want %d", rec.Code, rec.Body, tt.status)
			}
			if strings.Contains(rec.Body.String(), "secret database") {
				t.Error("internal error was shown to the user")
			}
			if tt.status != 200 {
				return
			}
			var res struct{ JWT string }
			json.Unmarshal(rec.Body.Bytes(), &res)
			if id, err := token.Validate(testSecret, res.JWT); id != tt.userID || err != nil {
				t.Errorf("token is for user %d (%v), want %d", id, err, tt.userID)
			}
		})
	}
}

func TestRequireLogin(t *testing.T) {
	h := newTestAccountHandler(t)
	good, _ := token.Create(testSecret, testUser.ID)
	gone, _ := token.Create(testSecret, 999)
	forged, _ := token.Create([]byte("other"), testUser.ID)

	for name, tt := range map[string]struct {
		header string
		status int
	}{
		"valid":          {"Bearer " + good, 200},
		"no token":       {"", 401},
		"forged":         {"Bearer " + forged, 401},
		"deleted user":   {"Bearer " + gone, 401},
		"not even a JWT": {"Bearer abc", 401},
	} {
		req := httptest.NewRequest(http.MethodGet, "/api/account", nil)
		req.Header.Set("Authorization", tt.header)
		rec := httptest.NewRecorder()
		h.RequireLogin(h.GetAccount)(rec, req)
		if rec.Code != tt.status {
			t.Errorf("%s: status = %d, want %d", name, rec.Code, tt.status)
		}
		if tt.status == 200 && !strings.Contains(rec.Body.String(), testUser.Email) {
			t.Errorf("%s: body = %s", name, rec.Body)
		}
	}
}

func TestCollections(t *testing.T) {
	h := newTestAccountHandler(t)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{collection}", h.RequireLogin(h.GetCollection))
	mux.HandleFunc("PUT /{collection}/{id}", h.RequireLogin(h.SaveToCollection))
	mux.HandleFunc("DELETE /{collection}/{id}", h.RequireLogin(h.RemoveFromCollection))
	jwt, _ := token.Create(testSecret, testUser.ID)

	for _, tt := range []struct {
		method, url string
		status      int
		body        string
	}{
		{"GET", "/favorites", 200, `"title":"favorite"`},
		{"GET", "/watchlist", 200, `"title":"watchlist"`},
		{"GET", "/other", 404, ""},
		{"PUT", "/favorites/1", 204, ""},
		{"PUT", "/favorites/2", 404, "Movie not found"},
		{"PUT", "/favorites/abc", 400, "Invalid ID"},
		{"PUT", "/other/1", 404, ""},
		{"DELETE", "/watchlist/1", 204, ""},
	} {
		for _, loggedIn := range []bool{true, false} {
			req := httptest.NewRequest(tt.method, tt.url, nil)
			status, body := http.StatusUnauthorized, ""
			if loggedIn {
				req.Header.Set("Authorization", "Bearer "+jwt)
				status, body = tt.status, tt.body
			}
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, req)
			if rec.Code != status || !strings.Contains(rec.Body.String(), body) {
				t.Errorf("%s %s loggedIn=%v: got %d %s, want %d %s", tt.method, tt.url, loggedIn, rec.Code, rec.Body, status, body)
			}
		}
	}
}
