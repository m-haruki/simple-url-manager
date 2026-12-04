package redirect

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/m-haruki/simple-url-manager/internal/db/sqlc"
	"github.com/m-haruki/simple-url-manager/internal/util"
)

func RegisterHandlers(r *chi.Mux, db *pgxpool.Pool) {
	q := sqlc.New(db)
	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		now := time.Now()
		slug := strings.TrimPrefix(r.URL.Path, "/")
		res, err := q.SelectTargetUrl(r.Context(), sqlc.SelectTargetUrlParams{
			Now:  util.Time2pgTimestampz(now),
			Slug: slug,
		})
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				w.WriteHeader(http.StatusNoContent) // 204
				return
			}
			w.WriteHeader(http.StatusInternalServerError) // 500
			return
		}
		var statusCode int = http.StatusMovedPermanently
		switch res.Method {
		case "301":
			statusCode = http.StatusMovedPermanently
		case "302":
			statusCode = http.StatusFound
		}
		http.Redirect(w, r, res.ToUrl, statusCode)
	})
}
