package auth

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// serviceTokenTTL is how long a service token can be used. Clients sign a new
// one for every call, so it only has to outlive the call itself.
const serviceTokenTTL = time.Minute

var (
	// ErrInvalidServiceToken wraps every reason ServiceVerifier rejects a token.
	ErrInvalidServiceToken = errors.New("invalid service token")

	errKeyOfOtherService = errors.New("the token's issuer is not the service its key belongs to")
)

// Service is the name of a Parkly service that calls or serves gRPC.
type Service string

const (
	// ServiceUser is the user service.
	ServiceUser Service = "user"
	// ServiceParkingOperation is parking-operation.
	ServiceParkingOperation Service = "parking-operation"
	// ServiceBookingPayment is booking-payment.
	ServiceBookingPayment Service = "booking-payment"
	// ServiceFindParking is find-parking.
	ServiceFindParking Service = "find-parking"
	// ServiceChatting is chatting.
	ServiceChatting Service = "chatting"
)

// Services returns every service that calls or serves gRPC.
func Services() []Service {
	return []Service{ServiceUser, ServiceParkingOperation, ServiceBookingPayment, ServiceFindParking, ServiceChatting}
}

// ServiceKeyConfig is the key a service proves itself with to the services it
// calls. Every service has its own, and none of them is the key access tokens
// are signed with.
type ServiceKeyConfig struct {
	// ID is "<service>/<n>", for example "chatting/1". The service part ties the
	// key to one service; n tells its keys apart while they are rotated.
	ID string `yaml:"id" validate:"required" env:"SERVICE_KEY_ID"`
	// PrivateKeyFile is the path of the Ed25519 private key (PEM).
	PrivateKeyFile string `yaml:"private_key_file" validate:"required" env:"SERVICE_KEY_PRIVATE_KEY_FILE"`
}

// ServiceCallersConfig names the keys of the services that call this one.
type ServiceCallersConfig struct {
	// PublicKeyFiles maps each caller's key ID ("<service>/<n>") to the path of its
	// Ed25519 public key (PEM). In the environment:
	// SERVICE_CALLERS_PUBLIC_KEY_FILES=chatting/1:/path1,user/1:/path2.
	PublicKeyFiles map[string]string `yaml:"public_key_files" validate:"required,min=1" env:"SERVICE_CALLERS_PUBLIC_KEY_FILES"`
}

// ServiceSigner signs the short-lived tokens a service calls others with: JWTs
// signed with Ed25519 whose issuer is the caller and whose audience is the
// service being called.
type ServiceSigner struct {
	service Service
	keyID   string
	key     ed25519.PrivateKey
}

// NewServiceSigner returns a ServiceSigner for the service keyID names.
func NewServiceSigner(keyID string, key ed25519.PrivateKey) (*ServiceSigner, error) {
	service, err := serviceOfKeyID(keyID)
	if err != nil {
		return nil, err
	}

	if len(key) != ed25519.PrivateKeySize {
		return nil, fmt.Errorf("%w: ed25519 private key must be %d bytes", ErrInvalidConfig, ed25519.PrivateKeySize)
	}

	return &ServiceSigner{service: service, keyID: keyID, key: key}, nil
}

// NewServiceSignerFromConfig reads the private key cfg names and returns a
// ServiceSigner for self. A key ID of another service is an error, so a service
// can't start with a key that isn't its own.
func NewServiceSignerFromConfig(self Service, cfg ServiceKeyConfig) (*ServiceSigner, error) {
	data, err := os.ReadFile(cfg.PrivateKeyFile)
	if err != nil {
		return nil, fmt.Errorf("read service key %q: %w", cfg.ID, err)
	}

	key, err := ParsePrivateKeyPEM(data)
	if err != nil {
		return nil, fmt.Errorf("parse service key %q: %w", cfg.ID, err)
	}

	signer, err := NewServiceSigner(cfg.ID, key)
	if err != nil {
		return nil, err
	}

	if signer.service != self {
		return nil, fmt.Errorf("%w: service key %q is not a key of %s", ErrInvalidConfig, cfg.ID, self)
	}

	return signer, nil
}

