package kind

import (
	"context"

	"github.com/market-viewer/api-go/internal/db"
)

type cryptoKind struct{ coingecko symbolValidator }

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

// all values are pointers so that a missing value can be told apart from a zero value
type cryptoUpdateRequest struct {
	AssetName     *string            `json:"assetName" validate:"omitempty,min=1,max=255"`
	Currency      *string            `json:"currency" validate:"omitempty,min=1,max=10"`
	TimeFrame     *db.AssetTimeFrame `json:"timeFrame" validate:"omitempty,enum"`
	DisplayGraph  *bool              `json:"displayGraph"`
	GraphType     *db.GraphType      `json:"graphType" validate:"omitempty,enum"`
	SimpleDisplay *bool              `json:"simpleDisplay"`
	FetchInterval *int32             `json:"fetchInterval" validate:"omitempty,min=2"`
}

func (cryptoKind) RequiredKey() (db.ApiKeyProvider, bool) {
	return db.ApiKeyProviderCoingecko, true
}

func (cryptoKind) Create(ctx context.Context, q *db.Queries, screenID int64) error {
	_, err := q.CreateCryptoScreen(ctx, screenID)
	return err
}

func (cryptoKind) NewUpdateRequest() any { return &cryptoUpdateRequest{} }

func (c cryptoKind) Update(ctx context.Context, q *db.Queries, screenID int64, req any) error {
	// TODO: here check if the asset is correct
	r := req.(*cryptoUpdateRequest)
	// validate the asset name if it is being updated
	if r.AssetName != nil {
		if err := c.coingecko.ValidateSymbol(ctx, *r.AssetName, ""); err != nil {
			return err
		}
	}

	_, err := q.UpdateCryptoScreen(ctx, db.UpdateCryptoScreenParams{
		ScreenID:             screenID,
		AssetName:            nullText(r.AssetName),
		Currency:             nullText(r.Currency),
		TimeFrame:            nullTimeFrame(r.TimeFrame),
		DisplayGraph:         nullBool(r.DisplayGraph),
		GraphType:            nullGraphType(r.GraphType),
		SimpleDisplay:        nullBool(r.SimpleDisplay),
		FetchIntervalMinutes: nullInt4(r.FetchInterval),
	})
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
