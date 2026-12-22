package data

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"frontendmaster.com/reelingit/models"
)

var ErrMovieNotFound = errors.New("movie not found")

type MovieRepository struct {
	db *sql.DB
}

func NewMovieRepository(db *sql.DB) *MovieRepository {
	return &MovieRepository{db: db}
}

const selectMovies = `
	SELECT id, tmdb_id, title, tagline, release_year, overview, score,
	       popularity, language, poster_url, trailer_url
	FROM movies `

func (r *MovieRepository) GetTopMovies() ([]models.Movie, error) {
	return queryAll(r.db, scanMovie, selectMovies+`ORDER BY popularity DESC LIMIT 10`)
}

func (r *MovieRepository) GetRandomMovies() ([]models.Movie, error) {
	return queryAll(r.db, scanMovie, selectMovies+`ORDER BY random() LIMIT 20`)
}

// Escapes LIKE wildcards so searching for "100%" matches a literal percent sign.
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func (r *MovieRepository) SearchMoviesByName(name string, order string, genre *int) ([]models.Movie, error) {
	// Column names cannot be query parameters, so only these fixed values reach the SQL.
	// By default, movies with the text in the title come before those with it only in the overview.
	orderBy := "title ILIKE $1 DESC, popularity DESC"
	switch order {
	case "score":
		orderBy = "score DESC"
	case "name":
		orderBy = "title"
	case "date":
		orderBy = "release_year DESC NULLS LAST"
	}

	return queryAll(r.db, scanMovie, selectMovies+`
		WHERE (title ILIKE $1 OR overview ILIKE $1)
		  AND ($2::int IS NULL OR EXISTS (
		      SELECT 1 FROM movie_genres WHERE movie_id = movies.id AND genre_id = $2))
		ORDER BY `+orderBy+` LIMIT 20`,
		"%"+likeEscaper.Replace(name)+"%", genre)
}

func (r *MovieRepository) GetAllGenres() ([]models.Genre, error) {
	return queryAll(r.db, scanGenre, `SELECT id, name FROM genres ORDER BY name`)
}

func (r *MovieRepository) GetMovieByID(id int) (models.Movie, error) {
	movies, err := queryAll(r.db, scanMovie, selectMovies+`WHERE id = $1`, id)
	if err != nil {
		return models.Movie{}, err
	}
	if len(movies) == 0 {
		return models.Movie{}, ErrMovieNotFound
	}
	m := movies[0]

	m.Genres, err = queryAll(r.db, scanGenre, `
		SELECT g.id, g.name FROM genres g
		JOIN movie_genres mg ON g.id = mg.genre_id
		WHERE mg.movie_id = $1`, id)
	if err != nil {
		return models.Movie{}, fmt.Errorf("genres: %w", err)
	}

	m.Casting, err = queryAll(r.db, scanActor, `
		SELECT a.id, a.first_name, a.last_name, a.image_url FROM actors a
		JOIN movie_cast mc ON a.id = mc.actor_id
		WHERE mc.movie_id = $1`, id)
	if err != nil {
		return models.Movie{}, fmt.Errorf("cast: %w", err)
	}

	m.Keywords, err = queryAll(r.db, scanKeyword, `
		SELECT k.word FROM keywords k
		JOIN movie_keywords mk ON k.id = mk.keyword_id
		WHERE mk.movie_id = $1`, id)
	if err != nil {
		return models.Movie{}, fmt.Errorf("keywords: %w", err)
	}

	return m, nil
}

// queryAll runs a query and scans every row. It returns an empty slice, never nil, so JSON gets [] and not null.
func queryAll[T any](db *sql.DB, scan func(*sql.Rows, *T) error, query string, args ...any) ([]T, error) {
	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []T{}
	for rows.Next() {
		var item T
		if err := scan(rows, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func scanMovie(rows *sql.Rows, m *models.Movie) error {
	return rows.Scan(&m.ID, &m.TMDB_ID, &m.Title, &m.Tagline, &m.ReleaseYear,
		&m.Overview, &m.Score, &m.Popularity, &m.Language, &m.PosterURL, &m.TrailerURL)
}

func scanGenre(rows *sql.Rows, g *models.Genre) error {
	return rows.Scan(&g.ID, &g.Name)
}

func scanActor(rows *sql.Rows, a *models.Actor) error {
	return rows.Scan(&a.ID, &a.FirstName, &a.LastName, &a.ImageURL)
}

func scanKeyword(rows *sql.Rows, k *string) error {
	return rows.Scan(k)
}
