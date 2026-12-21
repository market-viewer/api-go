package provider

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
)

type CoinGecko struct {
	client *http.Client
}

func NewCoinGecko(c *http.Client) *CoinGecko { return &CoinGecko{c} }

// validate the coingecko api key
func (p *CoinGecko) ValidateKey(ctx context.Context, key string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"https://api.coingecko.com/api/v3/ping", nil)
	if err != nil {
		return err
	}
	req.Header.Set("x-cg-demo-api-key", key)

	res, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("coingecko ping: %w", err)
	}
	defer res.Body.Close()

	switch res.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusUnauthorized:
		return ErrInvalidKey
	default:
		return fmt.Errorf("coingecko ping: status %d", res.StatusCode)
	}

}

// and more simillar things
// func (p *CoinGecko) GetPrice()

func (p *CoinGecko) ValidateSymbol(ctx context.Context, symbol, key string) error {
	if rand.Float64() > 0.5 {
		return fmt.Errorf("Invalid symbol")
	}
	return nil
}
