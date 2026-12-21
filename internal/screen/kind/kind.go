package kind

import (
	"context"

	"github.com/market-viewer/api-go/internal/db"
)

// differentiate between the screen types without having to have massive switches
type Kind interface {
	//api key the user needs for this screen, false if it doesn't need any
	RequiredKey() (db.ApiKeyProvider, bool)
	//create the concrete screen with default values
	Create(ctx context.Context, q *db.Queries, screenID int64) error
	//load the concrete screen and return it as the json response (every type has different fields, so any)
	Get(ctx context.Context, q *db.Queries, s db.Screen) (any, error)

	// create empty struct for a specific kind to bind the values into in the update
	NewUpdateRequest() any
	// replace the screen settings with the updates values
	Update(ctx context.Context, q *db.Queries, screenID int64, req any) error
}

// fields that every screen response has, embed it in the concrete response
type baseResponse struct {
	ID         int64         `json:"id"`
	ScreenType db.ScreenType `json:"screenType"`
	Position   int32         `json:"position"`
}

func newBaseResponse(s db.Screen) baseResponse {
	return baseResponse{ID: s.ID, ScreenType: s.Type, Position: s.Position}
}

type symbolValidator interface {
	ValidateSymbol(ctx context.Context, symbol, key string) error
}

func New(twelveData symbolValidator, coingecko symbolValidator) map[db.ScreenType]Kind {
	return map[db.ScreenType]Kind{
		db.ScreenTypeStock:  stockKind{twelveData},
		db.ScreenTypeCrypto: cryptoKind{coingecko},
		db.ScreenTypeClock:  clockKind{},
		db.ScreenTypeTimer:  timerKind{},
		db.ScreenTypeAiText: aiTextKind{},
	}
}
