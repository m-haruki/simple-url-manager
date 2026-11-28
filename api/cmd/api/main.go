package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"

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
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeJSONError(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
	})
	r.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		writeJSONError(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	})

	// validation
	spec, err := openapi.GetSpec()
	if err != nil {
		return err
	}
	r.Use(
		nethttpmiddleware.OapiRequestValidatorWithOptions(
			spec,
			&nethttpmiddleware.Options{
				ErrorHandler: writeJSONError,
			},
		),
	)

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
	strictHandler := openapi.NewStrictHandlerWithOptions(
		&Handlers{
			CommonHandler: common.New(pool),
			UrlHandler:    url.New(pool),
		},
		nil,
		openapi.StrictHTTPServerOptions{
			RequestErrorHandlerFunc: writeBadRequestJSON,
		},
	)
	openapi.HandlerWithOptions(strictHandler, openapi.ChiServerOptions{
		BaseURL:          "/api",
		BaseRouter:       r,
		ErrorHandlerFunc: writeBadRequestJSON,
	})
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

func writeBadRequestJSON(w http.ResponseWriter, _ *http.Request, err error) {
	writeJSONError(w, err.Error(), http.StatusBadRequest)
}

func writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(openapi.Error{Message: &message}); err != nil {
		log.Printf("failed to write JSON error response: %v", err)
	}
}
