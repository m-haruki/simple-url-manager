package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/m-haruki/simple-url-manager/internal/common"
	"github.com/m-haruki/simple-url-manager/internal/db"
	"github.com/m-haruki/simple-url-manager/internal/openapi"
	"github.com/m-haruki/simple-url-manager/internal/swagger"
	"github.com/m-haruki/simple-url-manager/internal/url"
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
	databaseURL := os.Getenv("DATABASE_URL")

	// create router
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	// swagger(only dev env)
	swagger.RegisterHandlers(r)

	// db
	pool, err := db.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	// handler
	type Handlers struct {
		*common.CommonHandler
		*url.UrlHandler
	}
	strictHandler := openapi.NewStrictHandler(
		&Handlers{
			CommonHandler: common.New(pool),
			UrlHandler:    url.New(pool),
		},
		nil,
	)
	openapi.HandlerFromMuxWithBaseURL(strictHandler, r, "/api")
	server := &http.Server{
		Addr:    ":3000",
		Handler: r,
	}

	// serve
	go server.ListenAndServe()

	// shutdown
	<-ctx.Done()
	return server.Shutdown(context.Background())
}
