package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	appdto "github.com/estmaxime/parkly/internal/application/dto"
	"github.com/estmaxime/parkly/internal/infrastructure/repository/postgres/dto"
	"github.com/jackc/pgx/v5"

	"github.com/estmaxime/parkly/internal/domain/entity"
	"github.com/estmaxime/parkly/internal/infrastructure/repository/errs"
	"github.com/estmaxime/parkly/pkg/storage/postgres"
	"github.com/google/uuid"
)

type UserRepository struct {
	db *postgres.DB
}

func NewUserRepository(db *postgres.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (u *UserRepository) Create(ctx context.Context, user *entity.User) (uuid.UUID, error) {
	const op = "postgres.(UserRepository).Create"

	userDTO := dto.FromUserEntity(user)

	query, args, err := u.db.Builder.
		Insert(userTable).
		Columns(idColumn, firstNameColumn, lastNameColumn, passwordColumn,
			emailColumn, photoIDColumn, roleColumn,
			createdAtColumn, updatedAtColumn).
		Values(userDTO.ID, userDTO.FirstName, userDTO.LastName, userDTO.Password,
			userDTO.Email, userDTO.PhotoID, userDTO.Role, userDTO.CreatedAt, userDTO.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return uuid.Nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var id uuid.UUID
	row := u.db.QueryRow(ctx, query, args...)
	err = row.Scan(&id)
	if err != nil {
		if postgres.UniqueConstraintViolation(err) {
			return uuid.Nil, errs.ErrEmailAlreadyExists
		}
		if translated := errs.TranslatePG(err); errors.Is(err, translated) {
			return uuid.Nil, translated
		}
		return uuid.Nil, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return id, nil
}

func (u *UserRepository) GetByID(ctx context.Context, userID entity.UserID) (*entity.User, error) {
	const op = "postgres.(UserRepository).GetByID"
	var userDTO dto.UserDTO
	query, args, err := u.db.Builder.
		Select(idColumn, firstNameColumn, lastNameColumn, passwordColumn,
			emailColumn, roleColumn, photoIDColumn, "stripe_customer_id",
			createdAtColumn, updatedAtColumn).
		From(userTable).
		Where(sq.Eq{"id": userID.UUID()}).
		Where(sq.Expr(deletedAtColumn + " IS NULL")).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	err = u.db.QueryRow(ctx, query, args...).Scan(
		&userDTO.ID, &userDTO.FirstName, &userDTO.LastName,
		&userDTO.Password, &userDTO.Email, &userDTO.Role,
		&userDTO.PhotoID, &userDTO.StripeCustomerID, &userDTO.CreatedAt, &userDTO.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user, err := userDTO.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
	}

	return user, nil
}

func (u *UserRepository) GetAll(ctx context.Context, filter *appdto.UserFilter, limit, offset uint64) ([]*entity.User, error) {
	const op = "postgres.(UserRepository).GetAll"

	if filter != nil && filter.Role != nil {
		if _, err := entity.NewUserRoleFromString(*filter.Role); err != nil {
			return nil, errs.ErrInvalidUserRole
		}
	}

	f := dto.UserFilterDTOFromApplicationFilter(filter)
	where := sq.And{}
	if f.SearchQuery != nil {
		pattern := "%" + *f.SearchQuery + "%"
		where = append(where, sq.Or{
			sq.ILike{firstNameColumn: pattern},
			sq.ILike{lastNameColumn: pattern},
			sq.ILike{emailColumn: pattern},
		})
	}

	if f.Role != nil {
		where = append(where, sq.Eq{roleColumn: *f.Role})
	}

	query, args, err := u.db.Builder.
		Select(idColumn, firstNameColumn, lastNameColumn, passwordColumn,
			emailColumn, roleColumn, photoIDColumn, "stripe_customer_id",
			createdAtColumn, updatedAtColumn).
		From(userTable).
		Where(where).
		Where(sq.Expr(deletedAtColumn + " IS NULL")).
		OrderBy(createdAtColumn + " desc").
		Limit(limit).
		Offset(offset).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	rows, err := u.db.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute query: %w", op, err)
	}
	defer rows.Close()

	var users []*entity.User
	for rows.Next() {
		var userDTO dto.UserDTO
		err = rows.Scan(
			&userDTO.ID, &userDTO.FirstName, &userDTO.LastName,
			&userDTO.Password, &userDTO.Email, &userDTO.Role,
			&userDTO.PhotoID, &userDTO.StripeCustomerID, &userDTO.CreatedAt, &userDTO.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("%s: scan row: %w", op, err)
		}

		var user *entity.User
		user, err = userDTO.ToEntity()
		if err != nil {
			return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
		}
		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: iterate rows: %w", op, err)
	}

	return users, nil
}

func (u *UserRepository) Count(ctx context.Context) (int64, error) {
	const op = "postgres.(UserRepository).Count"

	query, args, err := u.db.Builder.
		Select("COUNT(*)").
		From(userTable).
		Where(sq.Expr(deletedAtColumn + " IS NULL")).
		ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: build query: %w", op, err)
	}

	var count int64
	err = u.db.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("%s: execute query: %w", op, err)
	}

	return count, nil
}

