package service

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/security"
)

type memorySessionRepo struct {
	mu              sync.Mutex
	active          map[int]string
	tokens          map[string]*models.UserRefreshToken
	failReplacement bool
}

func newMemorySessionRepo() *memorySessionRepo {
	return &memorySessionRepo{active: map[int]string{}, tokens: map[string]*models.UserRefreshToken{}}
}

func (r *memorySessionRepo) CreateRefreshToken(_ context.Context, token *models.UserRefreshToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copy := *token
	r.tokens[token.TokenHash] = &copy
	return nil
}

func (r *memorySessionRepo) GetRefreshTokenByHash(_ context.Context, hash string) (*models.UserRefreshToken, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	token := r.tokens[hash]
	if token == nil {
		return nil, errors.New("not found")
	}
	copy := *token
	return &copy, nil
}

func (r *memorySessionRepo) ReplaceActiveSession(_ context.Context, userID int, sessionIDHash string, _ time.Time, refreshToken *models.UserRefreshToken, _ *int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failReplacement {
		return errors.New("simulated transaction failure")
	}
	r.active[userID] = sessionIDHash
	for _, token := range r.tokens {
		if token.UserID == userID {
			token.IsRevoked = true
			token.RevocationReason = "session_replaced"
		}
	}
	if refreshToken != nil {
		copy := *refreshToken
		r.tokens[refreshToken.TokenHash] = &copy
	}
	return nil
}

func (r *memorySessionRepo) ValidateActiveSession(_ context.Context, userID int, sessionIDHash string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active[userID] != sessionIDHash || sessionIDHash == "" {
		return errors.New("inactive session")
	}
	return nil
}

func (r *memorySessionRepo) RotateRefreshToken(_ context.Context, oldID uuid.UUID, next *models.UserRefreshToken) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.active[next.UserID] != next.AuthSessionIDHash {
		return errors.New("session replaced")
	}
	var old *models.UserRefreshToken
	for _, token := range r.tokens {
		if token.ID == oldID {
			old = token
			break
		}
	}
	if old == nil || old.IsRevoked {
		return errors.New("refresh token already consumed")
	}
	old.IsRevoked = true
	old.RevocationReason = "rotated"
	copy := *next
	r.tokens[next.TokenHash] = &copy
	return nil
}

func (r *memorySessionRepo) RevokeFamily(_ context.Context, familyID uuid.UUID, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, token := range r.tokens {
		if token.FamilyID == familyID {
			token.IsRevoked = true
			token.RevocationReason = reason
			if r.active[token.UserID] == token.AuthSessionIDHash {
				delete(r.active, token.UserID)
			}
		}
	}
	return nil
}

func (r *memorySessionRepo) RevokeByUserID(_ context.Context, userID int, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.active, userID)
	for _, token := range r.tokens {
		if token.UserID == userID {
			token.IsRevoked = true
			token.RevocationReason = reason
		}
	}
	return nil
}

func (r *memorySessionRepo) RevokeByTokenHash(_ context.Context, hash, reason string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if token := r.tokens[hash]; token != nil {
		token.IsRevoked = true
		token.RevocationReason = reason
		if r.active[token.UserID] == token.AuthSessionIDHash {
			delete(r.active, token.UserID)
		}
	}
	return nil
}

type memorySessionUsers struct{ user *models.User }

func (r memorySessionUsers) GetByID(context.Context, int) (*models.User, error) { return r.user, nil }

func parseSessionClaims(t *testing.T, token string) *security.Claims {
	t.Helper()
	claims, err := security.ParseJWT(token, "test-secret-with-more-than-thirty-two-bytes")
	if err != nil {
		t.Fatalf("parse generated access token: %v", err)
	}
	return claims
}

func TestLastSuccessfulLoginReplacesPreviousAccessAndRefresh(t *testing.T) {
	repo := newMemorySessionRepo()
	user := &models.User{ID: 7, Name: "Test", Role: "buyer", IsActive: true, BuyerTier: "normal"}
	svc := NewSessionService(repo, memorySessionUsers{user}, "test-secret-with-more-than-thirty-two-bytes", true)

	oldAccess, oldRefresh, _, err := svc.CreateSession(context.Background(), user, "", "")
	if err != nil {
		t.Fatal(err)
	}
	newAccess, _, _, err := svc.CreateSession(context.Background(), user, "", "")
	if err != nil {
		t.Fatal(err)
	}

	oldClaims := parseSessionClaims(t, oldAccess)
	newClaims := parseSessionClaims(t, newAccess)
	if err := svc.ValidateActiveSession(context.Background(), user.ID, oldClaims.AuthSessionID); err == nil {
		t.Fatal("previous access-token session remained active")
	}
	if err := svc.ValidateActiveSession(context.Background(), user.ID, newClaims.AuthSessionID); err != nil {
		t.Fatalf("latest login is not active: %v", err)
	}
	if _, _, _, err := svc.RotateSession(context.Background(), oldRefresh, "", ""); err == nil {
		t.Fatal("previous refresh token renewed a replaced session")
	}
}

