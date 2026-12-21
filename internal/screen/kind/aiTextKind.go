package kind

import (
	"context"

	"github.com/market-viewer/api-go/internal/db"
)

type aiTextKind struct{}

type aiTextResponse struct {
	baseResponse
	Prompt             string `json:"prompt"`
	FetchIntervalHours int32  `json:"fetchIntervalHours"`
}

// all values are pointers so that a missing value can be told apart from a zero value
type aiTextUpdateRequest struct {
	Prompt             *string `json:"prompt" validate:"omitempty,min=5,max=500"`
	FetchIntervalHours *int32  `json:"fetchIntervalHours" validate:"omitempty,min=1"`
}

func (aiTextKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return db.ApiKeyProviderGemini, true
}

func (aiTextKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateAITextScreen(ctx, screenID)
	return err
}

func (aiTextKind) NewUpdateRequest() any { return &aiTextUpdateRequest{} }

func (aiTextKind) Update(ctx context.Context, q *db.Queries, screenID int64, req any) error {
	r := req.(*aiTextUpdateRequest)
	_, err := q.UpdateAITextScreen(ctx, db.UpdateAITextScreenParams{
		ScreenID:           screenID,
		Prompt:             nullText(r.Prompt),
		FetchIntervalHours: nullInt4(r.FetchIntervalHours),
	})
	return err
}

func (aiTextKind) Get(ctx context.Context, q *db.Queries, s db.Screen) (any, error) {
	ai, err := q.GetAITextScreen(ctx, s.ID)
	if err != nil {
		return nil, err
	}

	return aiTextResponse{
		baseResponse:       newBaseResponse(s),
		Prompt:             ai.Prompt,
		FetchIntervalHours: ai.FetchIntervalHours,
	}, nil
}
