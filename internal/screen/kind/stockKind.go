package kind

import (
	"context"

	"github.com/market-viewer/api-go/internal/db"
)

type stockKind struct{}

type stockResponse struct {
	baseResponse                    // embedded base screen
	Symbol        string            `json:"symbol"`
	TimeFrame     db.AssetTimeFrame `json:"timeFrame"`
	DisplayGraph  bool              `json:"displayGraph"`
	GraphType     db.GraphType      `json:"graphType"`
	SimpleDisplay bool              `json:"simpleDisplay"`
	FetchInterval int32             `json:"fetchInterval"`
}

func (stockKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return db.ApiKeyProviderTwelveData, true
}

func (stockKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateStockScreen(ctx, screenID)
	return err
}

func (stockKind) Get(ctx context.Context, q *db.Queries, s db.Screen) (any, error) {
	st, err := q.GetStockScreen(ctx, s.ID)
	if err != nil {
		return nil, err
	}

	return stockResponse{
		baseResponse:  newBaseResponse(s),
		Symbol:        st.Symbol,
		TimeFrame:     st.TimeFrame,
		DisplayGraph:  st.DisplayGraph,
		GraphType:     st.GraphType,
		SimpleDisplay: st.SimpleDisplay,
		FetchInterval: st.FetchIntervalMinutes,
	}, nil
}
