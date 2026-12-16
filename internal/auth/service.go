package auth

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/market-viewer/api-go/internal/db"
)

type Service struct {
	q    *db.Queries
	pool *pgxpool.Pool
}

func NewService(q *db.Queries, pool *pgxpool.Pool) *Service { return &Service{q, pool} }

func (s *Service) register(ctx context.Context, username string, password string) {

}
