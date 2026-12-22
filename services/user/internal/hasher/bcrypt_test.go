package hasher_test

import (
	"strings"
	"testing"

	"github.com/estmaxime/parkly/services/user/internal/hasher"
)

func TestHashAndCheck(t *testing.T) {
	t.Parallel()

	hash, err := hasher.HashStr("Str0ng-Parkly-Password")
	if err != nil {
		t.Fatalf("HashStr: %v", err)
	}

	if hash == "Str0ng-Parkly-Password" {
		t.Fatal("HashStr returned the input")
	}

	if !hasher.CheckStr("Str0ng-Parkly-Password", hash) {
		t.Fatal("CheckStr rejected the right password")
	}

	if hasher.CheckStr("wrong-password", hash) {
		t.Fatal("CheckStr accepted a wrong password")
	}

	if _, err := hasher.HashStr(strings.Repeat("a", 73)); err == nil {
		t.Fatal("HashStr accepted more than 72 bytes")
	}
}
