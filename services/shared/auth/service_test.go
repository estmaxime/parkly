package auth_test

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"github.com/estmaxime/parkly/services/shared/auth"
)

func serviceKey(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}

	return pub, priv
}

// signServiceToken signs claims under keyID without ServiceSigner's checks.
func signServiceToken(t *testing.T, keyID string, key ed25519.PrivateKey, claims jwt.RegisteredClaims) string {
	t.Helper()

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims)
	token.Header["kid"] = keyID

	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}

	return signed
}

// chattingClaims returns the claims chatting calls the user service with.
func chattingClaims(expiresIn time.Duration) jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Issuer: "chatting", Subject: "chatting", Audience: jwt.ClaimStrings{"user"},
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(expiresIn)), NotBefore: nil, IssuedAt: nil, ID: "",
	}
}

func TestServiceToken(t *testing.T) {
	t.Parallel()

	chattingPub, chattingKey := serviceKey(t)
	userPub, userKey := serviceKey(t)

	verifier, err := auth.NewServiceVerifier(auth.ServiceUser, map[string]ed25519.PublicKey{
		"chatting/1": chattingPub, "user/1": userPub,
	})
	if err != nil {
		t.Fatalf("NewServiceVerifier: %v", err)
	}

	signer, err := auth.NewServiceSigner("chatting/1", chattingKey)
	if err != nil {
		t.Fatalf("NewServiceSigner: %v", err)
	}

	valid, err := signer.Sign(auth.ServiceUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	forOther, err := signer.Sign(auth.ServiceParkingOperation)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	noExpiry := chattingClaims(time.Minute)
	noExpiry.ExpiresAt = nil

	hmac := jwt.NewWithClaims(jwt.SigningMethodHS256, chattingClaims(time.Minute))
	hmac.Header["kid"] = "chatting/1"

	hmacSigned, err := hmac.SignedString([]byte(chattingPub))
	if err != nil {
		t.Fatalf("SignedString: %v", err)
	}

	tests := []struct {
		name  string
		token string
		want  auth.Service
	}{
		{name: "valid", token: valid, want: auth.ServiceChatting},
		{name: "meant for another service", token: forOther, want: ""},
		{name: "a service signing as another", token: signServiceToken(t, "user/1", userKey, chattingClaims(time.Minute)), want: ""},
		{name: "another service's key id", token: signServiceToken(t, "chatting/1", userKey, chattingClaims(time.Minute)), want: ""},
		{name: "unknown key id", token: signServiceToken(t, "chatting/2", chattingKey, chattingClaims(time.Minute)), want: ""},
		{name: "expired", token: signServiceToken(t, "chatting/1", chattingKey, chattingClaims(-time.Hour)), want: ""},
		{name: "never expires", token: signServiceToken(t, "chatting/1", chattingKey, noExpiry), want: ""},
		{name: "public key used as an HMAC secret", token: hmacSigned, want: ""},
		{name: "not a token", token: "nonsense", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := verifier.Verify(tt.token)
			if got != tt.want {
				t.Errorf("Verify = %q, want %q", got, tt.want)
			}

			if (tt.want == "") != errors.Is(err, auth.ErrInvalidServiceToken) {
				t.Errorf("unexpected error %v", err)
			}
		})
	}
}

// A user's access token and a service token must never pass for each other, even
// if both were signed with the same key.
func TestServiceToken_NotAnAccessToken(t *testing.T) {
	t.Parallel()

	pub, priv := serviceKey(t)

	const keyID = "user/1"

	serviceSigner, err := auth.NewServiceSigner(keyID, priv)
	if err != nil {
		t.Fatalf("NewServiceSigner: %v", err)
	}

	serviceToken, err := serviceSigner.Sign(auth.ServiceParkingOperation)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	verifier, err := auth.NewVerifier("user", map[string]ed25519.PublicKey{keyID: pub})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	if _, err := verifier.Verify(serviceToken); err == nil {
		t.Error("a service token was accepted as an access token")
	}
}

func TestNewServiceSigner_KeyID(t *testing.T) {
	t.Parallel()

	_, key := serviceKey(t)

	for _, keyID := range []string{"", "chatting", "chatting/", "billing/1", "/1"} {
		if _, err := auth.NewServiceSigner(keyID, key); !errors.Is(err, auth.ErrInvalidConfig) {
			t.Errorf("key id %q: got %v, want ErrInvalidConfig", keyID, err)
		}
	}
}

func TestServiceKeysFromConfig(t *testing.T) {
	t.Parallel()

	pub, priv := serviceKey(t)
	dir := t.TempDir()

	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey: %v", err)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatalf("MarshalPKIXPublicKey: %v", err)
	}

	write := func(name, kind string, der []byte) string {
		path := filepath.Join(dir, name)
		block := &pem.Block{Type: kind, Headers: nil, Bytes: der}

		if writeErr := os.WriteFile(path, pem.EncodeToMemory(block), 0o600); writeErr != nil {
			t.Fatalf("WriteFile: %v", writeErr)
		}

		return path
	}

	keyCfg := auth.ServiceKeyConfig{ID: "chatting/1", PrivateKeyFile: write("key.pem", "PRIVATE KEY", privDER)}
	callersCfg := auth.ServiceCallersConfig{PublicKeyFiles: map[string]string{"chatting/1": write("key.pub.pem", "PUBLIC KEY", pubDER)}}

	signer, err := auth.NewServiceSignerFromConfig(auth.ServiceChatting, keyCfg)
	if err != nil {
		t.Fatalf("NewServiceSignerFromConfig: %v", err)
	}

	verifier, err := auth.NewServiceVerifierFromConfig(auth.ServiceUser, callersCfg)
	if err != nil {
		t.Fatalf("NewServiceVerifierFromConfig: %v", err)
	}

	token, err := signer.Sign(auth.ServiceUser)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	if caller, err := verifier.Verify(token); err != nil || caller != auth.ServiceChatting {
		t.Errorf("Verify = %q, %v", caller, err)
	}

	if _, err := auth.NewServiceSignerFromConfig(auth.ServiceUser, keyCfg); !errors.Is(err, auth.ErrInvalidConfig) {
		t.Errorf("another service's key: got %v, want ErrInvalidConfig", err)
	}
}
