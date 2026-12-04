.PHONY: server-dev web-dev oapi-check oapi-gen oapi-doc db-migrate-status db-migrate-up db-migrate-down db-sqlc-gen

server-dev:
	go -C ./server run ./cmd/server

web-dev:
	pnpm --dir ./web dev

oapi-check:
	pnpm --package=@redocly/cli dlx redocly lint ./openapi/openapi.yml

oapi-gen:
	pnpm --package=@redocly/cli dlx redocly bundle ./openapi/openapi.yml -o /tmp/openapi.yml
	go -C ./server tool oapi-codegen -config ./oapi-codegen.yaml /tmp/openapi.yml
	mv /tmp/openapi.yml ./server/internal/swagger/openapi.yml

db-migrate-status:
	go -C ./server run ./cmd/migrate status

db-migrate-up:
	go -C ./server run ./cmd/migrate up

db-migrate-down:
	go -C ./server run ./cmd/migrate down

db-sqlc-gen:
	rm -rf ./server/internal/db/sqlc/*
	go -C ./server tool sqlc generate
