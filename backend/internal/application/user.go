package application

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/application/cqrs"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	mailValidator "github.com/badoux/checkmail"
	pswdValidator "github.com/go-passwd/validator"
	"github.com/google/uuid"
)

// TODO: add validation for services
// TODO: implement other pgerrorcodes

type UserRepository interface {
	Create(ctx context.Context, user *entities.User) (uuid.UUID, error)
	GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error)
	GetAll(ctx context.Context) ([]entities.User, error)
	Update(ctx context.Context, user *entities.User) error
	Delete(ctx context.Context, id uuid.UUID) error
	GetByEmail(ctx context.Context, email string) (*entities.User, error)
}

type userService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *userService {
	return &userService{repo: repo}
}

func (s *userService) Register(ctx context.Context, cmd *cqrs.CreateUserCommand) (uuid.UUID, error) {
	// TODO: hash password
	userRole, err := entities.NewUserRoleFromString(cmd.Role)
	if err != nil {
		return uuid.Nil, errs.NewAppError("invalid user role", errs.ErrorValidationFailed, err)
	}

	user, err := entities.NewUser(cmd.FirstName, cmd.LastName, cmd.Password, cmd.Email, userRole)
	if err != nil {
		return uuid.Nil, errs.NewAppError("failed to validate user", errs.ErrorValidationFailed, err)
	}

	var id uuid.UUID
	id, err = s.repo.Create(ctx, user)
	if err != nil {
		return uuid.Nil, errs.MapRepoError(err)
	}
	return id, nil
}

func (s *userService) Login(ctx context.Context, email, password string) (*entities.User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	// Validate here hash password
	if user.Password != password {
		return nil, errs.ErrWrongPassword("provided password does not match the stored password")
	}
	return user, nil
}

func (s *userService) DeleteUser(ctx context.Context, id uuid.UUID) error {
	err := s.repo.Delete(ctx, id)
	return errs.MapRepoError(err)
}

func (s *userService) GetUserByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return user, nil
}

func (s *userService) GetAllUsers(ctx context.Context) ([]entities.User, error) {
	users, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return users, nil
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*entities.User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}
	return user, nil
}

func (s *userService) UpdateName(ctx context.Context, id uuid.UUID, firstname string, lastname string) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return errs.MapRepoError(err)
	}
	user.UpdateFirstname(firstname)
	user.UpdateLastname(lastname)
	return errs.MapRepoError(s.repo.Update(ctx, user))
}

func validateEmail(email string) error {
	if err := mailValidator.ValidateFormat(email); err != nil {
		return errs.ErrInvalidEmail()
	}
	return nil
}

func validatePassword(password string) error {
	passwordValidator := pswdValidator.New(
		pswdValidator.MinLength(8, errs.ErrorLowPasswordLength),
		pswdValidator.CommonPassword(errs.ErrorCommonPassword),
	)
	return passwordValidator.Validate(password)
}
