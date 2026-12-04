package server

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m-haruki/simple-url-manager/internal/config"
	"github.com/m-haruki/simple-url-manager/internal/swagger"
)

func CreateServer(cfg config.Config, pool *pgxpool.Pool) (*http.Server, error) {
	// create root router
	router := chi.NewRouter()
	router.Use(middleware.Logger)
	router.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeJSONError(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeJSONError(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})

	// swagger(only dev env)
	if cfg.AppEnv == "dev" {
		swagger.RegisterHandlers(router)
	}

	// openapi
	apiRouter := chi.NewRouter()
	err := registerOpenapiHandlers(apiRouter, pool)
	if err != nil {
		return nil, err
	}
	router.Mount("/api", apiRouter)

	// serve
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}
	return server, nil
}
