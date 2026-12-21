package kind

import (
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/market-viewer/api-go/internal/db"
)

// convert the optional request fields (nil = not sent) to the nullable query params (NULL = keep the old value)

func nullText(p *string) pgtype.Text {
	if p == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *p, Valid: true}
}

func nullBool(p *bool) pgtype.Bool {
	if p == nil {
		return pgtype.Bool{}
	}
	return pgtype.Bool{Bool: *p, Valid: true}
}

func nullInt4(p *int32) pgtype.Int4 {
	if p == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *p, Valid: true}
}

func nullTimeFrame(p *db.AssetTimeFrame) db.NullAssetTimeFrame {
	if p == nil {
		return db.NullAssetTimeFrame{}
	}
	return db.NullAssetTimeFrame{AssetTimeFrame: *p, Valid: true}
}

func nullGraphType(p *db.GraphType) db.NullGraphType {
	if p == nil {
		return db.NullGraphType{}
	}
	return db.NullGraphType{GraphType: *p, Valid: true}
}

func nullClockType(p *db.ClockType) db.NullClockType {
	if p == nil {
		return db.NullClockType{}
	}
	return db.NullClockType{ClockType: *p, Valid: true}
}

func nullTimeFormat(p *db.TimeFormat) db.NullTimeFormat {
	if p == nil {
		return db.NullTimeFormat{}
	}
	return db.NullTimeFormat{TimeFormat: *p, Valid: true}
}
