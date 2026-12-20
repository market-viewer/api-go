package user

import (
	"context"
	"fmt"
	"net/http"

	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/db"
)

type Service struct {
	q          *db.Queries
	validators map[db.ApiKeyProvider]KeyValidator
}

func NewService(q *db.Queries, validators map[db.ApiKeyProvider]KeyValidator) *Service {
	return &Service{q, validators}
}

var errNotImplemented = apperr.New(http.StatusNotImplemented, "Not implemented")
var errUsrNotFound = apperr.NotFound("User not found")
var errUsernameTaken = apperr.BadRequest("Username is already taken")

type KeyValidator interface {
	ValidateKey(ctx context.Context, key string) error
}

// username + providers the user has an api key for
func (s *Service) profile(ctx context.Context, userID int64) (string, []db.ApiKeyProvider, error) {
	// get the username
	u, err := s.q.GetUserById(ctx, userID)
	if err != nil {
		return "", nil, fmt.Errorf("get user: %w", err)
	}

	/// get the saved api keys
	providers, err := s.q.GetApiKeyProvidersByUser(ctx, userID)
	if err != nil {
		return "", nil, fmt.Errorf("get api key providers: %w", err)
	}

	return u.Username, providers, nil
}

func (s *Service) updateUsername(ctx context.Context, userID int64, username string) error {
	err := s.q.UpdateUsername(ctx, db.UpdateUsernameParams{ID: userID, Username: username})
	if db.IsUniqueViolation(err) {
		return errUsernameTaken
	}
	if err != nil {
		return fmt.Errorf("update username: %w", err)
	}
	return nil
}

func (s *Service) delete(ctx context.Context, userID int64) error {
	// also deletes the devices, screens, api keys and recovery codes (ON DELETE CASCADE)
	if err := s.q.DeleteUser(ctx, userID); err != nil {
		return fmt.Errorf("delete user: %w", err)
	}
	return nil
}

func (s *Service) listApiKeys(ctx context.Context, userID int64) ([]db.ApiKey, error) {
	// TODO: decrypt the values
	return nil, errNotImplemented
}

// creates the key, or replaces the value if the user already has one for the provider
func (s *Service) saveApiKey(ctx context.Context, userID int64, provider db.ApiKeyProvider, value string) error {
	// TODO: check the key with the provider, encrypt the value
	return errNotImplemented
}

func (s *Service) deleteApiKey(ctx context.Context, userID int64, provider db.ApiKeyProvider) error {
	rows, err := s.q.DeleteApiKey(ctx, db.DeleteApiKeyParams{UserID: userID, Provider: provider})
	if err != nil {
		return fmt.Errorf("delete api key: %w", err)
	}
	if rows == 0 {
		return apperr.NotFound(fmt.Sprintf("No API key for provider: %s", provider))
	}

	return nil
}