func (u *UserRepository) GetByEmail(ctx context.Context, email string) (*entity.User, error) {
	const op = "postgres.(UserRepository).GetByEmail"
	var userDTO dto.UserDTO
	query, args, err := u.db.Builder.
		Select(idColumn, firstNameColumn, lastNameColumn, passwordColumn,
			emailColumn, roleColumn, photoIDColumn, "stripe_customer_id",
			createdAtColumn, updatedAtColumn).
		From(userTable).
		Where(sq.Eq{"email": email}).
		Where(sq.Expr(deletedAtColumn + " IS NULL")).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	err = u.db.QueryRow(ctx, query, args...).Scan(
		&userDTO.ID, &userDTO.FirstName, &userDTO.LastName,
		&userDTO.Password, &userDTO.Email, &userDTO.Role,
		&userDTO.PhotoID, &userDTO.StripeCustomerID, &userDTO.CreatedAt, &userDTO.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrUserNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	user, err := userDTO.ToEntity()
	if err != nil {
		return nil, fmt.Errorf("%s: convert to entity: %w", op, err)
	}

	return user, nil
}

func (u *UserRepository) Delete(ctx context.Context, userID entity.UserID) error {
	const op = "postgres.(UserRepository).Delete"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set(deletedAtColumn, time.Now()).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()

	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}

	return nil
}

// deleteCascadeLockQuery takes the confirm lock (see confirmLockClass) of every listing whose bookings
// DeleteCascade changes: the user's own and the ones they booked ($1 = confirmLockClass, $2 = user id).
// Two deletions can share a listing, so the locks are always taken in the order of their keys.
const deleteCascadeLockQuery = "SELECT pg_advisory_xact_lock($1, k.key) FROM (" +
	"SELECT DISTINCT hashtext(p.id::text) AS key FROM " + parkingTable + " p " +
	"WHERE p.owner_id = $2 OR p.id IN (SELECT parking_id FROM " + bookingTable + " WHERE user_id = $2) " +
	"ORDER BY key) k"

// DeleteCascade soft-deletes the user, every listing they own, and every booking they made or that is
// on those listings, in one transaction. It runs the same way whoever deletes the account, the user or
// an admin, so a deleted owner's listings never stay on the map or open for booking.
//
// Open bookings must have been cancelled and refunded before (BookingService.CancelAccountBookings). If
// any is left, for example one made since, nothing is deleted and it returns ErrOpenBookingsLeft.
func (u *UserRepository) DeleteCascade(ctx context.Context, userID entity.UserID) (*appdto.DeleteUserResult, error) {
	const op = "postgres.(UserRepository).DeleteCascade"

	tx, err := u.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return nil, fmt.Errorf("%s: begin transaction: %w", op, err)
	}

	defer func() { _ = tx.Rollback(ctx) }()

	now := time.Now()

	deleteUserQuery, deleteUserArgs, err := u.db.Builder.
		Update(userTable).
		Set(deletedAtColumn, now).
		Where(sq.And{sq.Eq{idColumn: userID.UUID()}, sq.Expr(deletedAtColumn + " IS NULL")}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build delete user query: %w", op, err)
	}

	tag, err := tx.Exec(ctx, deleteUserQuery, deleteUserArgs...)
	if err != nil {
		return nil, fmt.Errorf("%s: execute delete user query: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return nil, errs.ErrUserNotFound
	}

	deletedBookings, err := u.deleteAccountBookings(ctx, tx, userID, now)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	parkingIDs, err := u.deleteOwnedListings(ctx, tx, userID, now)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%s: commit transaction: %w", op, err)
	}

	return &appdto.DeleteUserResult{ParkingIDs: parkingIDs, DeletedBookings: deletedBookings}, nil
}

