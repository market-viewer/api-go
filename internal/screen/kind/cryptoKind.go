package kind

import (
	"context"

	"github.com/market-viewer/api-go/internal/db"
)

type cryptoKind struct{}

type cryptoResponse struct {
	baseResponse
	AssetName     string            `json:"assetName"`
	Currency      string            `json:"currency"`
	TimeFrame     db.AssetTimeFrame `json:"timeFrame"`
	DisplayGraph  bool              `json:"displayGraph"`
	GraphType     db.GraphType      `json:"graphType"`
	SimpleDisplay bool              `json:"simpleDisplay"`
	FetchInterval int32             `json:"fetchInterval"`
}

func (cryptoKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return db.ApiKeyProviderCoingecko, true
}

func (cryptoKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateCryptoScreen(ctx, screenID)
	return err
}

func (cryptoKind) Get(ctx context.Context, q *db.Queries, s db.Screen) (any, error) {
	cr, err := q.GetCryptoScreen(ctx, s.ID)
	if err != nil {
		return nil, err
	}

	return cryptoResponse{
		baseResponse:  newBaseResponse(s),
		AssetName:     cr.AssetName,
		Currency:      cr.Currency,
		TimeFrame:     cr.TimeFrame,
		DisplayGraph:  cr.DisplayGraph,
		GraphType:     cr.GraphType,
		SimpleDisplay: cr.SimpleDisplay,
		FetchInterval: cr.FetchIntervalMinutes,
	}, nil
}
