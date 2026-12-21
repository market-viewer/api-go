package screen

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/db"
	"github.com/market-viewer/api-go/internal/screen/kind"
)

type Service struct {
	q     *db.Queries
	pool  *pgxpool.Pool
	kinds map[db.ScreenType]kind.Kind
}

func NewService(q *db.Queries, pool *pgxpool.Pool, kinds map[db.ScreenType]kind.Kind) *Service {
	return &Service{q: q, pool: pool, kinds: kinds}
}

const maxScreensPerDevice = 10

// errors
var errScreenCountExceeded = apperr.BadRequest("Maximum screen count")
var errDeviceNotFound = apperr.NotFound("Device not found")
var errScreenNotFound = apperr.NotFound("Screen not found")
var errMissingApiKey = apperr.BadRequest("Missing API key")
var errScreenTypeMismatch = apperr.BadRequest("screenType does not match the screen")

func (s *Service) create(ctx context.Context, t db.ScreenType, dID int64, uID int64) (db.Screen, error) {
	var screen db.Screen

	k, ok := s.kinds[t]
	if !ok {
		return db.Screen{}, fmt.Errorf("unknown screen type %q", t)
	}

	// check that the user has the api key required for the screen type
	if err := s.checkApiKey(ctx, k, uID); err != nil {
		return db.Screen{}, err
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.q.WithTx(tx)

		// check that the device belongs to the user
		_, err := qtx.GetDeviceByIdAndUser(ctx, db.GetDeviceByIdAndUserParams{
			ID:     dID,
			UserID: uID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return errDeviceNotFound
		}
		if err != nil {
			return fmt.Errorf("get device: %w", err)
		}

		//get the current screen count
		sCount, err := qtx.CountScreensByDevice(ctx, dID)
		if err != nil {
			return fmt.Errorf("get screen count: %w", err)
		}

		//screens per device have limit
		if sCount >= maxScreensPerDevice {
			return errScreenCountExceeded
		}

		// create the base shared screen
		screen, err = qtx.CreateScreen(ctx, db.CreateScreenParams{
			DeviceID: dID,
			Type:     t,
			Position: int32(sCount),
		})

		if err != nil {
			return err
		}

		// create the concrete screen
		if err := k.Create(ctx, qtx, screen.ID); err != nil {
			return fmt.Errorf("create %s screen: %w", t, err)
		}

		return nil
	})

	return screen, err
}

// partially update the screen settings, returns the updated screen
func (s *Service) update(ctx context.Context, t db.ScreenType, req any, dID, uID, sID int64) (any, error) {
	k, ok := s.kinds[t]
	if !ok {
		return nil, fmt.Errorf("unknown screen type %q", t)
	}

	// check that the device belongs to the user
	if err := s.deviceBelongsToUser(ctx, dID, uID); err != nil {
		return nil, err
	}

	// check that the screen belongs to the device
	screen, err := s.q.GetScreenByIdAndDeviceId(ctx, db.GetScreenByIdAndDeviceIdParams{ID: sID, DeviceID: dID})
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errScreenNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get screen: %w", err)
	}

	// the type of the screen can't change
	if screen.Type != t {
		return nil, errScreenTypeMismatch
	}

	if err := s.checkApiKey(ctx, k, uID); err != nil {
		return nil, err
	}

	// a single query, so no transaction needed
	if err := k.Update(ctx, s.q, sID, req); err != nil {
		return nil, fmt.Errorf("update %s screen: %w", t, err)
	}

	updated, err := k.Get(ctx, s.q, screen)
	if err != nil {
		return nil, fmt.Errorf("get %s screen: %w", t, err)
	}

	return updated, nil
}

func (s *Service) list(ctx context.Context, dID int64, uID int64) ([]any, error) {
	// check that the device belongs to the user
	if err := s.deviceBelongsToUser(ctx, dID, uID); err != nil {
		return nil, err
	}

	// base screens, already ordered by position
	screens, err := s.q.GetScreensForDevice(ctx, dID)
	if err != nil {
		return nil, fmt.Errorf("get screens: %w", err)
	}

	// load the concrete data for every screen
	out := make([]any, len(screens))
	for i, screen := range screens {
		k, ok := s.kinds[screen.Type]
		if !ok {
			return nil, fmt.Errorf("unknown screen type %q", screen.Type)
		}

		out[i], err = k.Get(ctx, s.q, screen)
		if err != nil {
			return nil, fmt.Errorf("get %s screen %d: %w", screen.Type, screen.ID, err)
		}
	}

	return out, nil
}

func (s *Service) delete(ctx context.Context, dID, uID int64, ids []int64) error {
	// check that the device belongs to the user
	if err := s.deviceBelongsToUser(ctx, dID, uID); err != nil {
		return err
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.q.WithTx(tx)

		// delete all screens by ids (check with the device id)
		rows, err := qtx.DeleteScreensByIds(ctx, db.DeleteScreensByIdsParams{
			DeviceID: dID, Ids: ids,
		})
		if err != nil {
			return fmt.Errorf("delete screens: %w", err)
		}
		if int64(len(ids)) != rows {
			return errScreenNotFound
		}

		// adjust the screens position after the deletion
		err = qtx.CompactScreenPositions(ctx, dID)
		if err != nil {
			return fmt.Errorf("compacting screen positions: %w", err)
		}

		return nil
	})

	return err
}

func (s *Service) reorder(ctx context.Context, dID, uID int64, ids []int64) error {
	// check that the device belongs to the user
	if err := s.deviceBelongsToUser(ctx, dID, uID); err != nil {
		return err
	}

	// make sure ALL screens are in the list
	count, err := s.q.CountScreensByDevice(ctx, dID)
	if err != nil {
		return fmt.Errorf("get screen count: %w", err)
	}

	if count != int64(len(ids)) {
		return apperr.BadRequest("Not all screens provided")
	}

	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qtx := s.q.WithTx(tx)

		// reorder all screens for given device
		rows, err := qtx.ReorderScreens(ctx, db.ReorderScreensParams{
			DeviceID: dID, Ids: ids,
		})
		if err != nil {
			return fmt.Errorf("reorder screens: %w", err)
		}
		if int64(len(ids)) != rows {
			return errScreenNotFound
		}

		return nil
	})

	return err
}

func (s *Service) deviceBelongsToUser(ctx context.Context, dID, uID int64) error {
	_, err := s.q.GetDeviceByIdAndUser(ctx, db.GetDeviceByIdAndUserParams{ID: dID, UserID: uID})
	if errors.Is(err, pgx.ErrNoRows) {
		return errDeviceNotFound
	}
	if err != nil {
		return fmt.Errorf("get device: %w", err)
	}

	return nil
}

func (s *Service) checkApiKey(ctx context.Context, k kind.Kind, userID int64) error {
	provider, required := k.RequiredKey()
	if !required {
		return nil
	}

	exists, err := s.q.ExistsApiKeyByUserAndProvider(ctx, db.ExistsApiKeyByUserAndProviderParams{
		UserID:   userID,
		Provider: provider,
	})
	if err != nil {
		return fmt.Errorf("check api key: %w", err)
	}
	if !exists {
		return errMissingApiKey
	}

	return nil
}
