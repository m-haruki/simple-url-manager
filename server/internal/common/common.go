package common

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m-haruki/simple-url-manager/internal/db/sqlc"
	"github.com/m-haruki/simple-url-manager/internal/openapi"
)

type CommonHandler struct {
	db *pgxpool.Pool
	q  *sqlc.Queries
}

func New(db *pgxpool.Pool) *CommonHandler {
	return &CommonHandler{
		db: db,
		q:  sqlc.New(db),
	}
}

func (h *CommonHandler) HealthCheck(ctx context.Context, request openapi.HealthCheckRequestObject) (openapi.HealthCheckResponseObject, error) {
	err := h.q.Check(ctx)
	if err != nil {
		return openapi.HealthCheck500JSONResponse{}, err
	}
	return openapi.HealthCheck204Response{}, nil
}
