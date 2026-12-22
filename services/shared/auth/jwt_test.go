package auth_test

import (
	"crypto/ed25519"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"github.com/estmaxime/parkly/services/shared/auth"
)

const (
	testIssuer = "parkly-user"
	testKeyID  = "key-1"
)

func newKeyPair(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	return pub, priv
}

func newSigner(t *testing.T, keyID string, priv ed25519.PrivateKey) *auth.Signer {
	t.Helper()

	signer, err := auth.NewSigner(keyID, priv, testIssuer, time.Hour)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}

	return signer
}

func newVerifier(t *testing.T, keys map[string]ed25519.PublicKey) *auth.Verifier {
	t.Helper()

	verifier, err := auth.NewVerifier(testIssuer, keys)
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	return verifier
}

func validClaims(userID string) auth.Claims {
	now := time.Now()

	return auth.Claims{
		Role: auth.RoleOwner,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    testIssuer,
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
}

func signRaw(t *testing.T, method jwt.SigningMethod, key any, keyID string, claims auth.Claims) string {
	t.Helper()

	token := jwt.NewWithClaims(method, claims)
	token.Header["kid"] = keyID

	signed, err := token.SignedString(key)
	if err != nil {
		t.Fatalf("sign raw token: %v", err)
	}

	return signed
}

func TestSignAndVerify_RoundTrip(t *testing.T) {
	t.Parallel()

	pub, priv := newKeyPair(t)
	signer := newSigner(t, testKeyID, priv)
	verifier := newVerifier(t, map[string]ed25519.PublicKey{testKeyID: pub})
	userID := uuid.New()

	token, err := signer.Sign(userID, auth.RoleAdmin)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}

	identity, err := verifier.Verify(token)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}

	if identity.UserID != userID || identity.Role != auth.RoleAdmin {
		t.Fatalf("unexpected identity: %+v", identity)
	}
}

func TestVerify_AcceptsEveryConfiguredKey(t *testing.T) {
	t.Parallel()

	oldPub, oldPriv := newKeyPair(t)
	newPub, newPriv := newKeyPair(t)
	verifier := newVerifier(t, map[string]ed25519.PublicKey{"old": oldPub, "new": newPub})

	for keyID, priv := range map[string]ed25519.PrivateKey{"old": oldPriv, "new": newPriv} {
		token, err := newSigner(t, keyID, priv).Sign(uuid.New(), auth.RoleUser)
		if err != nil {
			t.Fatalf("Sign with %s: %v", keyID, err)
		}

		if _, err = verifier.Verify(token); err != nil {
			t.Fatalf("Verify token signed with %s: %v", keyID, err)
		}
	}
}

func TestVerify_Rejects(t *testing.T) {
	t.Parallel()

	pub, priv := newKeyPair(t)
	_, otherPriv := newKeyPair(t)
	verifier := newVerifier(t, map[string]ed25519.PublicKey{testKeyID: pub})
	userID := uuid.NewString()

	expired := validClaims(userID)
	expired.IssuedAt = jwt.NewNumericDate(time.Now().Add(-2 * time.Hour))
	expired.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Hour))

	noExpiry := validClaims(userID)
	noExpiry.ExpiresAt = nil

	wrongIssuer := validClaims(userID)
	wrongIssuer.Issuer = "someone-else"

	noRole := validClaims(userID)
	noRole.Role = ""

	testCases := []struct {
		name  string
		token string
	}{
		{name: "garbage", token: "not.a.jwt"},
		{name: "expired", token: signRaw(t, jwt.SigningMethodEdDSA, priv, testKeyID, expired)},
		{name: "no expiry", token: signRaw(t, jwt.SigningMethodEdDSA, priv, testKeyID, noExpiry)},
		{name: "wrong issuer", token: signRaw(t, jwt.SigningMethodEdDSA, priv, testKeyID, wrongIssuer)},
		{name: "subject is not a uuid", token: signRaw(t, jwt.SigningMethodEdDSA, priv, testKeyID, validClaims("bob"))},
		{name: "no role", token: signRaw(t, jwt.SigningMethodEdDSA, priv, testKeyID, noRole)},
		{name: "signed by another key", token: signRaw(t, jwt.SigningMethodEdDSA, otherPriv, testKeyID, validClaims(userID))},
		{name: "unknown key id", token: signRaw(t, jwt.SigningMethodEdDSA, priv, "key-2", validClaims(userID))},
		{
			name:  "hs256 signed with the public key",
			token: signRaw(t, jwt.SigningMethodHS256, []byte(pub), testKeyID, validClaims(userID)),
		},
		{
			name:  "signature with non-zero padding bits",
			token: flipPaddingBit(t, signRaw(t, jwt.SigningMethodEdDSA, priv, testKeyID, validClaims(userID))),
		},
		{
			name:  "alg none",
			token: signRaw(t, jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType, testKeyID, validClaims(userID)),
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if _, err := verifier.Verify(testCase.token); !errors.Is(err, auth.ErrInvalidToken) {
				t.Fatalf("expected ErrInvalidToken, got %v", err)
			}
		})
	}
}

