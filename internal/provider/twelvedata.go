package provider

import (
	"context"
	"fmt"
	"net/http"
)

type TwelveData struct {
	client *http.Client
}

func NewTwelveData(c *http.Client) *TwelveData { return &TwelveData{c} }

// validate the twelve data api key
func (p *TwelveData) ValidateKey(ctx context.Context, key string) error {
	// checking the usage doesn't cost any api credits
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.twelvedata.com/api_usage", nil)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "apikey "+key)

	res, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("twelve data usage: %w", err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return ErrInvalidKey
	default:
		return fmt.Errorf("twelve data usage: status %d", res.StatusCode)
	}
}

func (p *TwelveData) ValidateSymbol(ctx context.Context, symbol, key string) error {
	return nil
}
