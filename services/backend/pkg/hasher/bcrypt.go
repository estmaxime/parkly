package hasher

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func HashStr(str string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(str), bcrypt.DefaultCost)
	if err != nil {
		return "", fmt.Errorf("hasher.HashPassword: %w", err)
	}
	return string(hash), nil
}

func CheckStr(str, hashStr string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hashStr), []byte(str)) == nil
}
