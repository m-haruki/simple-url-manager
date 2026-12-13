-- name: IsDuplicateSlug :one
SELECT EXISTS (SELECT 1 FROM urls WHERE slug = sqlc.arg(slug) AND sqlc.arg(start_at) <= end_at AND start_at <= sqlc.arg(end_at)) FOR UPDATE;

-- name: InsertUrl :exec
INSERT INTO urls (slug, to_url, method, start_at, end_at) VALUES (sqlc.arg(slug), sqlc.arg(to_url), sqlc.arg(method), sqlc.arg(start_at), sqlc.arg(end_at));

-- -- name: UpdateUrl :exec
-- UPDATE urls SET expire = sqlc.arg(expire) WHERE id = sqlc.arg(id);

-- name: SelectUrls :many
SELECT id, slug, to_url, method, start_at, end_at FROM urls;

-- name: SelectUrlEnd :one
SELECT start_at FROM urls WHERE id = sqlc.arg(id) AND sqlc.arg(now) <= end_at FOR UPDATE;

-- name: DeleteUrl :exec
DELETE FROM urls WHERE id = sqlc.arg(id);

-- name: UpdateUrlEnd :exec
UPDATE urls SET end_at = sqlc.arg(now) WHERE id = sqlc.arg(id);
