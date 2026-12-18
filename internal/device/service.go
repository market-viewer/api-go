package device

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/db"
)

type Service struct {
	q *db.Queries
}

func NewService(q *db.Queries) *Service { return &Service{q} }

// every query also filters by user_id, so a user can never see or change someone else's device
// (another user's device id gives the same 404 as a non-existing one)
var errNotFound = apperr.NotFound("Device not found")

func (s *Service) list(ctx context.Context, userID int64) ([]db.GetDevicesWithScreenCountByUserRow, error) {
	devices, err := s.q.GetDevicesWithScreenCountByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list devices: %w", err)
	}
	return devices, nil
}

func (s *Service) get(ctx context.Context, id, userID int64) (db.Device, error) {
	d, err := s.q.GetDeviceByIdAndUser(ctx, db.GetDeviceByIdAndUserParams{ID: id, UserID: userID})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Device{}, errNotFound
	}
	if err != nil {
		return db.Device{}, fmt.Errorf("get device: %w", err)
	}
	return d, nil
}

func (s *Service) create(ctx context.Context, userID int64, name string) (db.Device, error) {
	// no check if the device with the name exists, the UNIQUE constraint in the db return error anyways
	d, err := s.q.CreateDevice(ctx, db.CreateDeviceParams{UserID: userID, Name: name})
	if isUniqueViolation(err) {
		return db.Device{}, nameTakenErr(name)
	}
	if err != nil {
		return db.Device{}, fmt.Errorf("create device: %w", err)
	}
	return d, nil
}

func (s *Service) rename(ctx context.Context, id, userID int64, name string) (db.Device, error) {
	// renaming to the same name is fine: the row doesn't conflict with itself
	d, err := s.q.UpdateDeviceName(ctx, db.UpdateDeviceNameParams{ID: id, UserID: userID, Name: name})
	if errors.Is(err, pgx.ErrNoRows) {
		return db.Device{}, errNotFound
	}
	if isUniqueViolation(err) {
		return db.Device{}, nameTakenErr(name)
	}
	if err != nil {
		return db.Device{}, fmt.Errorf("rename device: %w", err)
	}
	return d, nil
}

func (s *Service) delete(ctx context.Context, id, userID int64) error {
	// screens are removed by ON DELETE CASCADE
	rows, err := s.q.DeleteDevice(ctx, db.DeleteDeviceParams{ID: id, UserID: userID})
	if err != nil {
		return fmt.Errorf("delete device: %w", err)
	}
	if rows == 0 {
		return errNotFound
	}
	return nil
}

func nameTakenErr(name string) error {
	return apperr.BadRequest(fmt.Sprintf("Device with name '%s' already exists on your account", name))
}

// if the pg query returned error because of the unique violation
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation
}
