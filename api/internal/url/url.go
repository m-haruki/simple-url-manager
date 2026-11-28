package url

import (
	"context"
	"errors"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m-haruki/simple-url-manager/internal/db/sqlc"
	"github.com/m-haruki/simple-url-manager/internal/openapi"
	"github.com/m-haruki/simple-url-manager/internal/util"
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
	now := time.Now()
	if !request.Body.Expire.After(now) {
		return openapi.CreateURL400JSONResponse{Message: new("'expire' must be after now")}, nil
	}
	// begin transaction
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	qtx := h.q.WithTx(tx)
	//
	exists, err := qtx.IsAliveSlug(ctx, sqlc.IsAliveSlugParams{
		Now:  util.Time2pgTimestampz(now),
		Slug: request.Body.Slug,
	})
	if exists {
		return openapi.CreateURL409JSONResponse{Message: new("the slug is dupliceted")}, nil
	}
	err = qtx.InsertUrl(ctx, sqlc.InsertUrlParams{
		Slug:      request.Body.Slug,
		ToUrl:     request.Body.To,
		Method:    string(request.Body.Method),
		CreatedAt: util.Time2pgTimestampz(now),
		Expire:    util.Time2pgTimestampz(request.Body.Expire),
	})
	if err != nil {
		return openapi.CreateURL500JSONResponse{}, err
	}
	// commit transaction
	if err := tx.Commit(ctx); err != nil {
		return openapi.CreateURL500JSONResponse{}, err
	}
	//
	return openapi.CreateURL201Response{}, nil
}

func (h *UrlHandler) UpdateURL(ctx context.Context, request openapi.UpdateURLRequestObject) (openapi.UpdateURLResponseObject, error) {
	now := time.Now()
	if !request.Body.Expire.After(now) {
		return openapi.UpdateURL400JSONResponse{Message: new("'expire' must be after now")}, nil
	}
	// begin transaction
	tx, err := h.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	qtx := h.q.WithTx(tx)
	//
	oldExpireRaw, err := qtx.SelectUrlExpire(ctx, util.Uuid2pgUuid(uuid.UUID(request.Id)))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return openapi.UpdateURL404JSONResponse{}, nil
		}
		return openapi.UpdateURL500JSONResponse{}, err
	}
	if !oldExpireRaw.Time.After(now) {
		return openapi.UpdateURL400JSONResponse{Message: new("cannot change expired url")}, nil
	}
	err = qtx.UpdateUrl(ctx, sqlc.UpdateUrlParams{
		ID:     util.Uuid2pgUuid(uuid.UUID(request.Id)),
		Expire: util.Time2pgTimestampz(request.Body.Expire),
	})
	if err != nil {
		return openapi.UpdateURL500JSONResponse{}, err
	}
	// commit transaction
	if err := tx.Commit(ctx); err != nil {
		return openapi.UpdateURL500JSONResponse{}, err
	}
	//
	return openapi.UpdateURL204Response{}, nil
}

func (h *UrlHandler) GetURLs(ctx context.Context, request openapi.GetURLsRequestObject) (openapi.GetURLsResponseObject, error) {
	rawUrls, err := h.q.SelectUrls(ctx)
	if err != nil {
		return openapi.GetURLs500JSONResponse{}, err
	}
	res := make(openapi.GetURLs200JSONResponse, len(rawUrls))
	for i, rawUrl := range rawUrls {
		res[i] = openapi.Url{
			Id:        rawUrl.ID.Bytes,
			Slug:      rawUrl.Slug,
			To:        rawUrl.ToUrl,
			Method:    openapi.UrlMethod(rawUrl.Method),
			CreatedAt: rawUrl.CreatedAt.Time,
			Expire:    rawUrl.Expire.Time,
		}
	}

	return res, nil
}
