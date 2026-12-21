package kind

import (
	"context"
	"fmt"

	"github.com/market-viewer/api-go/internal/db"
	"github.com/market-viewer/api-go/internal/timezone"
)

type clockKind struct{}

type clockResponse struct {
	baseResponse
	Timezone     string        `json:"timezone"`
	TimezoneCode string        `json:"timezoneCode"` // not in the db, computed from the timezone
	ClockType    db.ClockType  `json:"clockType"`
	TimeFormat   db.TimeFormat `json:"timeFormat"`
}

// all values are pointers so that a missing value can be told apart from a zero value
type clockUpdateRequest struct {
	Timezone   *string        `json:"timezone" validate:"omitempty,timezone"`
	ClockType  *db.ClockType  `json:"clockType" validate:"omitempty,enum"`
	TimeFormat *db.TimeFormat `json:"timeFormat" validate:"omitempty,enum"`
}

func (clockKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return "", false
}

func (clockKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateClockScreen(ctx, screenID)
	return err
}

func (clockKind) NewUpdateRequest() any { return &clockUpdateRequest{} }

func (clockKind) Update(ctx context.Context, q *db.Queries, screenID int64, req any) error {
	r := req.(*clockUpdateRequest)
	_, err := q.UpdateClockScreen(ctx, db.UpdateClockScreenParams{
		ScreenID:   screenID,
		Timezone:   nullText(r.Timezone),
		ClockType:  nullClockType(r.ClockType),
		TimeFormat: nullTimeFormat(r.TimeFormat),
	})
	return err
}

func (clockKind) Get(ctx context.Context, q *db.Queries, s db.Screen) (any, error) {
	cl, err := q.GetClockScreen(ctx, s.ID)
	if err != nil {
		return nil, err
	}

	code, ok := timezone.Code(cl.Timezone)
	if !ok {
		return nil, fmt.Errorf("unknown timezone %q", cl.Timezone)
	}

	return clockResponse{
		baseResponse: newBaseResponse(s),
		Timezone:     cl.Timezone,
		TimezoneCode: code,
		ClockType:    cl.ClockType,
		TimeFormat:   cl.TimeFormat,
	}, nil
}
