package handlers

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"frontendmaster.com/reelingit/data"
	"frontendmaster.com/reelingit/logger"
	"frontendmaster.com/reelingit/models"
)

// fakeMovies stands in for the database and records what the search handler asked for.
type fakeMovies struct {
	err         error
	name, order string
	genre       *int
}

func (f *fakeMovies) GetTopMovies() ([]models.Movie, error) {
	return []models.Movie{{ID: 1, Title: "Top"}}, f.err
}
func (f *fakeMovies) GetRandomMovies() ([]models.Movie, error) {
	return []models.Movie{{ID: 2, Title: "Random"}}, f.err
}
func (f *fakeMovies) GetMovieByID(id int) (models.Movie, error) {
	if id != 7 {
		return models.Movie{}, data.ErrMovieNotFound
	}
	return models.Movie{ID: 7, Title: "Seven", Genres: []models.Genre{}}, f.err
}
func (f *fakeMovies) SearchMoviesByName(name, order string, genre *int) ([]models.Movie, error) {
	f.name, f.order, f.genre = name, order, genre
	return []models.Movie{}, f.err
}
func (f *fakeMovies) GetAllGenres() ([]models.Genre, error) {
	return []models.Genre{{ID: 1, Name: "Drama"}}, f.err
}

func get(t *testing.T, store *fakeMovies, url string) *httptest.ResponseRecorder {
	t.Helper()
	log, err := logger.NewLogger(filepath.Join(t.TempDir(), "test.log"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(log.Close)

	h := NewMovieHandler(store, log)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/movies/top", h.GetTopMovies)
	mux.HandleFunc("GET /api/movies/random", h.GetRandomMovies)
	mux.HandleFunc("GET /api/movies/search", h.SearchMovies)
	mux.HandleFunc("GET /api/movies/{id}", h.GetMovie)
	mux.HandleFunc("GET /api/genres", h.GetGenres)

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
	return rec
}

func TestMovieEndpoints(t *testing.T) {
	tests := []struct {
		url, body string
		status    int
	}{
		{"/api/movies/top", `"title":"Top"`, 200},
		{"/api/movies/random", `"title":"Random"`, 200},
		{"/api/movies/7", `"genres":[]`, 200},
		{"/api/movies/8", "Movie not found", 404},
		{"/api/movies/abc", "Invalid ID", 400},
		{"/api/movies/99999999999", "Invalid ID", 400},
		{"/api/movies/search?q=nothing", "[]", 200},
		{"/api/movies/search?q=a&genre=abc", "Invalid ID", 400},
		{"/api/movies/search?q=%00", "Invalid search text", 400},
		{"/api/movies/search?q=%ff", "Invalid search text", 400},
		{"/api/genres", `"name":"Drama"`, 200},
	}
	for _, tt := range tests {
		rec := get(t, &fakeMovies{}, tt.url)
		if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.body) {
			t.Errorf("%s = %d %s, want %d containing %s", tt.url, rec.Code, rec.Body, tt.status, tt.body)
		}
	}
}

func TestSearchPassesFilters(t *testing.T) {
	store := &fakeMovies{}
	get(t, store, "/api/movies/search?q=+star+&order=score&genre=3")
	if store.name != "star" || store.order != "score" || store.genre == nil || *store.genre != 3 {
		t.Errorf("got name=%q order=%q genre=%v", store.name, store.order, store.genre)
	}
}

func TestStorageErrorIsHidden(t *testing.T) {
	rec := get(t, &fakeMovies{err: errors.New("secret database detail")}, "/api/movies/top")
	if rec.Code != 500 || strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("got %d %s, want 500 without the internal error", rec.Code, rec.Body)
	}
}
