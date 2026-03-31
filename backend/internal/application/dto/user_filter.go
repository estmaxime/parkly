package dto

import "github.com/PureTeamLead/parkly/internal/domain/entity"

type UserFilter struct {
	SearchQuery *string
	Role        *entity.UserRole
}
