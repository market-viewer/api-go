package user

import "github.com/market-viewer/api-go/internal/db"

// PROFILE
type profileResponse struct {
	Username        string              `json:"username"`
	ApiKeyProviders []db.ApiKeyProvider `json:"apiKeyProviders"`
}

// UPDATE USERNAME
type usernameRequest struct {
	Username string `json:"username" validate:"username"`
}

type usernameResponse struct {
	Username string `json:"username"`
}

// API KEYS
type saveApiKeyRequest struct {
	Provider db.ApiKeyProvider `json:"endpoint" validate:"required,enum"`
	Value    string            `json:"keyValue" validate:"required"`
}

type deleteApiKeyRequest struct {
	Provider db.ApiKeyProvider `json:"endpoint" validate:"required,enum"`
}

type apiKeyResponse struct {
	Provider db.ApiKeyProvider `json:"endpoint"`
	Value    string            `json:"value"`
}
