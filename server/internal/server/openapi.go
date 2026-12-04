package server

import (
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m-haruki/simple-url-manager/internal/common"
	"github.com/m-haruki/simple-url-manager/internal/openapi"
	"github.com/m-haruki/simple-url-manager/internal/url"
	nethttpmiddleware "github.com/oapi-codegen/nethttp-middleware"
)

func registerOpenapiHandlers(r *chi.Mux, pool *pgxpool.Pool) error {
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

	// handler
	type handlers struct {
		*common.CommonHandler
		*url.UrlHandler
	}
	strictHandler := openapi.NewStrictHandlerWithOptions(
		&handlers{
			CommonHandler: common.New(pool),
			UrlHandler:    url.New(pool),
		},
		nil,
		openapi.StrictHTTPServerOptions{
			RequestErrorHandlerFunc: writeBadRequestJSON,
		},
	)
	openapi.HandlerWithOptions(strictHandler, openapi.ChiServerOptions{
		BaseRouter:       r,
		ErrorHandlerFunc: writeBadRequestJSON,
	})
	return nil
}
