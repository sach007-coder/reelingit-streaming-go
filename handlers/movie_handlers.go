package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"frontendmaster.com/reelingit/data"
	"frontendmaster.com/reelingit/logger"
)

type MovieHandler struct {
	storage data.MovieStorage
	logger  *logger.Logger
}

func NewMovieHandler(storage data.MovieStorage, log *logger.Logger) *MovieHandler {
	return &MovieHandler{storage: storage, logger: log}
}

// Utility functions
func writeJSONResponse(w http.ResponseWriter, log *logger.Logger, data any) error {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Error("Failed to encode response", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return err
	}

	return nil
}

// respond sends the result of a storage call: the data, a 404, or a 500 that hides the real error.
func (h *MovieHandler) respond(w http.ResponseWriter, result any, err error, what string) {
	if errors.Is(err, data.ErrMovieNotFound) {
		http.Error(w, "Movie not found", http.StatusNotFound)
		return
	}
	if err != nil {
		h.logger.Error("Failed to get "+what, err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	if writeJSONResponse(w, h.logger, result) == nil {
		h.logger.Info("Successfully served " + what)
	}
}

// validText reports whether Postgres can store s, so bad input gets a 400 and not a 500.
func validText(s string) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0)
}

// parseID limits IDs to 32 bits because that is the size of the database column.
func parseID(w http.ResponseWriter, idStr string) (int, bool) {
	id, err := strconv.ParseInt(idStr, 10, 32)
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return 0, false
	}
	return int(id), true
}

func (h *MovieHandler) GetTopMovies(w http.ResponseWriter, r *http.Request) {
	movies, err := h.storage.GetTopMovies()
	h.respond(w, movies, err, "top movies")
}

func (h *MovieHandler) GetRandomMovies(w http.ResponseWriter, r *http.Request) {
	movies, err := h.storage.GetRandomMovies()
	h.respond(w, movies, err, "random movies")
}

func (h *MovieHandler) SearchMovies(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()

	name := strings.TrimSpace(params.Get("q"))
	if !validText(name) {
		http.Error(w, "Invalid search text", http.StatusBadRequest)
		return
	}

	var genre *int
	if genreStr := params.Get("genre"); genreStr != "" {
		id, ok := parseID(w, genreStr)
		if !ok {
			return
		}
		genre = &id
	}

	movies, err := h.storage.SearchMoviesByName(name, params.Get("order"), genre)
	h.respond(w, movies, err, "search results")
}

func (h *MovieHandler) GetMovie(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r.PathValue("id"))
	if !ok {
		return
	}
	movie, err := h.storage.GetMovieByID(id)
	h.respond(w, movie, err, "movie "+strconv.Itoa(id))
}

func (h *MovieHandler) GetGenres(w http.ResponseWriter, r *http.Request) {
	genres, err := h.storage.GetAllGenres()
	h.respond(w, genres, err, "genres")
}
