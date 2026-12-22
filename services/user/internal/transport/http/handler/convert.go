package handler

import (
	openapi_types "github.com/oapi-codegen/runtime/types"

	"github.com/estmaxime/parkly/services/user/internal/service/dto"
	"github.com/estmaxime/parkly/services/user/internal/transport/http/oapi"
)

func toAuthTokens(result *dto.AuthResult) oapi.AuthTokens {
	return oapi.AuthTokens{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		Role:         oapi.UserRole(result.Role),
		UserId:       result.UserID,
	}
}

func toUser(user *dto.User) oapi.User {
	return oapi.User{
		Id:        user.ID,
		Email:     openapi_types.Email(user.Email),
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Role:      oapi.UserRole(user.Role),
		HasAvatar: user.HasAvatar,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func toUserProfile(user *dto.User) oapi.UserProfile {
	return oapi.UserProfile{
		Id:        user.ID,
		Firstname: user.Firstname,
		Lastname:  user.Lastname,
		Role:      oapi.UserRole(user.Role),
		HasAvatar: user.HasAvatar,
	}
}
