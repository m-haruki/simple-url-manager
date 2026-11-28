package common

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m-haruki/simple-url-manager/internal/db/sqlc"
	"github.com/m-haruki/simple-url-manager/internal/openapi"
)

type Common struct {
	db *pgxpool.Pool
	q  *sqlc.Queries
}

func New(db *pgxpool.Pool) *Common {
	return &Common{
		db: db,
		q:  sqlc.New(db),
	}
}

func (c *Common) HealthCheck(ctx context.Context, request openapi.HealthCheckRequestObject) (openapi.HealthCheckResponseObject, error) {
	err := c.q.Check(ctx)
	if err != nil {
		return openapi.HealthCheck503JSONResponse{}, nil
	}
	return openapi.HealthCheck204Response{}, nil
}
