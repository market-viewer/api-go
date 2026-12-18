package device

import "github.com/google/uuid"

// CREATE + RENAME
type deviceNameRequest struct {
	Name string `json:"name" validate:"devicename"`
}

type createDeviceResponse struct {
	DeviceID   int64     `json:"deviceId"`
	DeviceHash uuid.UUID `json:"deviceHash"`
}

type deviceNameResponse struct {
	Name string `json:"name"`
}

// LIST
type deviceResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	ScreenCount int64  `json:"screenCount"`
}

// GET ONE
type deviceDetailResponse struct {
	Name string `json:"name"`
	Hash string `json:"hash"`
}
