-- name: IsAliveSlug :one
SELECT EXISTS (SELECT 1 FROM urls WHERE expire > sqlc.arg(now) AND slug = sqlc.arg(slug)) FOR UPDATE;

-- name: InsertUrl :exec
INSERT INTO urls (slug, to_url, method, created_at, expire) VALUES (sqlc.arg(slug), sqlc.arg(to_url), sqlc.arg(method), sqlc.arg(created_at), sqlc.arg(expire));

-- name: SelectUrlExpire :one
SELECT expire FROM urls WHERE id = sqlc.arg(id) FOR UPDATE;

-- name: UpdateUrl :exec
UPDATE urls SET expire = sqlc.arg(expire) WHERE id = sqlc.arg(id);

-- name: SelectUrls :many
SELECT id, slug, to_url, method, created_at, expire FROM urls;
