package url

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m-haruki/simple-url-manager/internal/db/sqlc"
	"github.com/m-haruki/simple-url-manager/internal/openapi"
)

type UrlHandler struct {
	db *pgxpool.Pool
	q  *sqlc.Queries
}

func New(db *pgxpool.Pool) *UrlHandler {
	return &UrlHandler{
		db: db,
		q:  sqlc.New(db),
	}
}

func (h *UrlHandler) CreateURL(ctx context.Context, request openapi.CreateURLRequestObject) (openapi.CreateURLResponseObject, error) {
	return openapi.CreateURL500JSONResponse{}, nil
}

func (h *UrlHandler) UpdateURL(ctx context.Context, request openapi.UpdateURLRequestObject) (openapi.UpdateURLResponseObject, error) {
	return openapi.UpdateURL500JSONResponse{}, nil
}

func (h *UrlHandler) GetURLs(ctx context.Context, request openapi.GetURLsRequestObject) (openapi.GetURLsResponseObject, error) {
	return openapi.GetURLs500JSONResponse{}, nil
}
