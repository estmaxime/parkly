package service_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"

	"github.com/estmaxime/parkly/services/shared/auth"

	"github.com/estmaxime/parkly/services/user/internal/domain/entity"
	"github.com/estmaxime/parkly/services/user/internal/hasher"
	repoerrs "github.com/estmaxime/parkly/services/user/internal/repository/errs"
	"github.com/estmaxime/parkly/services/user/internal/service"
	"github.com/estmaxime/parkly/services/user/internal/service/errs"
	repomocks "github.com/estmaxime/parkly/services/user/mocks/repository"
)

const (
	deviceID   = "parkly-device-1"
	refreshTTL = 7 * 24 * time.Hour
)

// txKey marks the context fakeTx gives, so inTx can tell it.
type txKey struct{}

// fakeTx runs a "transaction" without a database.
type fakeTx struct{}

func (fakeTx) WithinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(context.WithValue(ctx, txKey{}, true))
}

// inTx matches the context of a call inside a transaction.
func inTx() gomock.Matcher {
	return gomock.Cond(func(ctx context.Context) bool { return ctx.Value(txKey{}) != nil })
}

type fixture struct {
	svc      *service.UserService
	users    *repomocks.MockUserRepository
	lister   *repomocks.MockUserLister
	sessions *repomocks.MockSessionRepository
	oauth    *repomocks.MockOAuthProviderRepository
	cache    *repomocks.MockUserCache
	avatars  *repomocks.MockAvatarStore
	reader   *repomocks.MockAvatarReader
	google   *repomocks.MockGoogleTokenVerifier
	events   *repomocks.MockEventPublisher
	verifier *auth.Verifier
}

// newFixture returns a UserService on mocks that signs real Ed25519 access
// tokens, and the verifier the other services would check them with.
func newFixture(t *testing.T) fixture {
	t.Helper()

	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate key: %v", err)
	}

	signer, err := auth.NewSigner("k1", priv, "parkly", 15*time.Minute)
	if err != nil {
		t.Fatalf("NewSigner: %v", err)
	}

	verifier, err := auth.NewVerifier("parkly", map[string]ed25519.PublicKey{"k1": pub})
	if err != nil {
		t.Fatalf("NewVerifier: %v", err)
	}

	ctrl := gomock.NewController(t)
	f := fixture{
		users:    repomocks.NewMockUserRepository(ctrl),
		lister:   repomocks.NewMockUserLister(ctrl),
		sessions: repomocks.NewMockSessionRepository(ctrl),
		oauth:    repomocks.NewMockOAuthProviderRepository(ctrl),
		cache:    repomocks.NewMockUserCache(ctrl),
		avatars:  repomocks.NewMockAvatarStore(ctrl),
		reader:   repomocks.NewMockAvatarReader(ctrl),
		google:   repomocks.NewMockGoogleTokenVerifier(ctrl),
		events:   repomocks.NewMockEventPublisher(ctrl),
		verifier: verifier,
	}

	f.svc = service.NewUserService(service.Deps{
		Tx:              fakeTx{},
		Events:          f.events,
		Users:           f.users,
		Lister:          f.lister,
		Sessions:        f.sessions,
		OAuthProviders:  f.oauth,
		Cache:           f.cache,
		Avatars:         f.avatars,
		AvatarReader:    f.reader,
		Google:          f.google,
		Tokens:          signer,
		RefreshTokenTTL: refreshTTL,
		Logger:          zap.NewNop(),
	})

	return f
}

// cacheMiss makes every cache read miss and lets writes through.
func (f fixture) cacheMiss() {
	f.cache.EXPECT().GetByID(gomock.Any(), gomock.Any()).Return(nil, repoerrs.ErrCacheMiss).AnyTimes()
	f.cache.EXPECT().SetUser(gomock.Any(), gomock.Any()).Return(nil).AnyTimes()
}

// expectAccessToken fails t unless the verifier accepts token for user.
func (f fixture) expectAccessToken(t *testing.T, token string, userID uuid.UUID, role auth.Role) {
	t.Helper()

	identity, err := f.verifier.Verify(token)
	if err != nil {
		t.Fatalf("the verifier rejects the access token: %v", err)
	}

	if identity.UserID != userID || identity.Role != role {
		t.Fatalf("token identity: got %+v, want %s %s", identity, userID, role)
	}
}

func newUser(t *testing.T, password string, role entity.UserRole) *entity.User {
	t.Helper()

	hashed, err := hasher.HashStr(password)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}

	user, err := entity.NewUser("Olena", "Kovalenko", hashed, "olena@example.com", role)
	if err != nil {
		t.Fatalf("NewUser: %v", err)
	}

	return user
}

func sha256Hex(s string) string {
	sum := sha256.Sum256([]byte(s))

	return hex.EncodeToString(sum[:])
}

func expectErr(t *testing.T, err, want error) {
	t.Helper()

	if !errors.Is(err, want) {
		t.Fatalf("got error %v, want %v", err, want)
	}
}

func appMessage(t *testing.T, err error) string {
	t.Helper()

	var appErr *errs.AppError
	if !errors.As(err, &appErr) {
		t.Fatalf("not an AppError: %v", err)
	}

	return appErr.Message
}
