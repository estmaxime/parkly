package utils_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/utils"
)

func TestToStringPtr(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		value    string
		wantNil  bool
		wantText string
	}{
		{name: "empty string", value: "", wantNil: true},
		{name: "value", value: "value", wantText: "value"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := utils.ToStringPtr(testCase.value)
			if testCase.wantNil {
				if got != nil {
					t.Fatalf("expected nil, got %q", *got)
				}
				return
			}
			if got == nil || *got != testCase.wantText {
				t.Fatalf("expected pointer to %q, got %v", testCase.wantText, got)
			}
		})
	}
}

func TestFloat64Ptr(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		value float64
	}{
		{name: "positive decimal", value: 12.5},
		{name: "zero", value: 0},
		{name: "negative decimal", value: -3.25},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := utils.Float64Ptr(testCase.value)
			if got == nil || *got != testCase.value {
				t.Fatalf("expected pointer to %v, got %v", testCase.value, got)
			}
		})
	}
}
