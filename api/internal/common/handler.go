package common

import (
	"context"

	"github.com/m-haruki/simple-url-manager/internal/openapi"
)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) HealthCheck(ctx context.Context, request openapi.HealthCheckRequestObject) (openapi.HealthCheckResponseObject, error) {
	return openapi.HealthCheck204Response{}, nil
}
