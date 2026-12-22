// Package auth issues and checks access tokens and guards Echo routes by role.
//
// Access tokens are JWTs signed with Ed25519 (JWT alg "EdDSA"). Only the user
// service holds the private key and signs tokens; every other service verifies
// them with the public key, so no other service can mint a token even if its
// config leaks.
//
// The "kid" header names the key that signed a token, and a Verifier accepts
// several keys at once. To rotate: give every service the new public key, switch
// the user service to the new private key, then drop the old public key once the
// last token it signed has expired.
package auth

import (
	"crypto/ed25519"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/httpserver/httperror"
	"github.com/estmaxime/parkly/services/shared/logger"
)

// clockSkew is how far apart the clocks of the signing and verifying services may be.
const clockSkew = 30 * time.Second

var (
	// ErrInvalidToken wraps every reason Verify rejects a token.
	ErrInvalidToken = errors.New("invalid access token")
	// ErrInvalidConfig is returned when a Signer or Verifier is built with bad settings.
	ErrInvalidConfig = errors.New("invalid auth config")

	errUnknownKeyID = errors.New("unknown key id")
	errNoSubject    = errors.New("subject is not a user id")
	errNoRole       = errors.New("missing role")
)

// Claims are the claims of an access token: the user ID in "sub", the role in "role".
type Claims struct {
	jwt.RegisteredClaims

	Role Role `json:"role"`
}

// Identity is the user a verified access token belongs to.
type Identity struct {
	UserID uuid.UUID
	Role   Role
}

// Signer issues access tokens. Only the user service creates one.
type Signer struct {
	keyID  string
	key    ed25519.PrivateKey
	issuer string
	ttl    time.Duration
}

// NewSigner returns a Signer that signs with key, names it keyID in the "kid"
// header, and issues tokens valid for ttl.
func NewSigner(keyID string, key ed25519.PrivateKey, issuer string, ttl time.Duration) (*Signer, error) {
	switch {
	case keyID == "":
		return nil, fmt.Errorf("%w: empty key id", ErrInvalidConfig)
	case len(key) != ed25519.PrivateKeySize:
		return nil, fmt.Errorf("%w: ed25519 private key must be %d bytes", ErrInvalidConfig, ed25519.PrivateKeySize)
	case issuer == "":
		return nil, fmt.Errorf("%w: empty issuer", ErrInvalidConfig)
	case ttl <= 0:
		return nil, fmt.Errorf("%w: token ttl must be positive", ErrInvalidConfig)
	}

	return &Signer{keyID: keyID, key: key, issuer: issuer, ttl: ttl}, nil
}

// Sign returns a signed access token for the user.
func (s *Signer) Sign(userID uuid.UUID, role Role) (string, error) {
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    s.issuer,
			Subject:   userID.String(),
			Audience:  nil,
			ExpiresAt: jwt.NewNumericDate(now.Add(s.ttl)),
			NotBefore: jwt.NewNumericDate(now),
			IssuedAt:  jwt.NewNumericDate(now),
			ID:        uuid.NewString(),
		},
	})
	token.Header["kid"] = s.keyID

	signed, err := token.SignedString(s.key)
	if err != nil {
		return "", fmt.Errorf("auth: sign access token: %w", err)
	}

	return signed, nil
}

// Verifier checks access tokens. Every service that serves signed-in users creates one.
type Verifier struct {
	keys   map[string]ed25519.PublicKey
	parser *jwt.Parser
}

// NewVerifier returns a Verifier that accepts tokens from issuer signed by any
// of keys, which maps a "kid" header value to its public key.
func NewVerifier(issuer string, keys map[string]ed25519.PublicKey) (*Verifier, error) {
	if issuer == "" {
		return nil, fmt.Errorf("%w: empty issuer", ErrInvalidConfig)
	}

	if len(keys) == 0 {
		return nil, fmt.Errorf("%w: no public keys", ErrInvalidConfig)
	}

	copied := make(map[string]ed25519.PublicKey, len(keys))

	for keyID, key := range keys {
		if keyID == "" || len(key) != ed25519.PublicKeySize {
			return nil, fmt.Errorf("%w: public key %q must have an id and be %d bytes",
				ErrInvalidConfig, keyID, ed25519.PublicKeySize)
		}

		copied[keyID] = key
	}

	return &Verifier{
		keys: copied,
		parser: jwt.NewParser(
			// Accepting only EdDSA blocks "alg: none" and HS256-with-the-public-key forgeries.
			jwt.WithValidMethods([]string{jwt.SigningMethodEdDSA.Alg()}),
			jwt.WithIssuer(issuer),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
			jwt.WithLeeway(clockSkew),
			// Rejects base64 with non-zero padding bits, so a token has exactly one encoding.
			jwt.WithStrictDecoding(),
		),
	}, nil
}

