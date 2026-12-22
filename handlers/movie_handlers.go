package handlers

import (
	"encoding/json"
	"net/http"

	"frontendmaster.com/reelingit/logger"
	"frontendmaster.com/reelingit/models"
)

type MovieHandler struct {
	logger *logger.Logger
}

func NewMovieHandler(log *logger.Logger) *MovieHandler {
	return &MovieHandler{logger: log}
}

// Utility functions
func (h *MovieHandler) writeJSONResponse(w http.ResponseWriter, data interface{}) error {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(data); err != nil {
		h.logger.Error("Failed to encode response", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return err
	}

	return nil
}

func (h *MovieHandler) GetTopMovies(w http.ResponseWriter, r *http.Request) {
	movies := []models.Movie{
		{
			ID:          1,
			TMDB_ID:     101,
			Title:       "The Hacker",
			ReleaseYear: 2022,
			Genres: []models.Genre{
				{ID: 1, Name: "Thriller"},
			},
			Keywords: []string{"hacking", "cybercrime"},
			Casting: []models.Actor{
				{ID: 1, FirstName: "Jane", LastName: "Doe"},
			},
		},
		{
			ID:          2,
			TMDB_ID:     102,
			Title:       "Space Dreams",
			ReleaseYear: 2020,
			Genres: []models.Genre{
				{ID: 2, Name: "Sci-Fi"},
			},
			Keywords: []string{"space", "exploration"},
			Casting: []models.Actor{
				{ID: 2, FirstName: "John", LastName: "Star"},
			},
		},
		{
			ID:          3,
			TMDB_ID:     103,
			Title:       "The Lost City",
			ReleaseYear: 2019,
			Genres: []models.Genre{
				{ID: 3, Name: "Adventure"},
			},
			Keywords: []string{"jungle", "treasure"},
			Casting: []models.Actor{
				{ID: 3, FirstName: "Lara", LastName: "Hunt"},
			},
		},
	}

	if h.writeJSONResponse(w, movies) == nil {
		h.logger.Info("Successfully served top movies")
	}
}
