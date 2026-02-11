package hello

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterRoutes(r chi.Router) {
	h := NewHandler()
	r.Method(http.MethodGet, "/hello", http.HandlerFunc(h.GetHello))
}
