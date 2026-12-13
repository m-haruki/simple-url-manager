-- name: SelectTargetUrl :one
SELECT to_url, method FROM urls WHERE start_at <= sqlc.arg(now) AND sqlc.arg(now) <= end_at AND slug = sqlc.arg(slug);