// Sign returns a token that audience, and no other service, accepts from this one.
func (s *ServiceSigner) Sign(audience Service) (string, error) {
	now := time.Now()

	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.RegisteredClaims{
		Issuer:    string(s.service),
		Subject:   string(s.service),
		Audience:  jwt.ClaimStrings{string(audience)},
		ExpiresAt: jwt.NewNumericDate(now.Add(serviceTokenTTL)),
		NotBefore: jwt.NewNumericDate(now),
		IssuedAt:  jwt.NewNumericDate(now),
		ID:        "",
	})
	token.Header["kid"] = s.keyID

	signed, err := token.SignedString(s.key)
	if err != nil {
		return "", fmt.Errorf("auth: sign service token: %w", err)
	}

	return signed, nil
}

// serviceKey is a public key and the only service it speaks for.
type serviceKey struct {
	service Service
	key     ed25519.PublicKey
}

// ServiceVerifier checks the tokens other services call this one with.
type ServiceVerifier struct {
	keys   map[string]serviceKey
	parser *jwt.Parser
}

// NewServiceVerifier returns a ServiceVerifier for the service self that accepts
// tokens signed by any of keys, which maps a key ID ("<service>/<n>") to its
// public key.
func NewServiceVerifier(self Service, keys map[string]ed25519.PublicKey) (*ServiceVerifier, error) {
	if !slices.Contains(Services(), self) {
		return nil, fmt.Errorf("%w: unknown service %q", ErrInvalidConfig, self)
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("%w: no public keys of calling services", ErrInvalidConfig)
	}

	callers := make(map[string]serviceKey, len(keys))

	for keyID, key := range keys {
		service, err := serviceOfKeyID(keyID)
		if err != nil {
			return nil, err
		}

		if len(key) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("%w: public key %q must be %d bytes", ErrInvalidConfig, keyID, ed25519.PublicKeySize)
		}

		callers[keyID] = serviceKey{service: service, key: key}
	}

	return &ServiceVerifier{
		keys: callers,
		parser: jwt.NewParser(
			jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
			jwt.WithAudience(string(self)),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
			jwt.WithLeeway(clockSkew),
			jwt.WithStrictDecoding(),
		),
	}, nil
}

// NewServiceVerifierFromConfig reads the public keys cfg names and returns a
// ServiceVerifier for the service self.
func NewServiceVerifierFromConfig(self Service, cfg ServiceCallersConfig) (*ServiceVerifier, error) {
	keys := make(map[string]ed25519.PublicKey, len(cfg.PublicKeyFiles))

	for _, keyID := range slices.Sorted(maps.Keys(cfg.PublicKeyFiles)) {
		data, err := os.ReadFile(cfg.PublicKeyFiles[keyID])
		if err != nil {
			return nil, fmt.Errorf("read public key %q: %w", keyID, err)
		}

		key, err := ParsePublicKeyPEM(data)
		if err != nil {
			return nil, fmt.Errorf("parse public key %q: %w", keyID, err)
		}

		keys[keyID] = key
	}

	return NewServiceVerifier(self, keys)
}

// Verify checks the token's signature, audience and lifetime, and returns the
// service that signed it. A key only speaks for the service in its ID, so no
// service can sign as another.
func (v *ServiceVerifier) Verify(tokenString string) (Service, error) {
	var (
		claims jwt.RegisteredClaims
		signer serviceKey
	)

	_, err := v.parser.ParseWithClaims(tokenString, &claims, func(token *jwt.Token) (any, error) {
		keyID, ok := token.Header["kid"].(string)
		if !ok {
			return nil, errUnknownKeyID
		}

		key, ok := v.keys[keyID]
		if !ok {
			return nil, fmt.Errorf("%w %q", errUnknownKeyID, keyID)
		}

		signer = key

		return key.key, nil
	})
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrInvalidServiceToken, err)
	}

	if claims.Issuer != string(signer.service) {
		return "", fmt.Errorf("%w: %w", ErrInvalidServiceToken, errKeyOfOtherService)
	}

	return signer.service, nil
}

// serviceOfKeyID returns the service a key ID of the form "<service>/<n>" names.
func serviceOfKeyID(keyID string) (Service, error) {
	name, n, found := strings.Cut(keyID, "/")
	if !found || n == "" || !slices.Contains(Services(), Service(name)) {
		return "", fmt.Errorf("%w: key id %q must be <service>/<n> with a known service", ErrInvalidConfig, keyID)
	}

	return Service(name), nil
}