func TestConcurrentSuccessfulLoginsLeaveExactlyOneActiveSession(t *testing.T) {
	repo := newMemorySessionRepo()
	user := &models.User{ID: 9, Name: "Concurrent", Role: "seller", IsActive: true, BuyerTier: "normal"}
	svc := NewSessionService(repo, memorySessionUsers{user}, "test-secret-with-more-than-thirty-two-bytes", true)

	const logins = 12
	claims := make([]*security.Claims, logins)
	var wg sync.WaitGroup
	for i := range logins {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			access, _, _, err := svc.CreateSession(context.Background(), user, "", "")
			if err != nil {
				t.Errorf("login %d failed: %v", i, err)
				return
			}
			claims[i] = parseSessionClaims(t, access)
		}(i)
	}
	wg.Wait()

	valid := 0
	for _, c := range claims {
		if c != nil && svc.ValidateActiveSession(context.Background(), user.ID, c.AuthSessionID) == nil {
			valid++
		}
	}
	if valid != 1 {
		t.Fatalf("expected exactly one authoritative session, got %d", valid)
	}
}

func TestReplacementTransactionFailurePreservesPreviousSession(t *testing.T) {
	repo := newMemorySessionRepo()
	user := &models.User{ID: 12, Name: "Rollback", Role: "buyer", IsActive: true, BuyerTier: "normal"}
	svc := NewSessionService(repo, memorySessionUsers{user}, "test-secret-with-more-than-thirty-two-bytes", true)
	oldAccess, _, _, err := svc.CreateSession(context.Background(), user, "", "")
	if err != nil {
		t.Fatal(err)
	}
	oldClaims := parseSessionClaims(t, oldAccess)

	repo.mu.Lock()
	repo.failReplacement = true
	repo.mu.Unlock()
	if _, _, _, err := svc.CreateSession(context.Background(), user, "", ""); err == nil {
		t.Fatal("expected simulated replacement transaction failure")
	}
	if err := svc.ValidateActiveSession(context.Background(), user.ID, oldClaims.AuthSessionID); err != nil {
		t.Fatalf("failed replacement invalidated prior session: %v", err)
	}
}

func TestRefreshRacingWithLoginCannotRestoreOldSession(t *testing.T) {
	repo := newMemorySessionRepo()
	user := &models.User{ID: 15, Name: "Race", Role: "buyer", IsActive: true, BuyerTier: "normal"}
	svc := NewSessionService(repo, memorySessionUsers{user}, "test-secret-with-more-than-thirty-two-bytes", true)
	oldAccess, oldRefresh, _, err := svc.CreateSession(context.Background(), user, "", "")
	if err != nil {
		t.Fatal(err)
	}
	oldClaims := parseSessionClaims(t, oldAccess)

	start := make(chan struct{})
	var wg sync.WaitGroup
	var loginAccess string
	var loginErr error
	var refreshAccess string
	var refreshErr error
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		loginAccess, _, _, loginErr = svc.CreateSession(context.Background(), user, "", "")
	}()
	go func() {
		defer wg.Done()
		<-start
		refreshAccess, _, _, refreshErr = svc.RotateSession(context.Background(), oldRefresh, "", "")
	}()
	close(start)
	wg.Wait()

	if loginErr != nil {
		t.Fatalf("new login failed: %v", loginErr)
	}
	if err := svc.ValidateActiveSession(context.Background(), user.ID, oldClaims.AuthSessionID); err == nil {
		t.Fatal("old session survived a concurrent new login")
	}
	loginClaims := parseSessionClaims(t, loginAccess)
	if err := svc.ValidateActiveSession(context.Background(), user.ID, loginClaims.AuthSessionID); err != nil {
		t.Fatalf("new login is not authoritative: %v", err)
	}
	if refreshErr == nil {
		claims := parseSessionClaims(t, refreshAccess)
		if err := svc.ValidateActiveSession(context.Background(), user.ID, claims.AuthSessionID); err == nil {
			t.Fatal("refresh racing with login restored an obsolete session")
		}
	}
}
