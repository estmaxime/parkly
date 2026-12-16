package utils_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/PureTeamLead/parkly/internal/utils"
	"github.com/google/uuid"
)

func TestUserContextValues(t *testing.T) {
	t.Parallel()
	userID := uuid.New()

	testCases := []struct {
		name         string
		ctx          context.Context
		wantUserID   uuid.UUID
		wantUserIDOK bool
		wantRole     string
		wantRoleOK   bool
	}{
		{
			name:         "values present",
			ctx:          utils.WithUserRole(utils.WithUserID(context.Background(), userID), "admin"),
			wantUserID:   userID,
			wantUserIDOK: true,
			wantRole:     "admin",
			wantRoleOK:   true,
		},
		{
			name: "values missing",
			ctx:  context.Background(),
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gotUserID, gotUserIDOK := utils.GetUserID(testCase.ctx)
			if gotUserIDOK != testCase.wantUserIDOK || gotUserID != testCase.wantUserID {
				t.Fatalf("expected user id %s ok=%v, got %s ok=%v", testCase.wantUserID, testCase.wantUserIDOK, gotUserID, gotUserIDOK)
			}

			gotRole, gotRoleOK := utils.GetUserRole(testCase.ctx)
			if gotRoleOK != testCase.wantRoleOK || gotRole != testCase.wantRole {
				t.Fatalf("expected role %q ok=%v, got %q ok=%v", testCase.wantRole, testCase.wantRoleOK, gotRole, gotRoleOK)
			}
		})
	}
}

func TestStopWithContext(t *testing.T) {
	t.Parallel()
	stopErr := errors.New("stop failed")
	testCases := []struct {
		name        string
		stopFunc    func() error
		wantErrText string
	}{
		{
			name: "success",
			stopFunc: func() error {
				return nil
			},
		},
		{
			name: "stop error",
			stopFunc: func() error {
				return stopErr
			},
			wantErrText: "failed to shutdown service",
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			err := utils.StopWithContext(ctx, testCase.stopFunc)
			if testCase.wantErrText == "" {
				if err != nil {
					t.Fatalf("expected nil error, got %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.wantErrText) {
				t.Fatalf("expected error containing %q, got %v", testCase.wantErrText, err)
			}
		})
	}

	t.Run("context canceled", func(t *testing.T) {
		t.Parallel()
		ctx, cancel := context.WithCancel(context.Background())
		unblock := make(chan struct{})
		cancel()
		err := utils.StopWithContext(ctx, func() error {
			<-unblock
			return nil
		})
		close(unblock)
		if err == nil || !strings.Contains(err.Error(), "shutdown of service timed out") {
			t.Fatalf("expected timeout error, got %v", err)
		}
	})
}