func TestNewSignerAndVerifier_RejectBadConfig(t *testing.T) {
	t.Parallel()

	pub, priv := newKeyPair(t)

	signerCases := []struct {
		name   string
		keyID  string
		key    ed25519.PrivateKey
		issuer string
		ttl    time.Duration
	}{
		{name: "empty key id", key: priv, issuer: testIssuer, ttl: time.Hour},
		{name: "short key", keyID: testKeyID, key: priv[:10], issuer: testIssuer, ttl: time.Hour},
		{name: "empty issuer", keyID: testKeyID, key: priv, ttl: time.Hour},
		{name: "zero ttl", keyID: testKeyID, key: priv, issuer: testIssuer},
	}
	for _, testCase := range signerCases {
		_, err := auth.NewSigner(testCase.keyID, testCase.key, testCase.issuer, testCase.ttl)
		if !errors.Is(err, auth.ErrInvalidConfig) {
			t.Fatalf("signer %s: expected ErrInvalidConfig, got %v", testCase.name, err)
		}
	}

	verifierCases := []struct {
		name   string
		issuer string
		keys   map[string]ed25519.PublicKey
	}{
		{name: "empty issuer", keys: map[string]ed25519.PublicKey{testKeyID: pub}},
		{name: "no keys", issuer: testIssuer},
		{name: "empty key id", issuer: testIssuer, keys: map[string]ed25519.PublicKey{"": pub}},
		{name: "short key", issuer: testIssuer, keys: map[string]ed25519.PublicKey{testKeyID: pub[:10]}},
	}
	for _, testCase := range verifierCases {
		if _, err := auth.NewVerifier(testCase.issuer, testCase.keys); !errors.Is(err, auth.ErrInvalidConfig) {
			t.Fatalf("verifier %s: expected ErrInvalidConfig, got %v", testCase.name, err)
		}
	}
}

func TestParseKeyPEM(t *testing.T) {
	t.Parallel()

	pub, priv := newKeyPair(t)

	privDER, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		t.Fatalf("marshal private key: %v", err)
	}

	pubDER, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		t.Fatalf("marshal public key: %v", err)
	}

	parsedPriv, err := auth.ParsePrivateKeyPEM(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: privDER}))
	if err != nil || !parsedPriv.Equal(priv) {
		t.Fatalf("ParsePrivateKeyPEM: equal=%v err=%v", parsedPriv.Equal(priv), err)
	}

	parsedPub, err := auth.ParsePublicKeyPEM(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: pubDER}))
	if err != nil || !parsedPub.Equal(pub) {
		t.Fatalf("ParsePublicKeyPEM: equal=%v err=%v", parsedPub.Equal(pub), err)
	}

	if _, err = auth.ParsePublicKeyPEM([]byte("not pem")); !errors.Is(err, auth.ErrInvalidConfig) {
		t.Fatalf("expected ErrInvalidConfig for bad PEM, got %v", err)
	}
}

// flipPaddingBit re-encodes token's signature with its last character's unused
// low bit set: lenient base64 decodes it to the same signature bytes.
func flipPaddingBit(t *testing.T, token string) string {
	t.Helper()

	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"

	last := strings.IndexByte(alphabet, token[len(token)-1])
	if last < 0 || last&1 == 1 {
		t.Fatalf("unexpected last signature character in %q", token)
	}

	return token[:len(token)-1] + string(alphabet[last|1])
}
