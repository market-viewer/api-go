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

func (aiTextKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return db.ApiKeyProviderGemini, true
}

func (aiTextKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateAITextScreen(ctx, screenID)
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
