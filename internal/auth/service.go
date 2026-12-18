package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/config"
	"github.com/market-viewer/api-go/internal/db"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	q    *db.Queries
	pool *pgxpool.Pool
	jwt  jwtManager
}

func NewService(q *db.Queries, pool *pgxpool.Pool, cfg config.JWTConfig) *Service {
	return &Service{q, pool, *NewJwtManager(cfg)}
}

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummpy-password"), bcrypt.DefaultCost)

// NOTE: i am returning the custom 'http' errors directly to avoid creating custom other errors which would correct for this layer - but fuck it
func (s *Service) register(ctx context.Context, username string, password string) ([]string, error) {
	exists, err := s.q.ExistsUserByUsername(ctx, username)

	if err != nil {
		return nil, err
	}

	if exists {
		return nil, apperr.BadRequest("username already exists")
	}

	//hash the password
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	recoveryCodes := generateAllCodes()

	// createParams := db.CreateUserParams{Username: req.Username, Password: req.Password}

	// create user nad save recovery codes in transaction
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.q.WithTx(tx)

		u, err := qtx.CreateUser(ctx, db.CreateUserParams{
			Username: username,
			Password: string(hash),
		})

		if err != nil {
			return fmt.Errorf("create user: %w", err)
		}

		// save every recovery code hashed
		for _, code := range recoveryCodes {
			codeHash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)

			if err != nil {
				return fmt.Errorf("recovery code hash: %w", err)
			}

			if err := qtx.CreateRecoveryCode(ctx, db.CreateRecoveryCodeParams{
				UserID:     u.ID,
				HashedCode: string(codeHash),
			}); err != nil {
				return fmt.Errorf("save recovery code: %w", err)
			}

		}
		// commit the transaction by returning nil
		return nil
	})

	if err != nil {
		return nil, err
	}

	return recoveryCodes, nil

}

func (s *Service) login(ctx context.Context, username string, password string) (access string, refresh string, err error) {
	u, err := s.q.GetUserByUsername(ctx, username)

	// user doesnt exist by username
	if errors.Is(err, pgx.ErrNoRows) {
		// dummy password hash so that client doesn't see the difference between missing username and wrong password (timing attack)
		bcrypt.CompareHashAndPassword(dummyHash, []byte("password"))
		return "", "", apperr.Unauthorized("Invalid credentials")
	}
	if err != nil {
		return "", "", fmt.Errorf("get user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)); err != nil {
		return "", "", apperr.Unauthorized("Invalid credentials")
	}

	return s.jwt.createPair(u.ID, u.TokenVersion)
}

func (s *Service) refresh(ctx context.Context, refreshInput string) (access string, refresh string, err error) {
	c, err := s.jwt.parse(refreshInput, refreshToken)

	if err != nil {
		return "", "", apperr.Unauthorized("Invalid token")
	}

	userID, err := strconv.ParseInt(c.Subject, 10, 64)
	if err != nil {
		return "", "", apperr.Unauthorized("Invalid token")
	}

	tokenVersion, err := s.q.GetUserTokenVersion(ctx, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", apperr.Unauthorized("Invalid token")
	}
	if err != nil {
		return "", "", fmt.Errorf("get token version: %w", err)
	}
	if tokenVersion != c.TokenVersion { // check if the token version match
		return "", "", apperr.Unauthorized("Invalid token")
	}

	return s.jwt.createPair(userID, tokenVersion)
}

// recovery code generation
func generateRecoveryCode() string {
	return rand.Text()[:4] + "-" + rand.Text()[:4]
}

func generateAllCodes() []string {
	out := make([]string, 4)

	for i := range 4 {
		out[i] = generateRecoveryCode()
	}

	return out
}
