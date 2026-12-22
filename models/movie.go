package models

// Genres, Keywords and Casting are only loaded for a single movie, so lists omit them.
type Movie struct {
	ID          int      `json:"id"`
	TMDB_ID     int      `json:"tmdb_id"`
	Title       string   `json:"title"`
	Tagline     *string  `json:"tagline"`
	ReleaseYear *int     `json:"release_year"`
	Genres      []Genre  `json:"genres,omitzero"`
	Overview    *string  `json:"overview"`
	Score       *float32 `json:"score"`
	Popularity  *float32 `json:"popularity"`
	Keywords    []string `json:"keywords,omitzero"`
	Language    *string  `json:"language"`
	PosterURL   *string  `json:"poster_url"`
	TrailerURL  *string  `json:"trailer_url"`
	Casting     []Actor  `json:"casting,omitzero"`
}
