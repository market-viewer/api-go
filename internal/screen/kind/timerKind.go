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

// pointer so that a missing value can be told apart from an empty one
type timerUpdateRequest struct {
	Name *string `json:"name" validate:"omitempty,min=1,max=20"`
}

func (timerKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return "", false
}

func (timerKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateTimerScreen(ctx, screenID)
	return err
}

func (timerKind) NewUpdateRequest() any { return &timerUpdateRequest{} }

func (timerKind) Update(ctx context.Context, q *db.Queries, screenID int64, req any) error {
	r := req.(*timerUpdateRequest)
	_, err := q.UpdateTimerScreen(ctx, db.UpdateTimerScreenParams{
		ScreenID: screenID,
		Name:     nullText(r.Name),
	})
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
