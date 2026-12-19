package service

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/pkg/validations"
)

var ErrDevelopmentOTPUnavailable = errors.New("development OTP console is disabled or isolated test account is not configured")

type DevelopmentOTPChallenge struct {
	UserID    int       `json:"user_id"`
	Purpose   string    `json:"purpose"`
	OTP       string    `json:"otp"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type DevelopmentOTPHistoryEntry struct {
	UserID    int       `json:"user_id"`
	Purpose   string    `json:"purpose"`
	Status    string    `json:"status"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type DevelopmentTestAccount struct {
	UserID      int    `json:"user_id"`
	DisplayName string `json:"display_name"`
	PhoneMasked string `json:"phone_masked"`
	Role        string `json:"role"`
}

type DevelopmentOTPService struct {
	challenges *repository.DualOTPRepo
	users      *repository.UserRepo
	enabled    bool
	testUsers  map[int]struct{}
	mu         sync.Mutex
	active     map[string]DevelopmentOTPChallenge
	history    []DevelopmentOTPHistoryEntry
}

func NewDevelopmentOTPService(challenges *repository.DualOTPRepo, users *repository.UserRepo, enabled bool, testUserIDs []int) *DevelopmentOTPService {
	allowed := make(map[int]struct{}, len(testUserIDs))
	for _, id := range testUserIDs {
		if id > 0 {
			allowed[id] = struct{}{}
		}
	}
	return &DevelopmentOTPService{
		challenges: challenges,
		users:      users,
		enabled:    enabled && len(allowed) > 0,
		testUsers:  allowed,
		active:     make(map[string]DevelopmentOTPChallenge),
	}
}

func (s *DevelopmentOTPService) ready(ctx context.Context, userID int) error {
	if !s.enabled || s.challenges == nil || s.users == nil {
		return ErrDevelopmentOTPUnavailable
	}
	if _, ok := s.testUsers[userID]; !ok {
		return ErrDevelopmentOTPUnavailable
	}
	isolated, err := s.challenges.IsDevelopmentDatabase(ctx)
	if err != nil {
		return err
	}
	if !isolated {
		return ErrDevelopmentOTPUnavailable
	}
	return nil
}

func (s *DevelopmentOTPService) Generate(ctx context.Context, userID int, purpose string) (*DevelopmentOTPChallenge, error) {
	if err := s.ready(ctx, userID); err != nil {
		return nil, err
	}
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	switch purpose {
	case "register", "login", "reset_password", "phone_change", "account_security":
	default:
		return nil, errors.New("development OTP purpose is not supported")
	}

	user, err := s.users.GetByID(ctx, userID)
	if err != nil || user == nil || (user.Role != "seller" && user.Role != "buyer") {
		return nil, ErrDevelopmentOTPUnavailable
	}
	phone := strings.TrimSpace(user.Phone)
	phoneResult := validations.ValidateEthiopianPhone(phone)
	if !phoneResult.Valid {
		return nil, errors.New("test account does not have a valid phone number")
	}
	uid := userID
	code, err := s.challenges.CreateNormalSMSOTP(ctx, phoneResult.Normalized, "", purpose, user.Role, "dev_console", &uid, 5)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	challenge := DevelopmentOTPChallenge{
		UserID:    userID,
		Purpose:   purpose,
		OTP:       code,
		Status:    "active",
		CreatedAt: now,
		ExpiresAt: now.Add(5 * time.Minute),
	}
	s.mu.Lock()
	s.active[developmentOTPKey(userID, purpose)] = challenge
	s.history = append(s.history, DevelopmentOTPHistoryEntry{
		UserID: userID, Purpose: purpose, Status: "generated", CreatedAt: now, ExpiresAt: challenge.ExpiresAt,
	})
	s.trimHistoryLocked()
	s.mu.Unlock()
	return &challenge, nil
}

func (s *DevelopmentOTPService) GetActive(ctx context.Context, userID int, purpose string) (*DevelopmentOTPChallenge, error) {
	if err := s.ready(ctx, userID); err != nil {
		return nil, err
	}
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if err := s.reconcileActiveChallenge(ctx, userID, purpose); err != nil {
		return nil, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	key := developmentOTPKey(userID, purpose)
	challenge, ok := s.active[key]
	if !ok {
		return nil, errors.New("no active test OTP is available")
	}
	if time.Now().After(challenge.ExpiresAt) {
		challenge.Status = "expired"
		delete(s.active, key)
		s.appendHistoryLocked(DevelopmentOTPHistoryEntry{
			UserID: userID, Purpose: purpose, Status: "expired", CreatedAt: challenge.CreatedAt, ExpiresAt: challenge.ExpiresAt,
		})
		return nil, errors.New("test OTP has expired")
	}
	return &challenge, nil
}

func (s *DevelopmentOTPService) Invalidate(ctx context.Context, userID int, purpose string) error {
	if err := s.ready(ctx, userID); err != nil {
		return err
	}
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	user, err := s.users.GetByID(ctx, userID)
	if err != nil || user == nil {
		return ErrDevelopmentOTPUnavailable
	}
	phoneResult := validations.ValidateEthiopianPhone(user.Phone)
	if !phoneResult.Valid {
		return ErrDevelopmentOTPUnavailable
	}
	if err := s.challenges.InvalidateNormalSMSOTP(ctx, phoneResult.Normalized, purpose); err != nil {
		return err
	}
	key := developmentOTPKey(userID, purpose)
	s.mu.Lock()
	challenge, ok := s.active[key]
	if ok {
		delete(s.active, key)
		s.appendHistoryLocked(DevelopmentOTPHistoryEntry{
			UserID: userID, Purpose: purpose, Status: "invalidated", CreatedAt: challenge.CreatedAt, ExpiresAt: challenge.ExpiresAt,
		})
	}
	s.mu.Unlock()
	return nil
}

func (s *DevelopmentOTPService) History(ctx context.Context, userID int) ([]DevelopmentOTPHistoryEntry, error) {
	if err := s.ready(ctx, userID); err != nil {
		return nil, err
	}
	for _, purpose := range []string{"register", "login", "reset_password", "phone_change", "account_security"} {
		if err := s.reconcileActiveChallenge(ctx, userID, purpose); err != nil {
			return nil, err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	result := make([]DevelopmentOTPHistoryEntry, 0)
	for i := len(s.history) - 1; i >= 0; i-- {
		if s.history[i].UserID == userID {
			result = append(result, s.history[i])
		}
	}
	return result, nil
}

func (s *DevelopmentOTPService) reconcileActiveChallenge(ctx context.Context, userID int, purpose string) error {
	key := developmentOTPKey(userID, purpose)
	s.mu.Lock()
	challenge, exists := s.active[key]
	s.mu.Unlock()
	if !exists {
		return nil
	}
	user, err := s.users.GetByID(ctx, userID)
	if err != nil || user == nil {
		return ErrDevelopmentOTPUnavailable
	}
	phone := validations.ValidateEthiopianPhone(user.Phone)
	if !phone.Valid {
		return ErrDevelopmentOTPUnavailable
	}
	status, expiresAt, err := s.challenges.NormalSMSOTPStatus(ctx, phone.Normalized, purpose)
	if err != nil {
		return err
	}
	if status == "pending" {
		return nil
	}
	if status == "missing" {
		status = "invalidated"
	}
	s.mu.Lock()
	if current, ok := s.active[key]; ok && current.CreatedAt.Equal(challenge.CreatedAt) {
		delete(s.active, key)
		s.appendHistoryLocked(DevelopmentOTPHistoryEntry{
			UserID: userID, Purpose: purpose, Status: status, CreatedAt: challenge.CreatedAt, ExpiresAt: expiresAt,
		})
	}
	s.mu.Unlock()
	return nil
}

func (s *DevelopmentOTPService) TestAccounts(ctx context.Context) ([]DevelopmentTestAccount, error) {
	if !s.enabled || s.challenges == nil || s.users == nil {
		return nil, ErrDevelopmentOTPUnavailable
	}
	isolated, err := s.challenges.IsDevelopmentDatabase(ctx)
	if err != nil {
		return nil, err
	}
	if !isolated {
		return nil, ErrDevelopmentOTPUnavailable
	}
	accounts := make([]DevelopmentTestAccount, 0, len(s.testUsers))
	for id := range s.testUsers {
		user, err := s.users.GetByID(ctx, id)
		if err != nil || user == nil || (user.Role != "seller" && user.Role != "buyer") {
			continue
		}
		accounts = append(accounts, DevelopmentTestAccount{
			UserID:      user.ID,
			DisplayName: user.Name,
			PhoneMasked: MaskPhoneNumber(user.Phone),
			Role:        user.Role,
		})
	}
	sort.Slice(accounts, func(i, j int) bool { return accounts[i].UserID < accounts[j].UserID })
	return accounts, nil
}

func developmentOTPKey(userID int, purpose string) string {
	return strconv.Itoa(userID) + ":" + strings.TrimSpace(strings.ToLower(purpose))
}

func (s *DevelopmentOTPService) appendHistoryLocked(entry DevelopmentOTPHistoryEntry) {
	s.history = append(s.history, entry)
	s.trimHistoryLocked()
}

func (s *DevelopmentOTPService) trimHistoryLocked() {
	const maxHistory = 1000
	if len(s.history) > maxHistory {
		s.history = append([]DevelopmentOTPHistoryEntry(nil), s.history[len(s.history)-maxHistory:]...)
	}
}
