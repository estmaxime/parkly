// Package service holds the parking-operation use cases: listings, their
// photos and their reviews.
package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"
	"github.com/estmaxime/parkly/services/shared/logger"

	"github.com/estmaxime/parkly/services/parking-operation/internal/domain/entity"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/dto"
	"github.com/estmaxime/parkly/services/parking-operation/internal/service/errs"
)

// ParkingReader loads one listing. The photo and review services use it to
// check that a listing exists and who owns it.
type ParkingReader interface {
	GetParkingByID(ctx context.Context, id uuid.UUID) (*dto.Parking, error)
}

// Caller is the signed-in user a request runs for.
type Caller struct {
	UserID uuid.UUID
	Role   auth.Role
}

// IsAdmin reports whether the caller may manage every listing.
func (c Caller) IsAdmin() bool {
	return c.Role == auth.RoleAdmin
}

// authorizeParkingOwner lets only the listing's owner or an admin change a
// listing or its photos. It is the one place this rule is checked.
func authorizeParkingOwner(ownerID entity.UserID, caller Caller) error {
	if !caller.IsAdmin() && ownerID.UUID() != caller.UserID {
		return errs.ErrNotOwner("only the parking's owner or an admin can change it")
	}

	return nil
}

// authorizeParking loads the listing and checks that caller may change it.
func authorizeParking(ctx context.Context, parkings ParkingReader, caller Caller, parkingID uuid.UUID) error {
	p, err := parkings.GetParkingByID(ctx, parkingID)
	if err != nil {
		return asAppError(err)
	}

	return authorizeParkingOwner(p.Parking.OwnerID, caller)
}

// asAppError keeps an *errs.AppError as it is and maps anything else as a
// repository error.
func asAppError(err error) *errs.AppError {
	var appErr *errs.AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	return errs.MapRepoError(err)
}

// innermost returns the text of the deepest error err wraps: the domain's own
// message, without the operation prefixes added on the way up.
func innermost(err error) string {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return err.Error()
		}

		err = next
	}
}

// bestEffort logs a failed cache write. The cache only saves database reads,
// so the request still succeeds; a stale entry expires with its TTL.
func bestEffort(ctx context.Context, what string, err error) {
	if err == nil {
		return
	}

	if l, ok := logger.FromCtx(ctx); ok {
		l.Warn("cache "+what+" failed", zap.Error(err))
	}
}
