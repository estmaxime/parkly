package auth_test

import (
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/auth"
)

func TestNewVerifierFromConfig(t *testing.T) {
	t.Parallel()

	pub, priv := newKeyPair(t)

	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatalf("marshal public key: %v", err)
	}

	path := filepath.Join(t.TempDir(), "k1.pem")

	err = os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), 0o600)
	if err != nil {
		t.Fatalf("write key: %v", err)
	}

	verifier, err := auth.NewVerifierFromConfig(auth.VerifierConfig{
		Issuer:         testIssuer,
		PublicKeyFiles: map[string]string{testKeyID: path},
	})
	if err != nil {
		t.Fatalf("NewVerifierFromConfig: %v", err)
	}

	userID := uuid.New()

	token, err := newSigner(t, testKeyID, priv).Sign(userID, auth.RoleUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	identity, err := verifier.Verify(token)
	if err != nil || identity.UserID != userID {
		t.Fatalf("Verify: identity=%+v err=%v", identity, err)
	}

	_, err = auth.NewVerifierFromConfig(auth.VerifierConfig{
		Issuer:         testIssuer,
		PublicKeyFiles: map[string]string{testKeyID: filepath.Join(t.TempDir(), "missing.pem")},
	})
	if err == nil {
		t.Fatal("expected an error for a missing key file")
	}
}
