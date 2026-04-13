package entity_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/domain/entity"
	"github.com/PureTeamLead/parkly/internal/domain/errs"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		firstname string
		lastname  string
		password  string
		email     string
		role      entity.UserRole
		wantErr   error
	}{
		{
			name:      "success",
			firstname: "John",
			lastname:  "Doe",
			password:  "hashed_pw",
			email:     "john@example.com",
			role:      entity.UserRoleRegular,
		},
		{
			name:      "empty firstname",
			firstname: "",
			lastname:  "Doe",
			password:  "hashed_pw",
			email:     "john@example.com",
			role:      entity.UserRoleRegular,
			wantErr:   errs.ErrEmptyFirstName,
		},
		{
			name:      "empty lastname",
			firstname: "John",
			lastname:  "",
			password:  "hashed_pw",
			email:     "john@example.com",
			role:      entity.UserRoleRegular,
			wantErr:   errs.ErrEmptyLastName,
		},
		{
			name:      "empty email",
			firstname: "John",
			lastname:  "Doe",
			password:  "hashed_pw",
			email:     "",
			role:      entity.UserRoleRegular,
			wantErr:   errs.ErrEmptyEmail,
		},
		{
			name:      "empty password",
			firstname: "John",
			lastname:  "Doe",
			password:  "",
			email:     "john@example.com",
			role:      entity.UserRoleRegular,
			wantErr:   errs.ErrEmptyPasswordHash,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, err := entity.NewUser(tt.firstname, tt.lastname, tt.password, tt.email, tt.role)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, u)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, u)
			assert.Equal(t, tt.firstname, u.Firstname)
			assert.Equal(t, tt.lastname, u.Lastname)
			assert.Equal(t, tt.email, u.Email)
			assert.Equal(t, tt.password, u.Password)
			assert.Equal(t, tt.role, u.Role)
			assert.NotEmpty(t, u.ID)
		})
	}
}

func TestNewOAuthUser(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		firstname string
		lastname  string
		email     string
		role      entity.UserRole
		wantErr   error
	}{
		{
			name:      "success",
			firstname: "Jane",
			lastname:  "Doe",
			email:     "jane@example.com",
			role:      entity.UserRoleRegular,
		},
		{
			name:      "empty firstname",
			firstname: "",
			lastname:  "Doe",
			email:     "jane@example.com",
			role:      entity.UserRoleRegular,
			wantErr:   errs.ErrEmptyFirstName,
		},
		{
			name:      "empty lastname",
			firstname: "Jane",
			lastname:  "",
			email:     "jane@example.com",
			role:      entity.UserRoleRegular,
			wantErr:   errs.ErrEmptyLastName,
		},
		{
			name:      "empty email",
			firstname: "Jane",
			lastname:  "Doe",
			email:     "",
			role:      entity.UserRoleRegular,
			wantErr:   errs.ErrEmptyEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			u, err := entity.NewOAuthUser(tt.firstname, tt.lastname, tt.email, tt.role)
			if tt.wantErr != nil {
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr)
				assert.Nil(t, u)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, u)
			assert.Equal(t, tt.firstname, u.Firstname)
			assert.Equal(t, tt.email, u.Email)
			assert.Empty(t, u.Password)
		})
	}
}

func TestUser_UpdateFirstname(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		u, _ := entity.NewUser("John", "Doe", "pw", "john@example.com", entity.UserRoleRegular)
		require.NoError(t, u.UpdateFirstname("Jane"))
		assert.Equal(t, "Jane", u.Firstname)
	})

	t.Run("empty name returns error", func(t *testing.T) {
		t.Parallel()
		u, _ := entity.NewUser("John", "Doe", "pw", "john@example.com", entity.UserRoleRegular)
		err := u.UpdateFirstname("")
		assert.ErrorIs(t, err, errs.ErrEmptyFirstName)
	})
}

func TestUser_UpdateLastname(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		u, _ := entity.NewUser("John", "Doe", "pw", "john@example.com", entity.UserRoleRegular)
		require.NoError(t, u.UpdateLastname("Smith"))
		assert.Equal(t, "Smith", u.Lastname)
	})

	t.Run("empty name returns error", func(t *testing.T) {
		t.Parallel()
		u, _ := entity.NewUser("John", "Doe", "pw", "john@example.com", entity.UserRoleRegular)
		err := u.UpdateLastname("")
		assert.ErrorIs(t, err, errs.ErrEmptyLastName)
	})
}

func TestUser_UpdateEmail(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		u, _ := entity.NewUser("John", "Doe", "pw", "john@example.com", entity.UserRoleRegular)
		require.NoError(t, u.UpdateEmail("new@example.com"))
		assert.Equal(t, "new@example.com", u.Email)
	})

	t.Run("empty email returns error", func(t *testing.T) {
		t.Parallel()
		u, _ := entity.NewUser("John", "Doe", "pw", "john@example.com", entity.UserRoleRegular)
		err := u.UpdateEmail("")
		assert.ErrorIs(t, err, errs.ErrEmptyEmail)
	})
}

func TestUser_UpdatePassword(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()
		u, _ := entity.NewUser("John", "Doe", "pw", "john@example.com", entity.UserRoleRegular)
		require.NoError(t, u.UpdatePassword("new_hashed"))
		assert.Equal(t, "new_hashed", u.Password)
	})

	t.Run("empty password returns error", func(t *testing.T) {
		t.Parallel()
		u, _ := entity.NewUser("John", "Doe", "pw", "john@example.com", entity.UserRoleRegular)
		err := u.UpdatePassword("")
		assert.ErrorIs(t, err, errs.ErrEmptyPasswordHash)
	})
}
