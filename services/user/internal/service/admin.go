package service

import (
	"context"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
)

// ListUsers returns one page of users, newest first.
func (s *UserService) ListUsers(ctx context.Context, filter dto.UserFilter, limit, offset uint64) ([]*dto.User, error) {
	users, err := s.lister.List(ctx, filter, limit, offset)
	if err != nil {
		return nil, errs.MapRepoError(err)
	}

	result := make([]*dto.User, 0, len(users))
	for _, user := range users {
		result = append(result, dto.UserFromEntity(user))
	}

	return result, nil
}

// CountUsers returns the number of users.
func (s *UserService) CountUsers(ctx context.Context) (int64, error) {
	count, err := s.lister.Count(ctx)
	if err != nil {
		return 0, errs.MapRepoError(err)
	}

	return count, nil
}
