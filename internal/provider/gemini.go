package provider

import (
	"context"
	"fmt"
	"net/http"
)

type Gemini struct {
	client *http.Client
}

func NewGemini(c *http.Client) *Gemini { return &Gemini{c} }

// validate the gemini api key
func (p *Gemini) ValidateKey(ctx context.Context, key string) error {
	// listing the models doesn't use any tokens
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://generativelanguage.googleapis.com/v1/models?pageSize=1", nil)
	if err != nil {
		return err
	}
	req.Header.Set("x-goog-api-key", key)

	res, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("gemini models: %w", err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		return nil
	// gemini returns 400 for an unknown key, 403 for a key that can't use the api
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden:
		return ErrInvalidKey
	default:
		return fmt.Errorf("gemini models: status %d", res.StatusCode)
	}
}