func (u *UserRepository) UpdateName(ctx context.Context, userID entity.UserID, firstName, lastName string) error {
	const op = "postgres.(UserRepository).UpdateName"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set(firstNameColumn, firstName).
		Set(lastNameColumn, lastName).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

func (u *UserRepository) UpdateAvatar(ctx context.Context, userID entity.UserID, photo *entity.Photo) error {
	const op = "postgres.(UserRepository).UpdateAvatar"
	tx, err := u.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return fmt.Errorf("%s: begin transaction: %w", op, err)
	}
	defer func() {
		if tx != nil {
			_ = tx.Rollback(ctx)
		}
	}()

	lastAvatarQuery, lastAvatarArgs, err := u.db.Builder.
		Select("p.id").
		From(userTable).
		InnerJoin(photoTable + " p ON users.photo_id = p.id").
		Where(sq.Eq{"users.id": userID.UUID()}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build last avatar query: %w", op, err)
	}

	var lastAvatarID string
	err = tx.QueryRow(ctx, lastAvatarQuery, lastAvatarArgs...).Scan(&lastAvatarID)
	if err == nil && lastAvatarID != "" {
		deleteQuery, deleteArgs, err := u.db.Builder.
			Update(photoTable).
			Set(deletedAtColumn, time.Now()).
			Where(sq.Eq{"id": lastAvatarID}).
			ToSql()
		if err != nil {
			return fmt.Errorf("%s: build delete old avatar query: %w", op, err)
		}

		_, err = tx.Exec(ctx, deleteQuery, deleteArgs...)
		if err != nil {
			return fmt.Errorf("%s: execute delete old avatar query: %w", op, err)
		}
	} else if err != nil && !postgres.NoRowsFound(err) {
		return fmt.Errorf("%s: query last avatar: %w", op, err)
	}

	photoQuery, photoArgs, err := u.db.Builder.
		Insert(photoTable).
		Columns(idColumn, storageKeyColumn, contentTypeColumn, createdAtColumn).
		Values(photo.ID, photo.StorageKey, photo.ContentType, photo.CreatedAt).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	_, err = tx.Exec(ctx, photoQuery, photoArgs...)
	if err != nil {
		return fmt.Errorf("%s: execute photo creation query: %w", op, err)
	}

	userQuery, userArgs, err := u.db.Builder.
		Update(userTable).
		Set(photoIDColumn, photo.ID).
		Set(updatedAtColumn, time.Now().UTC()).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	tag, err := tx.Exec(ctx, userQuery, userArgs...)
	if err != nil {
		return fmt.Errorf("%s: execute user photo update query: %w", op, err)
	}

	if tag.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("%s: commit transaction: %w", op, err)
	}
	tx = nil
	return nil
}

