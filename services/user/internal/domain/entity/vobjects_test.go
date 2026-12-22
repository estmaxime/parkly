package entity_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	"github.com/estmaxime/parkly/services/user/internal/domain/errs"
)

func TestValueObjectIDs_ParseAndString(t *testing.T) {
	t.Parallel()

	raw := uuid.New()
	rawString := raw.String()
	testCases := []struct {
		name      string
		parse     func(string) (string, uuid.UUID, error)
		generated func() uuid.UUID
	}{
		{
			name: "user",
			parse: func(value string) (string, uuid.UUID, error) {
				id, err := entity.NewUserIDFromString(value)

				return id.String(), id.UUID(), err
			},
			generated: func() uuid.UUID { return entity.NewUserID().UUID() },
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			stringID, parsedUUID, err := testCase.parse(rawString)
			if err != nil {
				t.Fatalf("parse valid id: %v", err)
			}

			if stringID != rawString || parsedUUID != raw {
				t.Fatalf("unexpected parsed id: string=%s uuid=%s", stringID, parsedUUID)
			}

			if generated := testCase.generated(); generated.Version() != 7 {
				t.Fatalf("generated id %s is not a UUIDv7", generated)
			}

			if _, _, err = testCase.parse("bad"); err == nil {
				t.Fatal("expected parse error for invalid uuid")
			}
		})
	}
}

func TestEnums_FromString(t *testing.T) {
	t.Parallel()

	t.Run("user roles", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			value   string
			want    entity.UserRole
			wantErr error
		}{
			{value: "admin", want: entity.AdminRole},
			{value: "normal_user", want: entity.UserRoleRegular},
			{value: "parking_owner", want: entity.OwnerRole},
			{value: "bad", wantErr: errs.ErrInvalidUserRole},
		}

		for _, testCase := range testCases {
			got, err := entity.NewUserRoleFromString(testCase.value)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("value %q: expected (%s, %v), got (%s, %v)", testCase.value, testCase.want, testCase.wantErr, got, err)
			}

			if testCase.wantErr == nil && got.String() != testCase.value {
				t.Fatalf("unexpected String result: %s", got.String())
			}
		}
	})
}
