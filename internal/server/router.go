package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"testgitpush/internal/features/hello"
)

func NewRouter() http.Handler {
	r := chi.NewRouter()

	r.Route("/api/v1", func(sr chi.Router) {
		hello.RegisterRoutes(sr)
	})

	return r
}