func (u *UserRepository) GetAvatarPhoto(ctx context.Context, userID entity.UserID) (*entity.Photo, error) {
	const op = "postgres.(UserRepository).GetAvatarPhoto"

	query, args, err := u.db.Builder.
		Select("p.id", "p.storage_key", "p.content_type", "p.created_at").
		From("users u").
		InnerJoin("photos p ON u.photo_id = p.id").
		Where(sq.Eq{"u.id": userID.UUID()}).
		Where(sq.Expr("u.deleted_at IS NULL")).
		Where(sq.Expr("p.deleted_at IS NULL")).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: build query: %w", op, err)
	}

	var d dto.Photo
	err = u.db.QueryRow(ctx, query, args...).Scan(&d.ID, &d.StorageKey, &d.ContentType, &d.CreatedAt)
	if err != nil {
		if postgres.NoRowsFound(err) {
			return nil, errs.ErrPhotoNotFound
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return d.ToEntity()
}

func (u *UserRepository) UpdateStripeID(ctx context.Context, userID entity.UserID, stripeCustomerID string) error {
	const op = "postgres.(UserRepository).UpdateStripeID"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set("stripe_customer_id", stripeCustomerID).
		Set(updatedAtColumn, time.Now()).
		Where(sq.And{sq.Eq{idColumn: userID.UUID()}, sq.Eq{deletedAtColumn: nil}}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

func (u *UserRepository) UpdateRole(ctx context.Context, userID entity.UserID, role entity.UserRole) error {
	const op = "postgres.(UserRepository).UpdateRole"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set(roleColumn, string(role)).
		Set(updatedAtColumn, time.Now()).
		Where(sq.And{sq.Eq{idColumn: userID.UUID()}, sq.Eq{deletedAtColumn: nil}}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

func (u *UserRepository) UpdatePassword(ctx context.Context, userID entity.UserID, newPassword string) error {
	const op = "postgres.(UserRepository).UpdatePassword"
	query, args, err := u.db.Builder.
		Update(userTable).
		Set(passwordColumn, newPassword).
		Set(updatedAtColumn, time.Now()).
		Where(sq.Eq{"id": userID.UUID()}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: build query: %w", op, err)
	}

	result, err := u.db.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: execute query: %w", op, err)
	}
	if result.RowsAffected() == 0 {
		return errs.ErrUserNotFound
	}
	return nil
}

// deleteAccountBookings soft-deletes the account's bookings (accountBookingsSQL) inside DeleteCascade's
// transaction, and returns them so their caches can be cleared. It first waits for any confirm running
// on their listings, then fails with ErrOpenBookingsLeft if one of the bookings is still open.
func (u *UserRepository) deleteAccountBookings(
	ctx context.Context, tx pgx.Tx, userID entity.UserID, now time.Time,
) ([]appdto.DeletedBookingRef, error) {
	if _, err := tx.Exec(ctx, deleteCascadeLockQuery, confirmLockClass, userID.UUID()); err != nil {
		return nil, fmt.Errorf("lock the parkings' confirms: %w", err)
	}

	openQuery, openArgs, err := u.db.Builder.
		Select("count(*)").
		From(bookingTable).
		Where(openAccountBookings(userID, now)).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build open bookings query: %w", err)
	}

	var open int64
	if err = tx.QueryRow(ctx, openQuery, openArgs...).Scan(&open); err != nil {
		return nil, fmt.Errorf("count open bookings: %w", err)
	}

	if open > 0 {
		return nil, errs.ErrOpenBookingsLeft
	}

	deleteQuery, deleteArgs, err := u.db.Builder.
		Update(bookingTable).
		Set(deletedAtColumn, now).
		Set(updatedAtColumn, now).
		Where(sq.And{
			sq.Expr(accountBookingsSQL, userID.UUID(), userID.UUID()),
			sq.Expr(deletedAtColumn + " IS NULL"),
		}).
		Suffix("RETURNING id, user_id").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build delete bookings query: %w", err)
	}

	rows, err := tx.Query(ctx, deleteQuery, deleteArgs...)
	if err != nil {
		return nil, fmt.Errorf("delete bookings: %w", err)
	}

	deletedBookings, err := pgx.CollectRows(rows, pgx.RowToStructByPos[appdto.DeletedBookingRef])
	if err != nil {
		return nil, fmt.Errorf("collect deleted bookings: %w", err)
	}

	return deletedBookings, nil
}

// deleteOwnedListings soft-deletes the user's listings inside DeleteCascade's transaction and returns
// their ids.
func (u *UserRepository) deleteOwnedListings(
	ctx context.Context, tx pgx.Tx, userID entity.UserID, now time.Time,
) ([]uuid.UUID, error) {
	query, args, err := u.db.Builder.
		Update(parkingTable).
		Set(deletedAtColumn, now).
		Where(sq.And{sq.Eq{"owner_id": userID.UUID()}, sq.Expr(deletedAtColumn + " IS NULL")}).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("build delete parkings query: %w", err)
	}

	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("delete parkings by owner: %w", err)
	}

	parkingIDs, err := pgx.CollectRows(rows, pgx.RowTo[uuid.UUID])
	if err != nil {
		return nil, fmt.Errorf("collect deleted parkings: %w", err)
	}

	return parkingIDs, nil
}
