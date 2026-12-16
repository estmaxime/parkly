package utils_test

import (
	"testing"

	"github.com/PureTeamLead/parkly/internal/utils"
)

func TestAvatarMIMEToExt(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		mimeType string
		wantExt  string
		wantOK   bool
	}{
		{name: "jpeg", mimeType: "image/jpeg", wantExt: "jpg", wantOK: true},
		{name: "jpg", mimeType: "image/jpg", wantExt: "jpg", wantOK: true},
		{name: "png", mimeType: "image/png", wantExt: "png", wantOK: true},
		{name: "gif", mimeType: "image/gif", wantExt: "gif", wantOK: true},
		{name: "webp", mimeType: "image/webp", wantExt: "webp", wantOK: true},
		{name: "unsupported", mimeType: "image/tiff"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			gotExt, gotOK := utils.AvatarMIMEToExt(testCase.mimeType)
			if gotExt != testCase.wantExt || gotOK != testCase.wantOK {
				t.Fatalf("expected (%q, %v), got (%q, %v)", testCase.wantExt, testCase.wantOK, gotExt, gotOK)
			}
		})
	}
}
