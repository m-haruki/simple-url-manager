package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/m-haruki/simple-url-manager/internal/config"
	"github.com/m-haruki/simple-url-manager/internal/db"
	"github.com/m-haruki/simple-url-manager/internal/swagger"
)

func main() {
	if err := run(); err != nil {
		log.Println(err)
		os.Exit(1)
	}
}

func run() error {
	// create context
	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	// get env
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// db
	pool, err := db.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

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
	registerOpenapiHandlers(apiRouter, pool)
	router.Mount("/api", apiRouter)

	// serve
	server := &http.Server{
		Addr:    fmt.Sprintf(":%d", cfg.Port),
		Handler: router,
	}
	go server.ListenAndServe()

	// shutdown
	<-ctx.Done()
	return server.Shutdown(context.Background())
}
