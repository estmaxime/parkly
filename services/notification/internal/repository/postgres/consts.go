package postgres

// Table and column names of push_tokens.
const (
	pushTokenTable = "push_tokens"

	idColumn            = "id"
	userIDColumn        = "user_id"
	deviceIDColumn      = "device_id"
	tokenColumn         = "token"
	providerColumn      = "provider"
	platformColumn      = "platform"
	appVersionColumn    = "app_version"
	enabledColumn       = "enabled"
	lastSeenAtColumn    = "last_seen_at"
	lastSuccessAtColumn = "last_success_at"
	lastFailureAtColumn = "last_failure_at"
	failureCountColumn  = "failure_count"
	createdAtColumn     = "created_at"
	updatedAtColumn     = "updated_at"
)
