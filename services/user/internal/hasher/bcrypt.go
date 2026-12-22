// Package hasher hashes passwords with bcrypt.
package hasher

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// HashStr returns the bcrypt hash of str. bcrypt rejects inputs longer than 72 bytes.
func HashStr(str string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(str), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hasher.HashStr: %w", err)
	}

	return string(hash), nil
}

// CheckStr reports whether str matches the bcrypt hash hashStr.
func CheckStr(str, hashStr string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashStr), []byte(str)) == nil
}
