package application

import (
	"context"
	"github.com/PureTeamLead/parkly/internal/application/errs"
	"github.com/PureTeamLead/parkly/internal/domain/entities"
	"github.com/google/uuid"
)

// TODO: add validation for services
// TODO: record already exists pg code add for error handling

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

func (s *userService) Register(ctx context.Context, user *entities.User) (uuid.UUID, error) {
	if err := user.Validate(); err != nil {
		return uuid.Nil, err
	}
	return s.repo.Create(ctx, user)
}

func (s *userService) Login(ctx context.Context, email, password string) (*entities.User, error) {
	user, err := s.repo.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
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
	return s.repo.GetByID(ctx, id)
}

func (s *userService) GetAllUsers(ctx context.Context) ([]entities.User, error) {
	return s.repo.GetAll(ctx)
}

func (s *userService) GetUserByEmail(ctx context.Context, email string) (*entities.User, error) {
	return s.repo.GetByEmail(ctx, email)
}

func (s *userService) UpdateName(ctx context.Context, id uuid.UUID, firstname string, lastname string) error {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return errs.MapRepoError(err)
	}
	user.UpdateFirstname(firstname)
	user.UpdateLastname(lastname)
	return s.repo.Update(ctx, user)
}
