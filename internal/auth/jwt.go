package auth

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/market-viewer/api-go/internal/config"
)

type tokenType string

const (
	accessToken  tokenType = "access"
	refreshToken tokenType = "refresh"
)

type claims struct {
	TokenVersion int32     `json:"tv"`
	Type         tokenType `json:"typ"`
	jwt.RegisteredClaims
}

type jwtManager struct {
	cfg config.JWTConfig
}

func NewJwtManager(cfg config.JWTConfig) *jwtManager {
	return &jwtManager{cfg: cfg}
}

func (m *jwtManager) create(userID int64, tokenVersion int32, typ tokenType) (string, error) {
	ttl := m.cfg.Expiration
	if typ == refreshToken {
		ttl = m.cfg.RefreshExpiration
	}

	now := time.Now()
	c := claims{
		Type:         typ,
		TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
		},
	}

	return jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(m.cfg.Secret))
}

// createPair creates an access and a refresh token with the same token version
func (m *jwtManager) createPair(userID int64, tokenVersion int32) (access, refresh string, err error) {
	access, err = m.create(userID, tokenVersion, accessToken)
	if err != nil {
		return "", "", fmt.Errorf("create access token: %w", err)
	}

	refresh, err = m.create(userID, tokenVersion, refreshToken)
	if err != nil {
		return "", "", fmt.Errorf("create refresh token: %w", err)
	}

	return access, refresh, nil
}

func (m *jwtManager) parse(tokenStr string, wantTyp tokenType) (*claims, error) {
	var c claims

	_, err := jwt.ParseWithClaims(tokenStr, &c, func(*jwt.Token) (any, error) { return []byte(m.cfg.Secret), nil },
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), // accept only HS256
	)

	if err != nil {
		return nil, err
	}

	if c.Type != wantTyp {
		return nil, fmt.Errorf("wrong token type")
	}

	return &c, nil
}
