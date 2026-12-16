package auth

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/db"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	q    *db.Queries
	pool *pgxpool.Pool
}

func NewService(q *db.Queries, pool *pgxpool.Pool) *Service { return &Service{q, pool} }

// type registerOutput struct {
// 	Id int64
// 	Name string

// }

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

	recoveryCodes := generateRecoveryCodes()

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

		for _, code := range recoveryCodes {
			codeHash, err := bcrypt.GenerateFromPassword([]byte(code), bcrypt.DefaultCost)

			if err != nil {
				return fmt.Errorf("recovery code hash: %w", err)
			}

			qtx.CreateRecoveryCode(ctx, db.CreateRecoveryCodeParams{
				UserID:     u.ID,
				HashedCode: string(codeHash),
			})
		}
		// commit the transaction by returning nil
		return nil
	})

	if err != nil {
		return nil, err
	}

	return recoveryCodes, nil

}

func generateRecoveryCodes() []string {
	return []string{"key-one", "key-two"}
}