// Verify checks the token's signature, issuer and lifetime, and returns whom it belongs to.
func (v *Verifier) Verify(tokenString string) (Identity, error) {
	var claims Claims

	if _, err := v.parser.ParseWithClaims(tokenString, &claims, v.publicKey); err != nil {
		return Identity{}, fmt.Errorf("%w: %w", ErrInvalidToken, err)
	}

	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return Identity{}, fmt.Errorf("%w: %w: %w", ErrInvalidToken, errNoSubject, err)
	}

	if claims.Role == "" {
		return Identity{}, fmt.Errorf("%w: %w", ErrInvalidToken, errNoRole)
	}

	return Identity{UserID: userID, Role: claims.Role}, nil
}

func (v *Verifier) publicKey(token *jwt.Token) (any, error) {
	keyID, ok := token.Header["kid"].(string)
	if !ok {
		return nil, fmt.Errorf("%w: no kid header", errUnknownKeyID)
	}

	key, ok := v.keys[keyID]
	if !ok {
		return nil, fmt.Errorf("%w %q", errUnknownKeyID, keyID)
	}

	return key, nil
}

// JWTAuth verifies the "Authorization: Bearer" token and stores the user ID and
// role in the request context (see UserIDFromContext and RoleFromContext). It
// answers 401 when the token is missing or invalid.
func JWTAuth(v *Verifier) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tokenString, ok := bearerToken(c.Request().Header.Get(echo.HeaderAuthorization))
			if !ok {
				c.Response().Header().Set(echo.HeaderWWWAuthenticate, "Bearer")

				return httperror.Write(c, http.StatusUnauthorized, "A bearer access token is required.")
			}

			return authenticate(c, v, tokenString, next)
		}
	}
}

// OptionalJWTAuth is JWTAuth for operations that also serve anonymous callers.
// Without an Authorization header the request goes on with no identity in its
// context; a header with a missing or invalid token still gets 401, so a client
// with an expired token learns to refresh it instead of silently seeing less.
func OptionalJWTAuth(v *Verifier) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			header := c.Request().Header.Get(echo.HeaderAuthorization)
			if header == "" {
				return next(c)
			}

			tokenString, ok := bearerToken(header)
			if !ok {
				c.Response().Header().Set(echo.HeaderWWWAuthenticate, "Bearer")

				return httperror.Write(c, http.StatusUnauthorized, "A bearer access token is required.")
			}

			return authenticate(c, v, tokenString, next)
		}
	}
}

// JWTAuthFromQuery is JWTAuth for WebSocket handshakes, which browsers can't
// send headers with: it reads the token from the query parameter param.
func JWTAuthFromQuery(v *Verifier, param string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			tokenString := strings.TrimSpace(c.QueryParam(param))
			if tokenString == "" {
				return httperror.Write(c, http.StatusUnauthorized,
					"An access token is required in the "+param+" query parameter.")
			}

			return authenticate(c, v, tokenString, next)
		}
	}
}

// authenticate verifies tokenString and runs next with the identity in the
// request context, or answers 401.
func authenticate(c echo.Context, v *Verifier, tokenString string, next echo.HandlerFunc) error {
	identity, err := v.Verify(tokenString)
	if err != nil {
		if l, found := logger.FromCtx(c.Request().Context()); found {
			l.Info("authentication failed: invalid access token", zap.Error(err))
		}

		c.Response().Header().Set(echo.HeaderWWWAuthenticate, `Bearer error="invalid_token"`)

		return httperror.Write(c, http.StatusUnauthorized, "The access token is invalid or expired.")
	}

	ctx := WithUserID(c.Request().Context(), identity.UserID)
	ctx = WithRole(ctx, identity.Role)
	c.SetRequest(c.Request().WithContext(ctx))

	return next(c)
}

func bearerToken(header string) (string, bool) {
	scheme, token, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	token = strings.TrimSpace(token)

	return token, token != ""
}

// ParsePrivateKeyPEM reads an Ed25519 private key in PKCS #8 PEM form, as made by
// `openssl genpkey -algorithm ed25519 -out private.pem`.
func ParsePrivateKeyPEM(data []byte) (ed25519.PrivateKey, error) {
	key, err := jwt.ParseEdPrivateKeyFromPEM(data)
	if err != nil {
		return nil, fmt.Errorf("%w: parse ed25519 private key: %w", ErrInvalidConfig, err)
	}

	edKey, ok := key.(ed25519.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("%w: not an ed25519 private key", ErrInvalidConfig)
	}

	return edKey, nil
}

// ParsePublicKeyPEM reads an Ed25519 public key in PKIX PEM form, as made by
// `openssl pkey -in private.pem -pubout -out public.pem`.
func ParsePublicKeyPEM(data []byte) (ed25519.PublicKey, error) {
	key, err := jwt.ParseEdPublicKeyFromPEM(data)
	if err != nil {
		return nil, fmt.Errorf("%w: parse ed25519 public key: %w", ErrInvalidConfig, err)
	}

	edKey, ok := key.(ed25519.PublicKey)
	if !ok {
		return nil, fmt.Errorf("%w: not an ed25519 public key", ErrInvalidConfig)
	}

	return edKey, nil
}
