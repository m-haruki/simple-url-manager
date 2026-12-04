package server

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m-haruki/simple-url-manager/internal/config"
	"github.com/m-haruki/simple-url-manager/internal/redirect"
	"github.com/m-haruki/simple-url-manager/internal/swagger"
)

func CreateServer(cfg config.Config, pool *pgxpool.Pool) (*http.Server, error) {
	// create root r
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.CleanPath)
	r.Use(middleware.RedirectSlashes)
	r.Use(middleware.Compress(
		5,
		"text/html",
		"text/css",
		"text/javascript",
		"application/javascript",
		"application/json",
		"image/svg+xml",
	))
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeJSONError(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeJSONError(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})

	// swagger(only dev env)
	if cfg.AppEnv == "dev" {
		swagger.RegisterHandlers(r)
	}

	// openapi
	apiRouter := chi.NewRouter()
	err := registerOpenapiHandlers(apiRouter, pool)
	if err != nil {
		return nil, err
	}
	r.Mount("/api", apiRouter)

	// redirect
	redirect.RegisterHandlers(r, pool)

	// serve
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: r,
	}
	return server, nil
}
