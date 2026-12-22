package data

import (
	"database/sql"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"

	"frontendmaster.com/reelingit/models"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// These tests only read, and need the imported movie data.
func testDB(t *testing.T) *sql.DB {
	t.Helper()
	godotenv.Load("../.env")
	if os.Getenv("DATABASE_URL") == "" {
		t.Skip("DATABASE_URL is not set")
	}
	db, err := sql.Open("postgres", os.Getenv("DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestTopAndRandomMovies(t *testing.T) {
	repo := NewMovieRepository(testDB(t))

	top, err := repo.GetTopMovies()
	if err != nil {
		t.Fatal(err)
	}
	if len(top) != 10 || *top[0].Popularity < *top[9].Popularity {
		t.Errorf("want 10 movies, most popular first, got %d", len(top))
	}

	random, err := repo.GetRandomMovies()
	if err != nil || len(random) != 20 {
		t.Errorf("want 20 random movies, got %d, %v", len(random), err)
	}
}

func TestSearchMovies(t *testing.T) {
	repo := NewMovieRepository(testDB(t))
	search := func(name, order string, genre *int) []models.Movie {
		t.Helper()
		movies, err := repo.SearchMoviesByName(name, order, genre)
		if err != nil {
			t.Fatalf("search %q: %v", name, err)
		}
		return movies
	}

	if m := search("INTERSTELLAR", "", nil); len(m) == 0 || m[0].Title != "Interstellar" {
		t.Errorf("case-insensitive search failed: %+v", m)
	}
	if m := search("star wars", "", nil); !strings.Contains(m[0].Title, "Star Wars") {
		t.Errorf("title matches should come first, got %q", m[0].Title)
	}
	if m := search("'; DROP TABLE movies; --", "", nil); m == nil || len(m) != 0 {
		t.Errorf("injection text should match nothing, got %+v", m)
	}
	for _, m := range search("%", "", nil) {
		if !strings.Contains(m.Title+*m.Overview, "%") {
			t.Errorf("%% should be literal, but matched %q", m.Title)
		}
	}

	byScore := search("love", "score", nil)
	if !slices.IsSortedFunc(byScore, func(a, b models.Movie) int { return int(*b.Score*1000) - int(*a.Score*1000) }) {
		t.Error("order=score is not sorted")
	}
	if m := search("", "date", nil); m[0].ReleaseYear == nil {
		t.Error("order=date puts movies without a year first")
	}

	genres, err := repo.GetAllGenres()
	if err != nil || len(genres) == 0 {
		t.Fatalf("genres: %d, %v", len(genres), err)
	}
	found := search("love", "", &genres[0].ID)
	if len(found) == 0 {
		t.Fatalf("no movies in genre %s", genres[0].Name)
	}
	for _, m := range found {
		full, err := repo.GetMovieByID(m.ID)
		if err != nil || !slices.Contains(full.Genres, genres[0]) {
			t.Errorf("%q is not in genre %s (%v)", m.Title, genres[0].Name, err)
		}
	}
}

func TestGetMovieByID(t *testing.T) {
	db := testDB(t)
	repo := NewMovieRepository(db)

	if _, err := repo.GetMovieByID(-1); !errors.Is(err, ErrMovieNotFound) {
		t.Errorf("missing movie: got %v, want ErrMovieNotFound", err)
	}

	movie, err := repo.GetMovieByID(1)
	if err != nil || len(movie.Genres) == 0 || len(movie.Casting) == 0 || len(movie.Keywords) == 0 {
		t.Errorf("movie 1 is missing related data: %+v, %v", movie, err)
	}

	// One movie in the data has no release year and must still load.
	var id int
	if err := db.QueryRow(`SELECT id FROM movies WHERE release_year IS NULL LIMIT 1`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	if m, err := repo.GetMovieByID(id); err != nil || m.ReleaseYear != nil {
		t.Errorf("movie without a year: %+v, %v", m, err)
	}
}
