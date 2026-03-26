package dto

import "github.com/PureTeamLead/parkly/internal/domain/entities"

type UserFilter struct {
	SearchQuery *string
	Role        *entities.UserRole
}
