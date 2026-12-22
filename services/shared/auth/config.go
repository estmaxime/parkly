package auth

import (
	"crypto/ed25519"
	"fmt"
	"os"
)

// VerifierConfig tells a service which keys sign access tokens.
type VerifierConfig struct {
	// Issuer is the "iss" every token must carry.
	Issuer string `yaml:"issuer" validate:"required" env:"AUTH_ISSUER" env-default:"parkly"`
	// PublicKeyFiles maps each key ID ("kid") to the path of its Ed25519 public
	// key in PEM form. In the environment: AUTH_PUBLIC_KEY_FILES=kid1:/path1,kid2:/path2.
	PublicKeyFiles map[string]string `yaml:"public_key_files" validate:"required,min=1" env:"AUTH_PUBLIC_KEY_FILES"`
}

// NewVerifierFromConfig reads the public keys cfg names and returns a Verifier.
func NewVerifierFromConfig(cfg VerifierConfig) (*Verifier, error) {
	keys := make(map[string]ed25519.PublicKey, len(cfg.PublicKeyFiles))

	for keyID, path := range cfg.PublicKeyFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read public key %q: %w", keyID, err)
		}

		key, err := ParsePublicKeyPEM(data)
		if err != nil {
			return nil, fmt.Errorf("parse public key %q: %w", keyID, err)
		}

		keys[keyID] = key
	}

	return NewVerifier(cfg.Issuer, keys)
}
