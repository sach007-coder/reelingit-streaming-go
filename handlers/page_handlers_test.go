package handlers

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"frontendmaster.com/reelingit/models"
)

type fakePageMovies struct{ fakeMovies }

func (f *fakePageMovies) GetMovieByID(id int) (models.Movie, error) {
	if id != 9 {
		return f.fakeMovies.GetMovieByID(id)
	}
	score, trailer := float32(7.25), "https://www.youtube.com/watch?v=abc"
	return models.Movie{
		ID: 9, Title: `<script>alert(1)</script>`, Score: &score, TrailerURL: &trailer,
		Genres:  []models.Genre{{Name: "Drama"}},
		Casting: []models.Actor{{FirstName: "Jane", LastName: "Doe"}},
	}, nil
}

func TestPages(t *testing.T) {
	h, err := NewPageHandler("../public/index.html", &fakePageMovies{}, newTestAccountHandler(t).logger)
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", h.ServeIndex)
	mux.HandleFunc("GET /movies/{id}", h.ServeMovie)
	get := func(url string) (int, string) {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))
		return rec.Code, rec.Body.String()
	}

	for url, want := range map[string]int{"/": 200, "/movies/8": 404, "/movies/abc": 404} {
		if status, body := get(url); status != want || !strings.Contains(body, "<main></main>") {
			t.Errorf("%s: status %d, want %d with an empty main", url, status, want)
		}
	}

	status, body := get("/movies/9")
	main := body[strings.Index(body, "<main>"):strings.Index(body, "</main>")]
	for _, want := range []string{
		`data-movie-id="9"`, "&lt;script&gt;alert(1)", "7.2 / 10", "Unknown", "Drama", "Jane Doe",
		`data-url="https://www.youtube.com/watch?v=abc"`, "/images/generic_actor.jpg",
	} {
		if !strings.Contains(main, want) {
			t.Errorf("movie page is missing %q", want)
		}
	}
	if status != 200 || strings.Contains(body, "<script>alert") || strings.Contains(body, "nil") {
		t.Errorf("status %d, or unsafe or empty values in page:\n%s", status, main)
	}

	// A movie without optional data must not crash the page.
	if status, _ := get("/movies/7"); status != 200 {
		t.Errorf("movie without optional data: status %d", status)
	}
}

// The service worker lists files by hand, so check that none is forgotten.
func TestServiceWorkerListsAllScripts(t *testing.T) {
	sw, err := os.ReadFile("../public/sw.js")
	if err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"components", "services"} {
		files, _ := filepath.Glob("../public/" + dir + "/*.js")
		if len(files) == 0 {
			t.Fatalf("no files in %s", dir)
		}
		for _, file := range files {
			if url := `"/` + dir + "/" + filepath.Base(file) + `"`; !strings.Contains(string(sw), url) {
				t.Errorf("sw.js does not list %s, so the app would not start offline", url)
			}
		}
	}
}
