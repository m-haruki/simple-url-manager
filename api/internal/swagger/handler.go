package swagger

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func RegisterHandlers(r *chi.Mux) {
	r.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, FS, "index.html")
	})
	r.Get("/swagger/openapi.yml", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, FS, "openapi.yml")
	})
}
