package screen

import "github.com/market-viewer/api-go/internal/db"

type createScreenRequest struct {
	ScreenType db.ScreenType `json:"screenType" validate:"required,enum"`
}

type createScreenResponse struct {
	ID         int64         `json:"id"`
	ScreenType db.ScreenType `json:"screenType"`
	Position   int32         `json:"position"`
}
