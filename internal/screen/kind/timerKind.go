package kind

import (
	"context"

	"github.com/market-viewer/api-go/internal/db"
)

type timerKind struct{}

type timerResponse struct {
	baseResponse
	Name string `json:"name"`
}

func (timerKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return "", false
}

func (timerKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateTimerScreen(ctx, screenID)
	return err
}

func (timerKind) Get(ctx context.Context, q *db.Queries, s db.Screen) (any, error) {
	t, err := q.GetTimerScreen(ctx, s.ID)
	if err != nil {
		return nil, err
	}

	return timerResponse{
		baseResponse: newBaseResponse(s),
		Name:         t.Name,
	}, nil
}
