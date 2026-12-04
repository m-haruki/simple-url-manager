-- name: SelectTargetUrl :one
SELECT to_url, method FROM urls WHERE expire > sqlc.arg(now) AND slug = sqlc.arg(slug);
