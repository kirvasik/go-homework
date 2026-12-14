package handler

import (
	"errors"
	"log"
	"net/http"

	"github.com/kirvasik/go-homework/rok/usecase"
)

func (h *HTTP) searchMovies(
	w http.ResponseWriter,
	r *http.Request,
) {
	query := r.URL.Query().Get("q")

	data, err := h.uc.SearchMovies(
		r.Context(),
		query,
	)

	if err != nil {
		if errors.Is(err, usecase.ErrEmptyQuery) {
			writeJSON(
				w,
				http.StatusBadRequest,
				map[string]string{
					"error": "search query is required",
				},
			)
			return
		}

		log.Printf("search movies: %v", err)

		writeJSON(
			w,
			http.StatusInternalServerError,
			map[string]string{
				"error": "internal server error",
			},
		)
		return
	}

	w.Header().Set(
		"Content-Type",
		"application/json; charset=utf-8",
	)

	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(data); err != nil {
		log.Printf("write search response: %v", err)
	}
}
