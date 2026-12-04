package util

import (
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"
)

func Time2pgTimestampz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}
func Uuid2pgUuid(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}
