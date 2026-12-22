package postgres

import "strings"

// users.
const (
	userTable               = "users"
	idColumn                = "id"
	emailColumn             = "email"
	passwordColumn          = "password"
	firstNameColumn         = "first_name"
	lastNameColumn          = "last_name"
	avatarStorageKeyColumn  = "avatar_storage_key"
	avatarContentTypeColumn = "avatar_content_type"
	roleColumn              = "role"
	createdAtColumn         = "created_at"
	updatedAtColumn         = "updated_at"
	deletedAtColumn         = "deleted_at"

	notDeleted = deletedAtColumn + " IS NULL"
)

// sessions.
const (
	sessionTable    = "sessions"
	userIDColumn    = "user_id"
	tokenHashColumn = "token_hash"
	deviceIDColumn  = "device_id"
	expiresAtColumn = "expires_at"
	revokedColumn   = "revoked"

	notExpired = expiresAtColumn + " > now()"
)

// oauth_providers.
const (
	oauthTable           = "oauth_providers"
	providerColumn       = "provider"
	providerUserIDColumn = "provider_user_id"
)

// userColumns are the users columns read into a dto.User, in its ScanDest order.
func userColumns() []string {
	return []string{
		idColumn, emailColumn, passwordColumn, firstNameColumn, lastNameColumn,
		avatarStorageKeyColumn, avatarContentTypeColumn, roleColumn, createdAtColumn, updatedAtColumn,
	}
}

// sessionColumns are the sessions columns read into an entity.Session, in scanSession's order.
func sessionColumns() []string {
	return []string{idColumn, userIDColumn, deviceIDColumn, tokenHashColumn, expiresAtColumn}
}

// returning is a RETURNING clause for columns.
func returning(columns []string) string {
	return "RETURNING " + strings.Join(columns, ", ")
}
