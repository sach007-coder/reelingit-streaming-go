package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"frontendmaster.com/reelingit/logger"
	"frontendmaster.com/reelingit/models"
)

func TestGetTopMovies(t *testing.T) {
	log, err := logger.NewLogger(filepath.Join(t.TempDir(), "test.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()

	rec := httptest.NewRecorder()
	NewMovieHandler(log).GetTopMovies(rec, httptest.NewRequest(http.MethodGet, "/api/movies/top", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	var movies []models.Movie
	if err := json.Unmarshal(rec.Body.Bytes(), &movies); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if len(movies) == 0 || movies[0].Title == "" {
		t.Errorf("expected movies with titles, got %+v", movies)
	}
}
