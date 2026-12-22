package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"strconv"

	"frontendmaster.com/reelingit/data"
	"frontendmaster.com/reelingit/logger"
	"frontendmaster.com/reelingit/models"
)

// PageHandler serves index.html, with the movie already filled in on movie pages.
type PageHandler struct {
	index  *template.Template
	movies data.MovieStorage
	logger *logger.Logger
}

// pageData fills index.html. Blank is an empty movie, for the <template> that the browser fills in itself.
type pageData struct {
	Movie *models.Movie
	Blank models.Movie
}

func NewPageHandler(indexPath string, movies data.MovieStorage, log *logger.Logger) (*PageHandler, error) {
	index, err := template.New("index.html").Funcs(template.FuncMap{
		"score": func(score *float32) string {
			if score == nil {
				return ""
			}
			return fmt.Sprintf("%.1f / 10", *score)
		},
	}).ParseFiles(indexPath)
	return &PageHandler{index: index, movies: movies, logger: log}, err
}

func (h *PageHandler) ServeIndex(w http.ResponseWriter, r *http.Request) {
	h.render(w, http.StatusOK, nil)
}

// ServeMovie sends the plain page if the movie can't be loaded, and the frontend then shows the error.
func (h *PageHandler) ServeMovie(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if err != nil {
		h.render(w, http.StatusNotFound, nil)
		return
	}
	movie, err := h.movies.GetMovieByID(int(id))
	switch {
	case errors.Is(err, data.ErrMovieNotFound):
		h.render(w, http.StatusNotFound, nil)
	case err != nil:
		h.logger.Error("Failed to get movie for page", err)
		h.render(w, http.StatusInternalServerError, nil)
	default:
		h.render(w, http.StatusOK, &movie)
	}
}

func (h *PageHandler) render(w http.ResponseWriter, status int, movie *models.Movie) {
	// Render to memory first, so a template error doesn't leave half a page.
	var page bytes.Buffer
	if err := h.index.Execute(&page, pageData{Movie: movie}); err != nil {
		h.logger.Error("Failed to render page", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	page.WriteTo(w)
}
