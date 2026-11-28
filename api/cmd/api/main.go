package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/m-haruki/simple-url-manager/internal/common"
	"github.com/m-haruki/simple-url-manager/internal/openapi"
	"github.com/m-haruki/simple-url-manager/internal/swagger"
)

func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)

	// only dev
	swagger.RegisterHandlers(r)

	common := common.NewHandler()
	strictHandler := openapi.NewStrictHandler(
		common,
		nil,
	)
	openapi.HandlerFromMuxWithBaseURL(strictHandler, r, "/api")
	http.ListenAndServe(":3000", r)
}
