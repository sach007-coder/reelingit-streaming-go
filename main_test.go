package main

import (
	"database/sql"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"frontendmaster.com/reelingit/logger"
	"github.com/joho/godotenv"
)

// Checks the real routes against the real database, without changing any data.
func TestRoutes(t *testing.T) {
	godotenv.Load()
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	log, err := logger.NewLogger(filepath.Join(t.TempDir(), "test.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	router, err := newRouter(db, []byte("test-secret"), log)
	if err != nil {
		t.Fatal(err)
	}

	for _, tt := range []struct {
		method, url string
		status      int
	}{
		{"GET", "/", 200},
		{"GET", "/movies", 200},
		{"GET", "/movies/1", 200},
		{"GET", "/movies/99999999", 404},
		{"GET", "/account", 200},
		{"GET", "/account/login", 200},
		{"GET", "/styles.css", 200},
		{"GET", "/sw.js", 200},
		{"GET", "/.env", 404},
		{"GET", "/api/movies/top", 200},
		{"GET", "/api/movies/random", 200},
		{"GET", "/api/movies/search?q=star", 200},
		{"GET", "/api/movies/1", 200},
		{"GET", "/api/genres", 200},
		{"POST", "/api/account/register", 400}, // empty body
		{"POST", "/api/account/authenticate", 400},
		{"POST", "/api/passkey/authentication-begin", 200},
		{"POST", "/api/passkey/authentication-end", 401},
		// Without a login:
		{"GET", "/api/account", 401},
		{"GET", "/api/account/favorites", 401},
		{"PUT", "/api/account/favorites/1", 401},
		{"DELETE", "/api/account/favorites/1", 401},
		{"POST", "/api/passkey/registration-begin", 401},
		{"POST", "/api/passkey/registration-end", 401},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(tt.method, tt.url, nil))
		if rec.Code != tt.status {
			t.Errorf("%s %s = %d, want %d", tt.method, tt.url, rec.Code, tt.status)
		}
	}
}
