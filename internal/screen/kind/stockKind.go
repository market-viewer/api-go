package kind

import (
	"context"

	"github.com/market-viewer/api-go/internal/db"
)

type stockKind struct{ twelveData symbolValidator }

type stockResponse struct {
	baseResponse                    // embedded base screen
	Symbol        string            `json:"symbol"`
	TimeFrame     db.AssetTimeFrame `json:"timeFrame"`
	DisplayGraph  bool              `json:"displayGraph"`
	GraphType     db.GraphType      `json:"graphType"`
	SimpleDisplay bool              `json:"simpleDisplay"`
	FetchInterval int32             `json:"fetchInterval"`
}

// all values are pointers so that i can tell the difference between missing value and zero value
type stockUpdateRequest struct {
	Symbol        *string            `json:"symbol" validate:"omitempty,min=1,max=20"`
	TimeFrame     *db.AssetTimeFrame `json:"timeFrame" validate:"omitempty,enum"`
	DisplayGraph  *bool              `json:"displayGraph"`
	GraphType     *db.GraphType      `json:"graphType" validate:"omitempty,enum"`
	SimpleDisplay *bool              `json:"simpleDisplay"`
	FetchInterval *int32             `json:"fetchInterval" validate:"omitempty,min=2"`
}

func (stockKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return db.ApiKeyProviderTwelveData, true
}

func (stockKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateStockScreen(ctx, screenID)
	return err
}

func (stockKind) NewUpdateRequest() any { return &stockUpdateRequest{} }

func (s stockKind) Update(ctx context.Context, q *db.Queries, screenID int64, req any) error {
	// TODO: here check if the asset is correct

	r := req.(*stockUpdateRequest)
	_, err := q.UpdateStockScreen(ctx, db.UpdateStockScreenParams{
		ScreenID:             screenID,
		Symbol:               nullText(r.Symbol),
		TimeFrame:            nullTimeFrame(r.TimeFrame),
		DisplayGraph:         nullBool(r.DisplayGraph),
		GraphType:            nullGraphType(r.GraphType),
		SimpleDisplay:        nullBool(r.SimpleDisplay),
		FetchIntervalMinutes: nullInt4(r.FetchInterval),
	})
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
