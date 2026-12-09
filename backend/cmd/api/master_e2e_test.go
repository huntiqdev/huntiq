package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/config"
	"github.com/your-org/used-tools-marketplace/internal/database"
	handlers "github.com/your-org/used-tools-marketplace/internal/handler"
	"github.com/your-org/used-tools-marketplace/internal/middleware"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/payment"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/security"
	"github.com/your-org/used-tools-marketplace/internal/service"
	"github.com/your-org/used-tools-marketplace/pkg/constants"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
	"github.com/your-org/used-tools-marketplace/pkg/validations"
	"golang.org/x/crypto/bcrypt"
)

type capturedSMS struct {
	Phone   string
	Code    string
	Purpose string
}

type apiEnvelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   string          `json:"error"`
	Message string          `json:"message"`
	Code    string          `json:"code"`
}

type e2eEnv struct {
	db              *pgxpool.Pool
	cfg             *config.Config
	appUnconfigured *fiber.App
	appConfigured   *fiber.App
	telebirrAdapter *payment.TelebirrAdapter
	nidpSecret      string
	telebirrSecret  string
	nidOTPService   *service.NationalIDOTPService
	smsMu           sync.Mutex
	smsInbox        map[string]capturedSMS
	txSeq           atomic.Int64
	testPhoneBase   int64
	trackMu         sync.Mutex
	createdUserIDs  []int
	createdPhones   []string
	createdProdIDs  []int
}

func (e *e2eEnv) trackUser(userID int, phone string) {
	e.trackMu.Lock()
	defer e.trackMu.Unlock()
	if userID > 0 {
		e.createdUserIDs = append(e.createdUserIDs, userID)
	}
	if phone != "" {
		e.createdPhones = append(e.createdPhones, phone)
	}
}

func (e *e2eEnv) trackProduct(prodID int) {
	e.trackMu.Lock()
	defer e.trackMu.Unlock()
	if prodID > 0 {
		e.createdProdIDs = append(e.createdProdIDs, prodID)
	}
}

func (e *e2eEnv) uniquePhone(offset int64) string {
	// Unique valid Ethiopian mobile format +2519XXXXXXXX guaranteed to satisfy IsBogusEthiopianPhone
	for bump := int64(0); bump < 500; bump++ {
		num := (e.testPhoneBase + offset*137 + bump) % 90_000_000
		sub := fmt.Sprintf("9%08d", num+10_000_000)
		if !validations.IsBogusEthiopianPhone(sub) {
			return "+251" + sub
		}
	}
	return "+251937518426"
}

func (e *e2eEnv) lastOTP(phone, purpose string) (string, bool) {
	e.smsMu.Lock()
	defer e.smsMu.Unlock()
	v, ok := e.smsInbox[phone+"|"+purpose]
	return v.Code, ok
}

func loadTestDBConfig(t *testing.T) *config.Config {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("HUNTIQ_E2E_DATABASE_URL"))
	if dsn == "" {
		t.Skip("set HUNTIQ_E2E_DATABASE_URL to a dedicated disposable database to run API integration tests")
	}
	parsedDSN, err := url.Parse(dsn)
	if err != nil || !strings.Contains(strings.ToLower(parsedDSN.Path), "test") {
		t.Fatal("HUNTIQ_E2E_DATABASE_URL must point to a dedicated test database whose name contains 'test'")
	}
	host := parsedDSN.Query().Get("host")
	if host == "" {
		host = parsedDSN.Hostname()
	}
	loopback := host == "localhost" || strings.HasPrefix(host, "/tmp/")
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		loopback = true
	}
	if !loopback {
		t.Fatal("HUNTIQ_E2E_DATABASE_URL must connect through localhost or a /tmp Unix socket")
	}
	previousDSN, hadDSN := os.LookupEnv("DATABASE_URL")
	if err := os.Setenv("DATABASE_URL", dsn); err != nil {
		t.Fatalf("set test database URL: %v", err)
	}
	t.Cleanup(func() {
		if hadDSN {
			_ = os.Setenv("DATABASE_URL", previousDSN)
		} else {
			_ = os.Unsetenv("DATABASE_URL")
		}
	})
	return &config.Config{
		DBMaxConns:     8,
		DBMinConns:     1,
		AppBaseURL:     "http://localhost:3000",
		FrontendURL:    "http://localhost:3000",
		JWTSecret:      strings.Repeat("j", 40),
		AllowOrigin:    "http://localhost:3000",
		OTPEncryptKey:  base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{'k'}, 32)),
		DevMode:        true,
		NIDPTimeoutSec: 5,
	}
}

func buildE2EApp(
	t *testing.T,
	cfg *config.Config,
	db *pgxpool.Pool,
	recordSMS func(phone, otpCode, purpose string),
) (*fiber.App, *payment.TelebirrAdapter, *service.NationalIDOTPService) {
	t.Helper()

	userRepo := repository.NewUserRepo(db)
	productRepo := repository.NewProductRepo(db)
	catRepo := repository.NewCategoryRepo(db)
	locRepo := repository.NewLocationRepo(db)
	sellerRepo := repository.NewSellerRepo(db)
	paymentRepo := repository.NewPaymentRepo(db)
	adminRepo := repository.NewAdminRepo(db)
	smsRepo := repository.NewSMSRepo(db)
	identityRepo := repository.NewIdentityRepo(db)
	entRepo := repository.NewEntitlementRepo(db)
	otpCrypto, otpErr := security.NewOTPCrypto(cfg.OTPEncryptKey)
	if otpErr != nil {
		t.Fatalf("NewOTPCrypto failed: %v", otpErr)
	}
	dualOTPRepo := repository.NewDualOTPRepo(db, otpCrypto)
	nidpRepo := repository.NewNIDPRepo(db)
	membershipRepo := repository.NewMembershipRepo(db)
	ultraRepo := repository.NewUltraRepo(db)

	smsMgr := service.NewSMSManager(smsRepo, true)
	smsMgr.SetDeliveryObserver(recordSMS)

	normalOTPSvc := service.NewNormalSMSOTPService(dualOTPRepo, smsMgr, true)
	nidOTPSvc := service.NewNationalIDOTPService(dualOTPRepo, smsMgr, true)
	entSvc := service.NewEntitlementService(entRepo)

	nidpAdapter := service.NewOfficialEthiopianNIDPAdapter(cfg)
	nidpSvc := service.NewNIDPService(nidpRepo, userRepo, normalOTPSvc, nidOTPSvc, nidpAdapter, otpCrypto, cfg.AppBaseURL)

	tbAdapter := payment.NewTelebirrAdapter(payment.TelebirrAdapterConfig{
		AppID:       cfg.TelebirrAppID,
		AppKey:      cfg.TelebirrAppKey,
		ShortCode:   cfg.TelebirrShortCode,
		APIEndpoint: cfg.TelebirrAPIEndpoint,
		NotifyURL:   cfg.TelebirrNotifyURL,
		ReturnURL:   cfg.TelebirrReturnURL,
	})
	ethioAdapter := payment.NewEthioTelecomAdapter(payment.EthioTelecomAdapterConfig{})
	memSvc := service.NewMembershipService(membershipRepo, entRepo, entSvc, nidpRepo, tbAdapter, ethioAdapter, cfg)
	ultraSvc := service.NewUltraService(ultraRepo, entSvc, cfg.UltraBaseCNAME)

	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret).
		WithDevMode(true).
		WithOTPCrypto(otpCrypto).
		WithSMSManager(smsMgr).
		WithOTPObserver(recordSMS).
		WithDualOTPRepo(dualOTPRepo)

	identitySvc := service.NewIdentityService(identityRepo, true)
	paymentSvc := service.NewPaymentService(paymentRepo, userRepo, smsMgr, cfg.FrontendURL).WithIdentityService(identitySvc)
	productSvc := service.NewProductService(productRepo, catRepo, locRepo, userRepo)

	catHierRepo := repository.NewCategoryHierarchyRepo(db)
	catHierSvc := service.NewCategoryHierarchyService(catHierRepo)
	catHierH := handlers.NewCategoryHandler(catHierSvc)

	authH := handlers.NewAuthHandler(authSvc, db).WithDevMode(true)
	identityH := handlers.NewIdentityHandler(identitySvc).WithNIDP(nidpSvc, entRepo)
	memH := handlers.NewMembershipHandler(entSvc, entRepo, memSvc, membershipRepo, nidpSvc, nidpRepo, userRepo, sellerRepo)
	orgRepo := repository.NewOrganizationRepo(db)
	orgSvc := service.NewOrganizationService(orgRepo)
	orgH := handlers.NewOrganizationHandler(orgSvc)
	ultraH := handlers.NewUltraHandler(ultraSvc)
	payH := handlers.NewPaymentHandler(paymentSvc, adminRepo).WithMembershipService(memSvc)
	prodH := handlers.NewProductHandler(productSvc, authSvc)

	mw := middleware.New(cfg.JWTSecret).
		WithIsActiveChecker(func(userID int) (bool, error) {
			var active bool
			err := db.QueryRow(context.Background(), `SELECT COALESCE(is_active, TRUE) FROM users WHERE id = $1`, userID).Scan(&active)
			return active, err
		}).
		WithAdminSessionValidator(func(ctx context.Context, sessionID int, userID int) (*models.AdminSession, *models.User, error) {
			if sessionID <= 0 || userID <= 0 {
				return nil, nil, errors.New("missing admin session")
			}
			u, err := userRepo.GetByID(ctx, userID)
			if err != nil {
				return nil, nil, err
			}
			return &models.AdminSession{ID: sessionID, UserID: userID, Role: u.AdminRole, AbsoluteExpiresAt: time.Now().Add(time.Hour)}, u, nil
		})

	app := fiber.New(fiber.Config{
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			var appErr *apperrors.AppError
			if errors.As(err, &appErr) {
				return c.Status(appErr.HTTPStatus).JSON(fiber.Map{
					"success": false,
					"error":   appErr.Message,
					"code":    appErr.Code,
					"context": appErr.Context,
				})
			}
			var fe *fiber.Error
			if errors.As(err, &fe) {
				return c.Status(fe.Code).JSON(fiber.Map{"success": false, "error": fe.Message})
			}
			return c.Status(500).JSON(fiber.Map{"success": false, "error": err.Error()})
		},
	})

	api := app.Group("/api")

	api.Post("/auth/otp/send", authH.SendOTP)
	api.Post("/auth/otp/verify", authH.VerifyOTP)
	api.Post("/admin/login/verify", authH.AdminLoginVerifyOTP)
	api.Post("/auth/register", authH.UnifiedRegister)
	api.Post("/auth/login", authH.UnifiedLogin)
	api.Post("/seller/register", authH.Register)
	api.Post("/seller/login", authH.Login)
	api.Post("/buyer/register", authH.BuyerRegister)
	api.Post("/buyer/login", authH.BuyerLogin)
	api.Get("/auth/me", mw.RequireAuth, authH.GetMe)
	api.Get("/auth/capabilities", mw.RequireAuth, authH.GetCapabilities)
	api.Post("/organizations", mw.RequireAuth, orgH.RegisterOrganization)
	api.Get("/organizations/me", mw.RequireAuth, orgH.GetMyOrganization)
	api.Get("/organizations/me/members", mw.RequireAuth, orgH.ListMyMembers)
	api.Post("/organizations/me/members", mw.RequireAuth, orgH.AddMember)
	api.Put("/organizations/me/members/:memberId", mw.RequireAuth, orgH.UpdateMemberRole)
	api.Delete("/organizations/me/members/:memberId", mw.RequireAuth, orgH.RemoveMember)

	api.Get("/products", mw.OptionalAuth, prodH.List)
	api.Get("/products/:id", mw.OptionalAuth, prodH.Get)
	api.Get("/categories/roots", catHierH.GetRoots)
	api.Get("/categories/tree", catHierH.GetCategoryTree)
	api.Get("/categories/search", catHierH.SearchCategories)
	api.Get("/categories/catalog", catHierH.BrowseCatalog)
	api.Get("/categories/intent", catHierH.ResolveCategoryIntent)
	api.Get("/categories/:id/related", catHierH.GetCategoryRelated)

	api.Post("/identity/verify", mw.RequireAuth, identityH.VerifyIdentity)
	api.Get("/identity/status", mw.RequireAuth, identityH.GetMyIdentityStatus)
	api.Post("/identity/callback", memH.NIDPCallback)
	api.Post("/identity/otp/verify", mw.RequireAuth, memH.VerifyNationalIDOTP)
	api.Post("/identity/reconciliation/verify", mw.RequireAuth, memH.VerifyPhoneReconciliation)

	api.Get("/membership/plans", memH.ListPlans)
	api.Get("/entitlements/me", mw.RequireAuth, memH.GetMyEntitlements)
	api.Put("/profile/display-name", mw.RequireAuth, memH.UpdateDisplayName)
	api.Put("/membership/badge-visibility", mw.RequireAuth, memH.SetBadgeVisibility)
	api.Post("/membership/upgrades", mw.RequireAuth, memH.InitiateUpgrade)
	api.Get("/membership/upgrades", mw.RequireAuth, memH.ListMyUpgrades)
	api.Post("/membership/upgrades/:uid/cancel", mw.RequireAuth, memH.CancelUpgrade)

	api.Post("/payments/demo/simulate", mw.RequireAuth, payH.SimulateDemoOutcome)
	api.Post("/payments/webhook/:provider", payH.Webhook)

	ultra := api.Group("/ultra", mw.RequireAuth)
	ultra.Get("/workspaces", ultraH.ListWorkspaces)
	ultra.Post("/workspaces", ultraH.CreateWorkspace)
	ultra.Get("/workspaces/:id/domains", ultraH.ListDomains)
	ultra.Post("/workspaces/:id/domains", ultraH.AddDomain)
	ultra.Post("/workspaces/:id/domains/:domainId/verify", ultraH.VerifyDomain)
	ultra.Post("/workspaces/:id/api-keys", ultraH.CreateAPIKey)
	ultra.Get("/workspaces/:id/api-keys", ultraH.ListAPIKeys)
	ultra.Get("/workspaces/:id/crm", ultraH.ListCRMCustomers)

	admin := api.Group("/admin", mw.RequireAuth, middleware.RequireRole("admin"))
	admin.Get("/membership/plans", mw.RequireAnyPermission("settings", "finance", "seller_upgrades", "buyer_upgrades"), memH.AdminListPlans)
	admin.Put("/membership/plans/:tier", mw.RequireAnyPermission("settings", "finance:manage"), memH.AdminUpdatePlan)
	admin.Put("/membership/entitlements", mw.RequireAnyPermission("settings", "finance:manage"), memH.AdminUpsertEntitlement)
	admin.Get("/membership/upgrades", mw.RequireAnyPermission("seller_upgrades", "buyer_upgrades", "finance"), memH.AdminListUpgrades)
	admin.Get("/membership/identity-sessions", mw.RequireAnyPermission("seller_verification", "trust_safety", "operations"), memH.AdminListIdentitySessions)
	admin.Put("/membership/accounts/:id/status", mw.RequireAnyPermission("sellers", "trust_safety", "operations"), memH.AdminSetAccountStatus)
	admin.Put("/organizations/:id/review", mw.RequireAnyPermission("sellers", "trust_safety"), orgH.AdminReviewOrganization)

	return app, tbAdapter, nidOTPSvc
}

func setupE2EEnv(t *testing.T) *e2eEnv {
	t.Helper()
	baseCfg := loadTestDBConfig(t)
	db, err := database.NewPool(baseCfg)
	if err != nil {
		t.Fatalf("failed to connect to PostgreSQL: %v", err)
	}

	env := &e2eEnv{
		db:             db,
		cfg:            baseCfg,
		nidpSecret:     "e2e-nidp-webhook-hmac-secret-2026",
		telebirrSecret: "e2e-telebirr-hmac-secret-2026",
		smsInbox:       make(map[string]capturedSMS),
		testPhoneBase:  (time.Now().UnixNano() / 1_000_000) % 70_000_000,
	}

	nidpMockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := env.txSeq.Add(1)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"provider_tx_id": fmt.Sprintf("NIDP-TX-%d-%d", time.Now().Unix(), n),
			"status":         "awaiting_provider_otp",
			"redirect_url":   "https://nidp.test.local/consent",
			"message":        "Authoritative NIDP initiation accepted",
		})
	}))

	recordSMS := func(phone, otpCode, purpose string) {
		env.smsMu.Lock()
		defer env.smsMu.Unlock()
		env.smsInbox[phone+"|"+purpose] = capturedSMS{Phone: phone, Code: otpCode, Purpose: purpose}
	}

	unconfCfg := *baseCfg
	unconfCfg.NIDPEnabled = false
	unconfCfg.NIDPEndpoint = ""
	unconfCfg.NIDPClientID = ""
	unconfCfg.NIDPClientSecret = ""
	unconfCfg.NIDPWebhookSecret = ""
	unconfCfg.TelebirrAppKey = ""
	appUnconf, _, _ := buildE2EApp(t, &unconfCfg, db, recordSMS)

	confCfg := *baseCfg
	confCfg.NIDPEnabled = true
	confCfg.NIDPEndpoint = nidpMockServer.URL
	confCfg.NIDPClientID = "huntiq-nidp-test-client"
	confCfg.NIDPClientSecret = "huntiq-nidp-test-secret"
	confCfg.NIDPWebhookSecret = env.nidpSecret
	confCfg.TelebirrAppID = "E2E_TB_APP"
	confCfg.TelebirrAppKey = env.telebirrSecret
	confCfg.TelebirrShortCode = "100200"
	confCfg.TelebirrAPIEndpoint = "https://telebirr.test.local"
	appConf, tbAdapter, nidOTPSvc := buildE2EApp(t, &confCfg, db, recordSMS)

	env.appUnconfigured = appUnconf
	env.appConfigured = appConf
	env.telebirrAdapter = tbAdapter
	env.nidOTPService = nidOTPSvc

	t.Cleanup(func() {
		env.cleanupAll()
		nidpMockServer.Close()
		db.Close()
	})
	return env
}

func (e *e2eEnv) cleanupAll() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	e.trackMu.Lock()
	uids := append([]int(nil), e.createdUserIDs...)
	phones := append([]string(nil), e.createdPhones...)
	pids := append([]int(nil), e.createdProdIDs...)
	e.trackMu.Unlock()

	for _, pid := range pids {
		_, _ = e.db.Exec(ctx, `DELETE FROM products WHERE id = $1`, pid)
	}
	for _, uid := range uids {
		_, _ = e.db.Exec(ctx, `UPDATE organizations SET reviewed_by = NULL WHERE reviewed_by = $1`, uid)
		_, _ = e.db.Exec(ctx, `UPDATE users SET organization_id = NULL WHERE organization_id IN (SELECT organization_id FROM organization_members WHERE user_id = $1 AND org_role = 'owner')`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM organizations WHERE id IN (SELECT organization_id FROM organization_members WHERE user_id = $1 AND org_role = 'owner')`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM organization_members WHERE user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM moderation_cases WHERE reporter_id = $1 OR subject_user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM referral_events WHERE referrer_id = $1 OR referred_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM transactions WHERE user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM products WHERE seller_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM verification_sessions WHERE user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM identity_verifications WHERE user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM payment_orders WHERE user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM audit_logs WHERE actor_user_id = $1 OR target_user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM otp_codes WHERE user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM notifications WHERE user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM user_capabilities WHERE user_id = $1`, uid)
		_, _ = e.db.Exec(ctx, `DELETE FROM users WHERE id = $1`, uid)
	}
	for _, ph := range phones {
		_, _ = e.db.Exec(ctx, `DELETE FROM otp_codes WHERE phone = $1`, ph)
	}
}

func doJSON(t *testing.T, app *fiber.App, method, path string, body any, headers map[string]string) (int, apiEnvelope, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		switch v := body.(type) {
		case []byte:
			reader = bytes.NewReader(v)
		case string:
			reader = strings.NewReader(v)
		default:
			raw, err := json.Marshal(v)
			if err != nil {
				t.Fatalf("json marshal failed: %v", err)
			}
			reader = bytes.NewReader(raw)
		}
	}
	req := httptest.NewRequest(method, path, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("app.Test %s %s failed: %v", method, path, err)
	}
	defer resp.Body.Close()
	rawResp, _ := io.ReadAll(resp.Body)
	var env apiEnvelope
	_ = json.Unmarshal(rawResp, &env)
	return resp.StatusCode, env, rawResp
}

// registerMasterUser runs the real UnifiedRegister -> Normal SMS OTP verify -> UnifiedLogin flow.
func (e *e2eEnv) registerMasterUser(t *testing.T, phone, displayName, password string) (int, string) {
	t.Helper()
	e.trackUser(0, phone)

	rStatus, rEnv, rRaw := doJSON(t, e.appConfigured, "POST", "/api/auth/register", map[string]any{
		"name":         displayName,
		"display_name": displayName,
		"phone":        phone,
		"password":     password,
		"role":         "buyer",
		"buyer_tier":   "premium", // Must be ignored/forced to NORMAL
	}, nil)
	if (rStatus != 201 && rStatus != 200) || !rEnv.Success {
		t.Fatalf("register failed (%d): %s", rStatus, string(rRaw))
	}

	var regID int
	_ = e.db.QueryRow(context.Background(), `SELECT id FROM users WHERE phone = $1`, phone).Scan(&regID)
	if regID > 0 {
		e.trackUser(regID, phone)
	}

	var regResp struct {
		OTPRequired bool   `json:"otp_required"`
		Token       string `json:"token"`
	}
	_ = json.Unmarshal(rEnv.Data, &regResp)

	if regResp.OTPRequired || regResp.Token == "" {
		code, ok := e.lastOTP(phone, "register")
		if !ok || len(code) != 6 {
			// Request register OTP explicitly if registration itself did not emit one
			sSt, sEnv, sRaw := doJSON(t, e.appConfigured, "POST", "/api/auth/otp/send", map[string]any{
				"phone":     phone,
				"purpose":   "register",
				"user_type": "buyer",
			}, nil)
			if sSt != 200 || !sEnv.Success {
				t.Fatalf("sendOTP failed (%d): %s", sSt, string(sRaw))
			}
			code, ok = e.lastOTP(phone, "register")
		}
		if !ok || len(code) != 6 {
			t.Fatalf("expected captured 6-digit Normal SMS OTP for %s, got %q (ok=%v)", phone, code, ok)
		}

		// Confirm plaintext is never stored in otp_codes
		var storedCode, storedHash, storedCat string
		if err := e.db.QueryRow(context.Background(), `SELECT code, COALESCE(code_hash,''), otp_category FROM otp_codes WHERE phone = $1 ORDER BY id DESC LIMIT 1`, phone).Scan(&storedCode, &storedHash, &storedCat); err == nil {
			if storedCode != "[HASHED]" || storedHash == "" || storedCat != "normal_sms" {
				t.Fatalf("expected otp_codes masked='[HASHED]', code_hash non-empty, category='normal_sms'; got code=%q hashLen=%d cat=%q", storedCode, len(storedHash), storedCat)
			}
		}

		// Wrong OTP should fail before real OTP succeeds
		wStatus, _, _ := doJSON(t, e.appConfigured, "POST", "/api/auth/otp/verify", map[string]any{
			"phone":   phone,
			"code":    "000000",
			"purpose": "register",
		}, nil)
		if code != "000000" && wStatus < 400 {
			t.Fatalf("expected invalid OTP 000000 to fail, got status %d", wStatus)
		}

		vStatus, vEnv, vRaw := doJSON(t, e.appConfigured, "POST", "/api/auth/otp/verify", map[string]any{
			"phone":   phone,
			"code":    code,
			"purpose": "register",
		}, nil)
		if vStatus != 200 || !vEnv.Success {
			t.Fatalf("verifyOTP failed (%d): %s", vStatus, string(vRaw))
		}
	}

	token := regResp.Token
	if token == "" {
		lStatus, _, lRaw := doJSON(t, e.appConfigured, "POST", "/api/auth/login", map[string]any{
			"phone":    phone,
			"password": password,
		}, nil)
		if lStatus != 200 {
			t.Fatalf("login failed (%d): %s", lStatus, string(lRaw))
		}
		var loginWrap struct {
			Data struct {
				Token string `json:"token"`
			} `json:"data"`
		}
		_ = json.Unmarshal(lRaw, &loginWrap)
		token = loginWrap.Data.Token
		if token == "" {
			t.Fatalf("missing JWT token in login response: %s", string(lRaw))
		}
	}

	claims, err := security.ParseJWT(token, e.cfg.JWTSecret)
	if err != nil {
		t.Fatalf("failed to parse issued JWT: %v", err)
	}
	e.trackUser(claims.UserID, phone)
	return claims.UserID, token
}

// completeOfficialKYC runs initiated NIDP verification -> signed HMAC callback -> System #2 National ID OTP verify.
func (e *e2eEnv) completeOfficialKYC(t *testing.T, userID int, token, phone, fin, legalName string) string {
	t.Helper()
	st, env, raw := doJSON(t, e.appConfigured, "POST", "/api/identity/verify", map[string]any{
		"fin":             fin,
		"credential_type": "FIN",
		"target_tier":     "gold",
		"consent_given":   true,
	}, map[string]string{"Authorization": "Bearer " + token})
	if st >= 300 || !env.Success {
		t.Fatalf("initiate NIDP verify failed (%d): %s", st, string(raw))
	}
	var initData struct {
		Session struct {
			SessionUID   string `json:"session_uid"`
			RequestNonce string `json:"request_nonce"`
			ProviderTxID string `json:"provider_tx_id"`
			Status       string `json:"status"`
		} `json:"session"`
	}
	if err := json.Unmarshal(env.Data, &initData); err != nil {
		t.Fatalf("parse identity init data: %v", err)
	}

	var nonce string
	_ = e.db.QueryRow(context.Background(), `SELECT COALESCE(payload->>'request_nonce','') FROM verification_sessions WHERE session_kind = 'identity_kyc' AND session_uid = $1`, initData.Session.SessionUID).Scan(&nonce)

	cbBody, _ := json.Marshal(map[string]any{
		"session_uid":      initData.Session.SessionUID,
		"provider_tx_id":   initData.Session.ProviderTxID,
		"nonce":            nonce,
		"status":           "verified",
		"legal_name":       legalName,
		"registered_phone": phone,
	})
	cbSig := "sha256=" + service.ComputeCallbackHMAC(e.nidpSecret, cbBody)
	cbSt, cbEnv, cbRaw := doJSON(t, e.appConfigured, "POST", "/api/identity/callback", cbBody, map[string]string{
		"X-NIDP-Signature": cbSig,
	})
	if cbSt != 200 || !cbEnv.Success {
		t.Fatalf("signed NIDP callback failed (%d): %s", cbSt, string(cbRaw))
	}
	var cbData struct {
		NextStep             string `json:"next_step"`
		NationalIDOTPSession struct {
			SessionUID string `json:"session_uid"`
		} `json:"national_id_otp_session"`
	}
	_ = json.Unmarshal(cbEnv.Data, &cbData)
	if cbData.NextStep != "national_id_otp" {
		t.Fatalf("expected next_step=national_id_otp, got %q (%s)", cbData.NextStep, string(cbRaw))
	}

	nidOTP, ok := e.lastOTP(phone, "nid_national_id_verification")
	if !ok {
		t.Fatalf("expected captured System #2 NID OTP for %s", phone)
	}
	oSt, oEnv, oRaw := doJSON(t, e.appConfigured, "POST", "/api/identity/otp/verify", map[string]any{
		"identity_session_uid": initData.Session.SessionUID,
		"otp_session_uid":      cbData.NationalIDOTPSession.SessionUID,
		"code":                 nidOTP,
	}, map[string]string{"Authorization": "Bearer " + token})
	if oSt != 200 || !oEnv.Success {
		t.Fatalf("NID OTP verify failed (%d): %s", oSt, string(oRaw))
	}
	return initData.Session.SessionUID
}

func (e *e2eEnv) completeUpgradeViaWebhook(t *testing.T, userID int, token, targetTier, payerPhone, idempKey string) {
	t.Helper()
	st, env, raw := doJSON(t, e.appConfigured, "POST", "/api/membership/upgrades", map[string]any{
		"target_tier":     targetTier,
		"provider_code":   "telebirr",
		"duration_days":   30,
		"payer_phone":     payerPhone,
		"idempotency_key": idempKey,
	}, map[string]string{"Authorization": "Bearer " + token})
	if st != 201 || !env.Success {
		t.Fatalf("initiate upgrade to %s failed (%d): %s", targetTier, st, string(raw))
	}
	var upgRes struct {
		Upgrade struct {
			UpgradeUID     string  `json:"upgrade_uid"`
			PaymentOrderID string  `json:"payment_order_id"`
			Amount         float64 `json:"amount"`
		} `json:"upgrade"`
	}
	_ = json.Unmarshal(env.Data, &upgRes)

	tbTxID := fmt.Sprintf("TB-VERIFIED-%d", e.txSeq.Add(1))
	whBody, _ := json.Marshal(map[string]any{
		"out_trade_no": upgRes.Upgrade.PaymentOrderID,
		"trade_no":     tbTxID,
		"trade_status": "COMPLETED",
		"total_amount": upgRes.Upgrade.Amount,
		"msisdn":       payerPhone,
	})
	whSig := e.telebirrAdapter.ComputeHMACSignature(whBody)
	whSt, whEnv, whRaw := doJSON(t, e.appConfigured, "POST", "/api/payments/webhook/telebirr", whBody, map[string]string{
		"X-Signature": whSig,
	})
	if whSt != 200 || !whEnv.Success {
		t.Fatalf("Telebirr HMAC webhook for %s failed (%d): %s", targetTier, whSt, string(whRaw))
	}
	// Verify webhook replay is idempotent (does not error or double-upgrade)
	repSt, repEnv, repRaw := doJSON(t, e.appConfigured, "POST", "/api/payments/webhook/telebirr", whBody, map[string]string{
		"X-Signature": whSig,
	})
	if repSt != 200 || !repEnv.Success {
		t.Fatalf("Telebirr webhook replay for %s failed (%d): %s", targetTier, repSt, string(repRaw))
	}
}

func TestMaster_01_ExistingDatabaseAndSchemaIntegrity(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	var userCount, badDisplay, forgedLegal, badSyncTier, badHashOTP, planCount, entCount int
	if err := env.db.QueryRow(ctx, `SELECT COUNT(*) FROM users`).Scan(&userCount); err != nil {
		t.Fatal(err)
	}
	if userCount < 51 {
		t.Fatalf("expected at least 51 existing accounts preserved, got %d", userCount)
	}
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE COALESCE(display_name,'') = ''`).Scan(&badDisplay)
	if badDisplay != 0 {
		t.Fatalf("expected 0 users with empty display_name, found %d", badDisplay)
	}
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE legal_name IS NOT NULL AND identity_verification_status != 'verified'`).Scan(&forgedLegal)
	if forgedLegal != 0 {
		t.Fatalf("found %d unverified users with non-null legal_name", forgedLegal)
	}
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE membership_tier != tier::text OR membership_tier != buyer_tier::text`).Scan(&badSyncTier)
	if badSyncTier != 0 {
		t.Fatalf("found %d users with unsynchronized tier columns", badSyncTier)
	}
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM otp_codes WHERE LENGTH(code) BETWEEN 4 AND 12 AND code != '[HASHED]'`).Scan(&badHashOTP)
	if badHashOTP != 0 {
		t.Fatalf("found %d otp_codes rows exposing short plaintext OTP", badHashOTP)
	}
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM membership_plans`).Scan(&planCount)
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM membership_entitlements`).Scan(&entCount)
	if planCount != 4 || entCount < 64 {
		t.Fatalf("expected 4 plans and >=64 entitlements, got plans=%d entitlements=%d", planCount, entCount)
	}
}

func TestMaster_02_SimplifiedRegistrationAndDualOTPIsolation(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	// 1. Cross-system OTP isolation checks
	stNID, _, rawNID := doJSON(t, env.appConfigured, "POST", "/api/auth/otp/send", map[string]any{
		"phone":   env.uniquePhone(1),
		"purpose": "national_id_verification",
	}, nil)
	if stNID < 400 {
		t.Fatalf("expected national_id_verification to be rejected on Normal SMS OTP endpoint, got %d (%s)", stNID, string(rawNID))
	}
	stRecon, _, _ := doJSON(t, env.appConfigured, "POST", "/api/auth/otp/send", map[string]any{
		"phone":   env.uniquePhone(1),
		"purpose": "phone_reconciliation_provider",
	}, nil)
	if stRecon < 400 {
		t.Fatalf("expected phone_reconciliation_provider to be rejected on Normal SMS OTP endpoint, got %d", stRecon)
	}
	if _, err := env.nidOTPService.SendProviderBoundOTP(ctx, 1, nil, "register", "nidp_fayda_official", env.uniquePhone(1), "+2519****"); err == nil {
		t.Fatal("expected Normal auth purpose 'register' to be rejected by NationalIDOTPService")
	}

	// 2. Register clean user rejecting national_id / legal_name if supplied
	phone := env.uniquePhone(2)
	env.trackUser(0, phone)
	sSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/auth/otp/send", map[string]any{
		"phone": phone, "purpose": "register", "user_type": "buyer",
	}, nil)
	if sSt != 200 {
		t.Fatalf("sendOTP failed: %d", sSt)
	}
	// Confirm plaintext code NOT stored in otp_codes
	var storedCode, storedHash, storedCat string
	if err := env.db.QueryRow(ctx, `SELECT code, COALESCE(code_hash,''), otp_category FROM otp_codes WHERE phone = $1 ORDER BY id DESC LIMIT 1`, phone).Scan(&storedCode, &storedHash, &storedCat); err != nil {
		t.Fatalf("query otp_codes failed: %v", err)
	}
	if storedCode != "[HASHED]" || storedHash == "" || storedCat != "normal_sms" {
		t.Fatalf("expected otp_codes masked='[HASHED]', non-empty code_hash, category='normal_sms'; got code=%q hashLen=%d cat=%q", storedCode, len(storedHash), storedCat)
	}
	otpCode, ok := env.lastOTP(phone, "register")
	if !ok {
		t.Fatal("missing SMS OTP")
	}
	vSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/auth/otp/verify", map[string]any{
		"phone": phone, "code": otpCode, "purpose": "register",
	}, nil)
	if vSt != 200 {
		t.Fatalf("verifyOTP failed: %d", vSt)
	}

	// Submitting FIN or legal_name on registration MUST be rejected
	rejSt, _, rejRaw := doJSON(t, env.appConfigured, "POST", "/api/auth/register", map[string]any{
		"display_name": "ShouldFail",
		"phone":        phone,
		"password":     "849271",
		"fin":          "123456789012",
		"legal_name":   "Fake Legal",
	}, nil)
	if rejSt < 400 {
		t.Fatalf("expected registration with FIN/legal_name to be rejected, got %d (%s)", rejSt, string(rejRaw))
	}

	// Valid registration ALWAYS starts as NORMAL even if buyer_tier="ultra" was submitted
	uid, token := env.registerMasterUser(t, phone, "Selam Trader", "849271")
	var memTier, displayName, idStatus string
	var legalName *string
	if err := env.db.QueryRow(ctx, `SELECT membership_tier, display_name, legal_name, identity_verification_status FROM users WHERE id = $1`, uid).Scan(&memTier, &displayName, &legalName, &idStatus); err != nil {
		t.Fatal(err)
	}
	if memTier != constants.TierNormal || displayName != "Selam Trader" || legalName != nil || idStatus != "unverified" {
		t.Fatalf("unexpected initial account state: tier=%q dn=%q ln=%v id=%q", memTier, displayName, legalName, idStatus)
	}

	eSt, eEnv, eRaw := doJSON(t, env.appConfigured, "GET", "/api/entitlements/me", nil, map[string]string{
		"Authorization": "Bearer " + token,
	})
	if eSt != 200 || !eEnv.Success {
		t.Fatalf("entitlements fetch failed (%d): %s", eSt, string(eRaw))
	}
	if !strings.Contains(string(eEnv.Data), `"membership_tier":"normal"`) || !strings.Contains(string(eEnv.Data), `"next_progressive_tier":"gold"`) {
		t.Fatalf("unexpected entitlements payload: %s", string(eEnv.Data))
	}
}

func TestMaster_03_OfficialNIDPHonestUnavailableAndSignedFlowAndDisplayVsLegal(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	phone := env.uniquePhone(10)
	uid, token := env.registerMasterUser(t, phone, "Addis Electronics", "849271")

	// 1. Manual full_legal_name rejected on /api/identity/verify
	mSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/identity/verify", map[string]any{
		"fin":             "998877665544",
		"full_legal_name": "Self Declared Legal Name",
		"consent_given":   true,
	}, map[string]string{"Authorization": "Bearer " + token})
	if mSt < 400 {
		t.Fatalf("expected manual full_legal_name on /api/identity/verify to be rejected, got %d", mSt)
	}

	// 2. Unconfigured official NIDP returns honest unavailable (never fake verified!)
	uSt, uEnv, uRaw := doJSON(t, env.appUnconfigured, "POST", "/api/identity/verify", map[string]any{
		"fin":             "998877665544",
		"credential_type": "FIN",
		"target_tier":     "gold",
		"consent_given":   true,
	}, map[string]string{"Authorization": "Bearer " + token})
	if uSt >= 300 || !uEnv.Success {
		t.Fatalf("unconfigured /api/identity/verify unexpected error (%d): %s", uSt, string(uRaw))
	}
	var unconfBody struct {
		ProviderStatus string `json:"provider_status"`
	}
	_ = json.Unmarshal(uRaw, &unconfBody)
	if unconfBody.ProviderStatus != "unavailable" {
		t.Fatalf("expected honest provider_status='unavailable', got %q (%s)", unconfBody.ProviderStatus, string(uRaw))
	}
	var dbLegal *string
	var dbIDStat string
	_ = env.db.QueryRow(ctx, `SELECT legal_name, identity_verification_status FROM users WHERE id = $1`, uid).Scan(&dbLegal, &dbIDStat)
	if dbLegal != nil || dbIDStat == "verified" {
		t.Fatalf("unconfigured NIDP must leave legal_name NULL and status unverified; got legal=%v status=%q", dbLegal, dbIDStat)
	}

	// 3. Configured NIDP + invalid signature rejected
	badCB, _ := json.Marshal(map[string]any{"session_uid": "NID-FAKE", "provider_tx_id": "TX-FAKE", "status": "verified"})
	bSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/identity/callback", badCB, map[string]string{
		"X-NIDP-Signature": "sha256=deadbeef",
	})
	if bSt < 400 {
		t.Fatalf("expected invalid HMAC signature on NIDP callback to be rejected, got %d", bSt)
	}

	// 4. Full valid signed NIDP + System #2 National ID OTP verification
	sessUID := env.completeOfficialKYC(t, uid, token, phone, "112233445566", "Abebe Bikila Kebede")

	// Replay same callback payload must be rejected
	var txID, nonce string
	_ = env.db.QueryRow(ctx, `SELECT COALESCE(payload->>'provider_tx_id',''), COALESCE(payload->>'request_nonce','') FROM verification_sessions WHERE session_kind = 'identity_kyc' AND session_uid = $1`, sessUID).Scan(&txID, &nonce)
	replayBody, _ := json.Marshal(map[string]any{
		"session_uid": sessUID, "provider_tx_id": txID, "nonce": nonce, "status": "verified",
		"legal_name": "Tampered Replay", "registered_phone": phone,
	})
	repSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/identity/callback", replayBody, map[string]string{
		"X-NIDP-Signature": "sha256=" + service.ComputeCallbackHMAC(env.nidpSecret, replayBody),
	})
	if repSt < 400 {
		t.Fatalf("expected replay callback on already verified session to fail, got %d", repSt)
	}

	// 5. Display name vs verified legal name separation
	var dn string
	var ln string
	_ = env.db.QueryRow(ctx, `SELECT display_name, legal_name FROM users WHERE id = $1`, uid).Scan(&dn, &ln)
	if dn != "Addis Electronics" || ln != "Abebe Bikila Kebede" {
		t.Fatalf("expected display_name='Addis Electronics' preserved & legal_name='Abebe Bikila Kebede'; got dn=%q ln=%q", dn, ln)
	}
	// Editing display_name works while legal_name remains untouched
	dSt, _, dRaw := doJSON(t, env.appConfigured, "PUT", "/api/profile/display-name", map[string]any{
		"display_name": "Abyssinia Hub",
	}, map[string]string{"Authorization": "Bearer " + token})
	if dSt != 200 {
		t.Fatalf("update display_name failed (%d): %s", dSt, string(dRaw))
	}
	// Attempting to mutate legal_name rejected 403
	forgedSt, _, _ := doJSON(t, env.appConfigured, "PUT", "/api/profile/display-name", map[string]any{
		"display_name": "X", "legal_name": "Forged Name",
	}, map[string]string{"Authorization": "Bearer " + token})
	if forgedSt != 403 {
		t.Fatalf("expected 403 rejecting legal_name edit, got %d", forgedSt)
	}
	_ = env.db.QueryRow(ctx, `SELECT display_name, legal_name FROM users WHERE id = $1`, uid).Scan(&dn, &ln)
	if dn != "Abyssinia Hub" || ln != "Abebe Bikila Kebede" {
		t.Fatalf("legal_name was corrupted or display_name did not update: dn=%q ln=%q", dn, ln)
	}
}

func TestMaster_04_PhoneReconciliationAndDuplicateConflict(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	oldPhone := env.uniquePhone(20)
	newFreePhone := env.uniquePhone(21)
	uidB, tokenB := env.registerMasterUser(t, oldPhone, "Reconcile User", "849271")
	env.trackUser(0, newFreePhone)

	// Start NIDP verification for User B
	iSt, iEnv, _ := doJSON(t, env.appConfigured, "POST", "/api/identity/verify", map[string]any{
		"fin": "223344556677", "credential_type": "FIN", "target_tier": "gold", "consent_given": true,
	}, map[string]string{"Authorization": "Bearer " + tokenB})
	if iSt >= 300 {
		t.Fatalf("init NIDP failed: %d", iSt)
	}
	var initData struct {
		Session struct {
			SessionUID   string `json:"session_uid"`
			ProviderTxID string `json:"provider_tx_id"`
		} `json:"session"`
	}
	_ = json.Unmarshal(iEnv.Data, &initData)

	var nonce string
	_ = env.db.QueryRow(ctx, `SELECT COALESCE(payload->>'request_nonce','') FROM verification_sessions WHERE session_kind = 'identity_kyc' AND session_uid = $1`, initData.Session.SessionUID).Scan(&nonce)

	cbBody, _ := json.Marshal(map[string]any{
		"session_uid":      initData.Session.SessionUID,
		"provider_tx_id":   initData.Session.ProviderTxID,
		"nonce":            nonce,
		"status":           "verified",
		"legal_name":       "Tigist Alemu Tesfaye",
		"registered_phone": newFreePhone, // Different phone triggers dual-OTP reconciliation!
	})
	cbSt, cbEnv, cbRaw := doJSON(t, env.appConfigured, "POST", "/api/identity/callback", cbBody, map[string]string{
		"X-NIDP-Signature": "sha256=" + service.ComputeCallbackHMAC(env.nidpSecret, cbBody),
	})
	if cbSt != 200 || !cbEnv.Success {
		t.Fatalf("callback failed (%d): %s", cbSt, string(cbRaw))
	}
	var cbData struct {
		NextStep              string `json:"next_step"`
		ReconciliationSession struct {
			ReconciliationUID string `json:"reconciliation_uid"`
		} `json:"reconciliation_session"`
		NationalIDOTPSession struct {
			SessionUID string `json:"session_uid"`
		} `json:"national_id_otp_session"`
	}
	_ = json.Unmarshal(cbEnv.Data, &cbData)
	if cbData.NextStep != "phone_reconciliation" {
		t.Fatalf("expected next_step='phone_reconciliation', got %q", cbData.NextStep)
	}

	oldCode, ok1 := env.lastOTP(oldPhone, "phone_change")
	provCode, ok2 := env.lastOTP(newFreePhone, "nid_phone_reconciliation_provider")
	if !ok1 || !ok2 {
		t.Fatalf("expected BOTH dual OTPs captured (old=%v, prov=%v)", ok1, ok2)
	}

	// Step A: Verify ONLY old phone OTP -> phone must NOT switch yet
	p1St, _, _ := doJSON(t, env.appConfigured, "POST", "/api/identity/reconciliation/verify", map[string]any{
		"reconciliation_uid": cbData.ReconciliationSession.ReconciliationUID,
		"old_phone_otp":      oldCode,
	}, map[string]string{"Authorization": "Bearer " + tokenB})
	if p1St != 200 {
		t.Fatalf("old phone reconciliation proof failed: %d", p1St)
	}
	var phoneMid string
	_ = env.db.QueryRow(ctx, `SELECT phone FROM users WHERE id = $1`, uidB).Scan(&phoneMid)
	if phoneMid != oldPhone {
		t.Fatalf("phone should NOT update before second proof; got %q", phoneMid)
	}

	// Step B: Verify provider phone OTP -> completes reconciliation atomically
	p2St, _, p2Raw := doJSON(t, env.appConfigured, "POST", "/api/identity/reconciliation/verify", map[string]any{
		"reconciliation_uid": cbData.ReconciliationSession.ReconciliationUID,
		"provider_otp":       provCode,
		"otp_session_uid":    cbData.NationalIDOTPSession.SessionUID,
	}, map[string]string{"Authorization": "Bearer " + tokenB})
	if p2St != 200 {
		t.Fatalf("provider phone reconciliation proof failed (%d): %s", p2St, string(p2Raw))
	}
	var phoneAfter, dnAfter, lnAfter string
	_ = env.db.QueryRow(ctx, `SELECT phone, display_name, legal_name FROM users WHERE id = $1`, uidB).Scan(&phoneAfter, &dnAfter, &lnAfter)
	if phoneAfter != newFreePhone || dnAfter != "Reconcile User" || lnAfter != "Tigist Alemu Tesfaye" {
		t.Fatalf("post-reconciliation state mismatch: phone=%q dn=%q ln=%q", phoneAfter, dnAfter, lnAfter)
	}

	var histCount int
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE domain = 'phone_change' AND target_user_id = $1 AND details->>'old_phone' = $2 AND details->>'new_phone' = $3`, uidB, oldPhone, newFreePhone).Scan(&histCount)
	if histCount != 1 {
		t.Fatalf("expected 1 phone_change audit entry, got %d", histCount)
	}

	// Duplicate conflict scenario: User C already owns Phone C; User D attempts to reconcile to Phone C -> 409 CONFLICT
	phoneC := env.uniquePhone(22)
	_, _ = env.registerMasterUser(t, phoneC, "Existing Owner C", "849271")
	phoneD := env.uniquePhone(23)
	uidD, tokenD := env.registerMasterUser(t, phoneD, "User D", "849271")

	_, iDEnv, _ := doJSON(t, env.appConfigured, "POST", "/api/identity/verify", map[string]any{
		"fin": "334455667788", "credential_type": "FIN", "target_tier": "gold", "consent_given": true,
	}, map[string]string{"Authorization": "Bearer " + tokenD})
	var initD struct {
		Session struct {
			SessionUID   string `json:"session_uid"`
			ProviderTxID string `json:"provider_tx_id"`
		} `json:"session"`
	}
	_ = json.Unmarshal(iDEnv.Data, &initD)
	var nonceD string
	_ = env.db.QueryRow(ctx, `SELECT COALESCE(payload->>'request_nonce','') FROM verification_sessions WHERE session_kind = 'identity_kyc' AND session_uid = $1`, initD.Session.SessionUID).Scan(&nonceD)

	cbDBody, _ := json.Marshal(map[string]any{
		"session_uid": initD.Session.SessionUID, "provider_tx_id": initD.Session.ProviderTxID, "nonce": nonceD,
		"status": "verified", "legal_name": "Dawit Bekele", "registered_phone": phoneC,
	})
	_, cbDEnv, _ := doJSON(t, env.appConfigured, "POST", "/api/identity/callback", cbDBody, map[string]string{
		"X-NIDP-Signature": "sha256=" + service.ComputeCallbackHMAC(env.nidpSecret, cbDBody),
	})
	var cbD struct {
		ReconciliationSession struct {
			ReconciliationUID string `json:"reconciliation_uid"`
		} `json:"reconciliation_session"`
		NationalIDOTPSession struct {
			SessionUID string `json:"session_uid"`
		} `json:"national_id_otp_session"`
	}
	_ = json.Unmarshal(cbDEnv.Data, &cbD)

	oldCodeD, _ := env.lastOTP(phoneD, "phone_change")
	provCodeC, _ := env.lastOTP(phoneC, "nid_phone_reconciliation_provider")
	cSt, _, cRaw := doJSON(t, env.appConfigured, "POST", "/api/identity/reconciliation/verify", map[string]any{
		"reconciliation_uid": cbD.ReconciliationSession.ReconciliationUID,
		"old_phone_otp":      oldCodeD,
		"provider_otp":       provCodeC,
		"otp_session_uid":    cbD.NationalIDOTPSession.SessionUID,
	}, map[string]string{"Authorization": "Bearer " + tokenD})
	if cSt != 409 {
		t.Fatalf("expected 409 Conflict when reconciling into phone already owned by another HUNTIQ account, got %d (%s)", cSt, string(cRaw))
	}
	var phoneDAfter string
	_ = env.db.QueryRow(ctx, `SELECT phone FROM users WHERE id = $1`, uidD).Scan(&phoneDAfter)
	if phoneDAfter != phoneD {
		t.Fatalf("User D phone must remain %q after conflict rejection, got %q", phoneD, phoneDAfter)
	}
}

func TestMaster_05_ProgressiveHierarchyIdempotencyLockWebhooksAndDemoGone(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	phone := env.uniquePhone(30)
	uid, token := env.registerMasterUser(t, phone, "Tier Climber", "849271")
	authHdr := map[string]string{"Authorization": "Bearer " + token}

	// 1. Deprecated demo simulator must return 410 Gone
	simSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/payments/demo/simulate", map[string]any{"order_id": "ANY", "action": "success"}, authHdr)
	if simSt != 410 {
		t.Fatalf("expected 410 Gone for /api/payments/demo/simulate, got %d", simSt)
	}

	// 2. Skip NORMAL -> PREMIUM & NORMAL -> ULTRA rejected
	skip1, _, _ := doJSON(t, env.appConfigured, "POST", "/api/membership/upgrades", map[string]any{"target_tier": "premium", "provider_code": "telebirr"}, authHdr)
	skip2, _, _ := doJSON(t, env.appConfigured, "POST", "/api/membership/upgrades", map[string]any{"target_tier": "ultra", "provider_code": "telebirr"}, authHdr)
	if skip1 < 400 || skip2 < 400 {
		t.Fatalf("expected tier skips from NORMAL to fail cleanly; got %d and %d", skip1, skip2)
	}

	// 3. NORMAL -> GOLD requires National ID first
	noKYC, _, noKYCRaw := doJSON(t, env.appConfigured, "POST", "/api/membership/upgrades", map[string]any{"target_tier": "gold", "provider_code": "telebirr"}, authHdr)
	if (noKYC != 400 && noKYC != 403) || !strings.Contains(string(noKYCRaw), "NATIONAL_ID_REQUIRED") {
		t.Fatalf("expected KYC NATIONAL_ID_REQUIRED rejection before NORMAL->GOLD, got %d (%s)", noKYC, string(noKYCRaw))
	}

	// 4. Complete official KYC via signed callback + NID OTP
	env.completeOfficialKYC(t, uid, token, phone, "445566778899", "Mekdes Solomon Haile")

	// 5. Initiate GOLD idempotently & verify active lock on different key
	u1St, u1Env, u1Raw := doJSON(t, env.appConfigured, "POST", "/api/membership/upgrades", map[string]any{
		"target_tier": "gold", "provider_code": "telebirr", "duration_days": 30, "payer_phone": phone, "idempotency_key": "IDEMP-GOLD-1",
	}, authHdr)
	if u1St != 201 {
		t.Fatalf("initiate gold failed (%d): %s", u1St, string(u1Raw))
	}
	var u1Data struct {
		Upgrade struct {
			UpgradeUID     string  `json:"upgrade_uid"`
			PaymentOrderID string  `json:"payment_order_id"`
			Amount         float64 `json:"amount"`
		} `json:"upgrade"`
	}
	_ = json.Unmarshal(u1Env.Data, &u1Data)

	// Same idempotency key returns same upgrade cleanly
	u2St, u2Env, _ := doJSON(t, env.appConfigured, "POST", "/api/membership/upgrades", map[string]any{
		"target_tier": "gold", "provider_code": "telebirr", "duration_days": 30, "payer_phone": phone, "idempotency_key": "IDEMP-GOLD-1",
	}, authHdr)
	if u2St != 201 || !strings.Contains(string(u2Env.Data), u1Data.Upgrade.UpgradeUID) {
		t.Fatalf("expected idempotent replay returning %s, got %d (%s)", u1Data.Upgrade.UpgradeUID, u2St, string(u2Env.Data))
	}

	// Different idempotency key while in-flight triggers 409 lock
	u3St, _, _ := doJSON(t, env.appConfigured, "POST", "/api/membership/upgrades", map[string]any{
		"target_tier": "gold", "provider_code": "telebirr", "duration_days": 30, "payer_phone": phone, "idempotency_key": "IDEMP-GOLD-2",
	}, authHdr)
	if u3St != 409 {
		t.Fatalf("expected 409 active upgrade lock on duplicate in-flight GOLD upgrade, got %d", u3St)
	}

	// 6. Tampered payment webhook fails & keeps tier NORMAL
	badPayBody, _ := json.Marshal(map[string]any{"out_trade_no": u1Data.Upgrade.PaymentOrderID, "trade_status": "COMPLETED", "total_amount": u1Data.Upgrade.Amount})
	badWSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/payments/webhook/telebirr", badPayBody, map[string]string{"X-Signature": "deadbeef"})
	if badWSt < 400 {
		t.Fatalf("expected forged Telebirr webhook to fail, got %d", badWSt)
	}

	// Failed payment webhook leaves tier NORMAL and marks transaction failed
	failPayBody, _ := json.Marshal(map[string]any{"out_trade_no": u1Data.Upgrade.PaymentOrderID, "trade_status": "FAILED", "total_amount": u1Data.Upgrade.Amount})
	failSig := env.telebirrAdapter.ComputeHMACSignature(failPayBody)
	_, _, _ = doJSON(t, env.appConfigured, "POST", "/api/payments/webhook/telebirr", failPayBody, map[string]string{"X-Signature": failSig})

	var midTier, failedState string
	_ = env.db.QueryRow(ctx, `SELECT membership_tier FROM users WHERE id = $1`, uid).Scan(&midTier)
	_ = env.db.QueryRow(ctx, `SELECT status FROM transactions WHERE tx_scope = 'upgrade' AND tx_uid = $1`, u1Data.Upgrade.UpgradeUID).Scan(&failedState)
	if midTier != "normal" || failedState != "failed" {
		t.Fatalf("expected tier='normal' and tx='failed' after failed webhook, got tier=%q state=%q", midTier, failedState)
	}

	// 7. Complete genuine NORMAL -> GOLD -> PREMIUM -> ULTRA (and verify webhook replay idempotency)
	env.completeUpgradeViaWebhook(t, uid, token, "gold", phone, "IDEMP-GOLD-OK")
	// Skip GOLD -> ULTRA must fail
	skipGU, _, _ := doJSON(t, env.appConfigured, "POST", "/api/membership/upgrades", map[string]any{"target_tier": "ultra", "provider_code": "telebirr"}, authHdr)
	if skipGU < 400 {
		t.Fatalf("expected GOLD -> ULTRA skip to be rejected, got %d", skipGU)
	}
	env.completeUpgradeViaWebhook(t, uid, token, "premium", phone, "IDEMP-PREM-OK")
	env.completeUpgradeViaWebhook(t, uid, token, "ultra", phone, "IDEMP-ULTRA-OK")

	var fMem, fTier, fBuyer string
	_ = env.db.QueryRow(ctx, `SELECT membership_tier, tier::text, buyer_tier::text FROM users WHERE id = $1`, uid).Scan(&fMem, &fTier, &fBuyer)
	if fMem != "ultra" || fTier != "ultra" || fBuyer != "ultra" {
		t.Fatalf("expected unified ultra tier across all columns, got mem=%q tier=%q buyer=%q", fMem, fTier, fBuyer)
	}
	_, entEnv, _ := doJSON(t, env.appConfigured, "GET", "/api/entitlements/me", nil, authHdr)
	if !strings.Contains(string(entEnv.Data), `"membership_tier":"ultra"`) || !strings.Contains(string(entEnv.Data), `"ultra_workspace_enabled":true`) {
		t.Fatalf("expected ultra entitlements active, got %s", string(entEnv.Data))
	}
}

func TestMaster_06_BadgeVisibilityToggleWithoutPrivilegeLoss(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	// Normal user cannot hide badge (not paid)
	pNorm := env.uniquePhone(40)
	_, normTok := env.registerMasterUser(t, pNorm, "Norm User", "849271")
	bNormSt, _, _ := doJSON(t, env.appConfigured, "PUT", "/api/membership/badge-visibility", map[string]any{"show_membership_badge": false}, map[string]string{"Authorization": "Bearer " + normTok})
	if bNormSt != 403 {
		t.Fatalf("expected 403 for NORMAL user badge hide, got %d", bNormSt)
	}

	// Climb a user cleanly to GOLD & insert an approved product
	pGold := env.uniquePhone(41)
	uidG, tokG := env.registerMasterUser(t, pGold, "Badge Tester", "849271")
	env.completeOfficialKYC(t, uidG, tokG, pGold, "556677889900", "Dawit Mengistu")
	env.completeUpgradeViaWebhook(t, uidG, tokG, "gold", pGold, "IDEMP-BADGE-GOLD")

	var catID, locID int
	if err := env.db.QueryRow(ctx, `SELECT id FROM categories LIMIT 1`).Scan(&catID); err != nil {
		t.Skip("no seeded category available")
	}
	if err := env.db.QueryRow(ctx, `SELECT id FROM locations LIMIT 1`).Scan(&locID); err != nil {
		t.Skip("no seeded location available")
	}
	var prodID int
	err := env.db.QueryRow(ctx, `
		INSERT INTO products (seller_id, category_id, location_id, title, description, price, status, condition, fee_paid, listing_type, seller_tier_snapshot, access_tier, expires_at)
		VALUES ($1, $2, $3, 'E2E Badge Visibility Test Item', 'Verification listing', 1500, 'approved', 'good', TRUE, 'sale', 'gold', NULL, NOW() + INTERVAL '14 days')
		RETURNING id`, uidG, catID, locID).Scan(&prodID)
	if err != nil {
		t.Fatalf("insert test product failed: %v", err)
	}
	env.trackProduct(prodID)

	// Public listing shows "gold" when visible
	p1St, p1Env, _ := doJSON(t, env.appConfigured, "GET", fmt.Sprintf("/api/products/%d", prodID), nil, nil)
	if p1St != 200 || !strings.Contains(string(p1Env.Data), `"seller_tier":"gold"`) {
		t.Fatalf("expected public product seller_tier='gold' while badge shown, got %d (%s)", p1St, string(p1Env.Data))
	}

	// Hide public badge
	togSt, _, togRaw := doJSON(t, env.appConfigured, "PUT", "/api/membership/badge-visibility", map[string]any{"show_membership_badge": false}, map[string]string{"Authorization": "Bearer " + tokG})
	if togSt != 200 {
		t.Fatalf("toggle badge visibility failed (%d): %s", togSt, string(togRaw))
	}

	// Public product now returns seller_tier="normal" while /api/entitlements/me STILL grants GOLD
	p2St, p2Env, _ := doJSON(t, env.appConfigured, "GET", fmt.Sprintf("/api/products/%d", prodID), nil, nil)
	if p2St != 200 || !strings.Contains(string(p2Env.Data), `"seller_tier":"normal"`) {
		t.Fatalf("expected public product seller_tier='normal' when badge hidden, got %d (%s)", p2St, string(p2Env.Data))
	}
	_, gEnt, _ := doJSON(t, env.appConfigured, "GET", "/api/entitlements/me", nil, map[string]string{"Authorization": "Bearer " + tokG})
	if !strings.Contains(string(gEnt.Data), `"membership_tier":"gold"`) || !strings.Contains(string(gEnt.Data), `"can_view_orders":true`) {
		t.Fatalf("expected GOLD entitlements preserved when badge hidden, got %s", string(gEnt.Data))
	}
}

func TestMaster_07_UltraTenantIsolationDNSAndSecretOnceAPIKeys(t *testing.T) {
	env := setupE2EEnv(t)

	// Non-ULTRA user cannot create workspace
	pNorm := env.uniquePhone(50)
	_, normTok := env.registerMasterUser(t, pNorm, "NonUltra", "849271")
	dSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/ultra/workspaces", map[string]any{"name": "Blocked Corp"}, map[string]string{"Authorization": "Bearer " + normTok})
	if dSt != 403 {
		t.Fatalf("expected 403 for non-ULTRA workspace creation, got %d", dSt)
	}

	// ULTRA owner creates workspace, domain, secret-once API key
	pU := env.uniquePhone(51)
	uidU, tokU := env.registerMasterUser(t, pU, "Ultra Corp Owner", "849271")
	env.completeOfficialKYC(t, uidU, tokU, pU, "667788990011", "Tadesse Girma")
	env.completeUpgradeViaWebhook(t, uidU, tokU, "gold", pU, "U-GOLD")
	env.completeUpgradeViaWebhook(t, uidU, tokU, "premium", pU, "U-PREM")
	env.completeUpgradeViaWebhook(t, uidU, tokU, "ultra", pU, "U-ULTRA")

	hdrU := map[string]string{"Authorization": "Bearer " + tokU}
	wSt, wEnv, wRaw := doJSON(t, env.appConfigured, "POST", "/api/ultra/workspaces", map[string]any{"name": "Ethiopia Enterprise"}, hdrU)
	if wSt != 201 {
		t.Fatalf("create ULTRA workspace failed (%d): %s", wSt, string(wRaw))
	}
	var ws struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(wEnv.Data, &ws)

	// Non-member (even if another user) blocked 403 from owner workspace
	isoSt, _, _ := doJSON(t, env.appConfigured, "GET", fmt.Sprintf("/api/ultra/workspaces/%d/crm", ws.ID), nil, map[string]string{"Authorization": "Bearer " + normTok})
	if isoSt != 403 {
		t.Fatalf("expected 403 tenant isolation for unrelated user, got %d", isoSt)
	}

	// Custom domain DNS check returns honest DNS_PENDING
	domSt, domEnv, domRaw := doJSON(t, env.appConfigured, "POST", fmt.Sprintf("/api/ultra/workspaces/%d/domains", ws.ID), map[string]any{"domain": "shop.nonexistent-huntiq-e2e.invalid"}, hdrU)
	if domSt != 201 {
		t.Fatalf("add custom domain failed (%d): %s", domSt, string(domRaw))
	}
	var domObj struct {
		ID int `json:"id"`
	}
	_ = json.Unmarshal(domEnv.Data, &domObj)

	verSt, verEnv, _ := doJSON(t, env.appConfigured, "POST", fmt.Sprintf("/api/ultra/workspaces/%d/domains/%d/verify", ws.ID, domObj.ID), nil, hdrU)
	if verSt != 200 || !strings.Contains(string(verEnv.Data), `"DNS_PENDING"`) {
		t.Fatalf("expected honest DNS_PENDING for non-resolvable domain, got %d (%s)", verSt, string(verEnv.Data))
	}

	// Secret-once API key creation vs list redaction
	kSt, kEnv, _ := doJSON(t, env.appConfigured, "POST", fmt.Sprintf("/api/ultra/workspaces/%d/api-keys", ws.ID), map[string]any{"name": "ERP Key", "scopes": []string{"products:read"}}, hdrU)
	if kSt != 201 || !strings.Contains(string(kEnv.Data), `"hq_live_`) {
		t.Fatalf("expected secret plain_key on creation, got %d (%s)", kSt, string(kEnv.Data))
	}
	var createdKey struct {
		PlainKey string `json:"plain_key"`
	}
	_ = json.Unmarshal(kEnv.Data, &createdKey)

	klSt, klEnv, _ := doJSON(t, env.appConfigured, "GET", fmt.Sprintf("/api/ultra/workspaces/%d/api-keys", ws.ID), nil, hdrU)
	if klSt != 200 || strings.Contains(string(klEnv.Data), createdKey.PlainKey) {
		t.Fatalf("API key secret must NOT be returned on subsequent list calls; got %d (%s)", klSt, string(klEnv.Data))
	}
}

func TestMaster_08_AdminDynamicPlansEntitlementsAndSuspend(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	// Insert temporary platform_owner test admin row + issue admin JWT; cleanup restores DB!
	admPhone := env.uniquePhone(60)
	pwHash, _ := bcrypt.GenerateFromPassword([]byte("AdminTest#2026"), bcrypt.MinCost)
	var adminID int
	admRefCode := fmt.Sprintf("E2EA%06d", time.Now().UnixNano()%1_000_000)
	err := env.db.QueryRow(ctx, `
		INSERT INTO users (name, display_name, phone, password_hash, referral_code, role, admin_role, membership_tier, tier, buyer_tier, otp_verified, phone_verified_at, is_active)
		VALUES ('E2E Admin', 'E2E Admin', $1, $2, $3, 'admin', 'platform_owner', 'normal', 'normal', 'normal', TRUE, NOW(), TRUE)
		RETURNING id`, admPhone, string(pwHash), admRefCode).Scan(&adminID)
	if err != nil {
		t.Fatalf("create temporary test admin failed: %v", err)
	}
	env.trackUser(adminID, admPhone)

	adminToken, err := security.GenerateAdminJWT(adminID, models.RolePlatformOwner, adminID, "e2e-admin-sess", env.cfg.JWTSecret)
	if err != nil {
		t.Fatalf("GenerateAdminJWT failed: %v", err)
	}
	admHdr := map[string]string{"Authorization": "Bearer " + adminToken}

	// Capture baseline gold.max_images so we restore it cleanly
	var origMaxImg int
	_ = env.db.QueryRow(ctx, `SELECT int_value FROM membership_entitlements WHERE tier_code = 'gold' AND feature_key = 'max_images'`).Scan(&origMaxImg)
	defer func() {
		_, _ = env.db.Exec(context.Background(), `UPDATE membership_entitlements SET int_value = $1 WHERE tier_code = 'gold' AND feature_key = 'max_images'`, origMaxImg)
	}()

	// Admin updates gold.max_images -> DB-driven /api/entitlements/me updates immediately
	newVal := origMaxImg + 2
	upSt, _, upRaw := doJSON(t, env.appConfigured, "PUT", "/api/admin/membership/entitlements", map[string]any{
		"tier_code":   "gold",
		"feature_key": "max_images",
		"int_value":   newVal,
	}, admHdr)
	if upSt != 200 {
		t.Fatalf("admin upsert entitlement failed (%d): %s", upSt, string(upRaw))
	}

	pTarget := env.uniquePhone(61)
	uidT, tokT := env.registerMasterUser(t, pTarget, "Target Member", "849271")
	env.completeOfficialKYC(t, uidT, tokT, pTarget, "778899001122", "Selamawit Bekele")
	env.completeUpgradeViaWebhook(t, uidT, tokT, "gold", pTarget, "IDEMP-ADM-GOLD")

	_, entEnv, _ := doJSON(t, env.appConfigured, "GET", "/api/entitlements/me", nil, map[string]string{"Authorization": "Bearer " + tokT})
	if !strings.Contains(string(entEnv.Data), fmt.Sprintf(`"max_images":%d`, newVal)) {
		t.Fatalf("expected updated DB entitlement max_images=%d in /api/entitlements/me, got %s", newVal, string(entEnv.Data))
	}

	// Admin suspends user -> authenticated request rejected, then restore
	susSt, _, susRaw := doJSON(t, env.appConfigured, "PUT", fmt.Sprintf("/api/admin/membership/accounts/%d/status", uidT), map[string]any{
		"is_active": false, "reason": "E2E compliance check",
	}, admHdr)
	if susSt != 200 {
		t.Fatalf("suspend failed (%d): %s", susSt, string(susRaw))
	}
	blkSt, _, _ := doJSON(t, env.appConfigured, "GET", "/api/entitlements/me", nil, map[string]string{"Authorization": "Bearer " + tokT})
	if blkSt < 400 {
		t.Fatalf("expected suspended user request to be denied, got %d", blkSt)
	}
	resSt, _, _ := doJSON(t, env.appConfigured, "PUT", fmt.Sprintf("/api/admin/membership/accounts/%d/status", uidT), map[string]any{
		"is_active": true, "reason": "Restored after E2E check",
	}, admHdr)
	if resSt != 200 {
		t.Fatalf("restore failed: %d", resSt)
	}
}

func TestMaster_09_MasterAccountNoSplitAndMultiStaffOrganization(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	// 1. Single master account deduplication: buyer signup phone cannot create a duplicate seller account
	phoneOwner := env.uniquePhone(71)
	uidOwner, tokOwner := env.registerMasterUser(t, phoneOwner, "Abyssinia Tools Plc", "849271")

	dupSt, _, dupRaw := doJSON(t, env.appConfigured, "POST", "/api/auth/register", map[string]any{
		"name":         "Duplicate Split Try",
		"display_name": "Duplicate Split Try",
		"phone":        phoneOwner,
		"password":     "849271",
		"role":         "seller",
	}, nil)
	if dupSt < 400 {
		t.Fatalf("expected duplicate seller register on same phone to fail, got %d: %s", dupSt, string(dupRaw))
	}

	legDupSt, _, legDupRaw := doJSON(t, env.appConfigured, "POST", "/api/seller/register", map[string]any{
		"name":         "Legacy Duplicate Split Try",
		"display_name": "Legacy Duplicate Split Try",
		"phone":        phoneOwner,
		"password":     "849271",
	}, nil)
	if legDupSt < 400 {
		t.Fatalf("expected legacy /api/seller/register duplicate phone to fail, got %d: %s", legDupSt, string(legDupRaw))
	}

	// Single master account works on legacy /api/seller/login seamlessly via active capability
	legLoginSt, legLoginEnv, legLoginRaw := doJSON(t, env.appConfigured, "POST", "/api/seller/login", map[string]any{
		"phone":    phoneOwner,
		"password": "849271",
	}, nil)
	if legLoginSt != 200 || !legLoginEnv.Success {
		t.Fatalf("expected master account to sign in cleanly on legacy /seller/login, got %d: %s", legLoginSt, string(legLoginRaw))
	}

	// Verify /api/auth/me reports INDIVIDUAL entity classification initially
	meSt, meEnv, meRaw := doJSON(t, env.appConfigured, "GET", "/api/auth/me", nil, map[string]string{"Authorization": "Bearer " + tokOwner})
	if meSt != 200 || !strings.Contains(string(meEnv.Data), `"account_entity_type":"INDIVIDUAL"`) {
		t.Fatalf("expected /auth/me account_entity_type=INDIVIDUAL, got %d: %s", meSt, string(meRaw))
	}

	// 2. Register COMPANY organization & test multi-staff access
	hdrOwner := map[string]string{"Authorization": "Bearer " + tokOwner}
	orgSt, orgEnv, orgRaw := doJSON(t, env.appConfigured, "POST", "/api/organizations", map[string]any{
		"name":                "Abyssinia Industrial Tools PLC",
		"entity_type":         "COMPANY",
		"registration_number": "ET-AA-998811",
		"tin_number":          "0044556677",
	}, hdrOwner)
	if orgSt != 200 || !orgEnv.Success {
		t.Fatalf("register organization failed (%d): %s", orgSt, string(orgRaw))
	}
	var orgResp struct {
		Organization struct {
			ID int `json:"id"`
		} `json:"organization"`
	}
	_ = json.Unmarshal(orgEnv.Data, &orgResp)

	// Staff invitation must fail before organization verification
	phoneStaff := env.uniquePhone(72)
	uidStaff, _ := env.registerMasterUser(t, phoneStaff, "Meron Tadesse", "739152")
	preInviteSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/organizations/me/members", map[string]any{
		"phone":    phoneStaff,
		"org_role": "publisher",
	}, hdrOwner)
	if preInviteSt < 400 {
		t.Fatalf("expected unverified organization to reject staff invites, got %d", preInviteSt)
	}

	// Admin verifies organization
	admPhone := env.uniquePhone(73)
	pwHash, _ := bcrypt.GenerateFromPassword([]byte("AdminOrg#2026"), bcrypt.MinCost)
	var adminID int
	admRef := fmt.Sprintf("E2EO%06d", time.Now().UnixNano()%1_000_000)
	if err := env.db.QueryRow(ctx, `
		INSERT INTO users (name, display_name, phone, password_hash, referral_code, role, admin_role, membership_tier, tier, buyer_tier, otp_verified, phone_verified_at, is_active)
		VALUES ('Org Reviewer', 'Org Reviewer', $1, $2, $3, 'admin', 'platform_owner', 'normal', 'normal', 'normal', TRUE, NOW(), TRUE)
		RETURNING id`, admPhone, string(pwHash), admRef).Scan(&adminID); err != nil {
		t.Fatalf("create org reviewer admin failed: %v", err)
	}
	env.trackUser(adminID, admPhone)
	admTok, _ := security.GenerateAdminJWT(adminID, models.RolePlatformOwner, adminID, "e2e-org-adm", env.cfg.JWTSecret)
	revSt, _, revRaw := doJSON(t, env.appConfigured, "PUT", fmt.Sprintf("/api/admin/organizations/%d/review", orgResp.Organization.ID), map[string]any{
		"approved": true,
		"notes":    "Verified Ethiopian business registration and TIN",
	}, map[string]string{"Authorization": "Bearer " + admTok})
	if revSt != 200 {
		t.Fatalf("admin verify organization failed (%d): %s", revSt, string(revRaw))
	}

	// Verified org owner invites staff -> list -> update role -> protect sole owner -> remove staff
	addSt, _, addRaw := doJSON(t, env.appConfigured, "POST", "/api/organizations/me/members", map[string]any{
		"phone":    phoneStaff,
		"org_role": "publisher",
	}, hdrOwner)
	if addSt != 200 {
		t.Fatalf("add staff member failed (%d): %s", addSt, string(addRaw))
	}

	listSt, listEnv, listRaw := doJSON(t, env.appConfigured, "GET", "/api/organizations/me/members", nil, hdrOwner)
	if listSt != 200 || !strings.Contains(string(listEnv.Data), "Meron Tadesse") {
		t.Fatalf("expected staff member in /organizations/me/members, got %d: %s", listSt, string(listRaw))
	}

	updSt, _, updRaw := doJSON(t, env.appConfigured, "PUT", fmt.Sprintf("/api/organizations/me/members/%d", uidStaff), map[string]any{
		"org_role": "finance",
	}, hdrOwner)
	if updSt != 200 {
		t.Fatalf("update member role failed (%d): %s", updSt, string(updRaw))
	}

	soleSt, _, _ := doJSON(t, env.appConfigured, "DELETE", fmt.Sprintf("/api/organizations/me/members/%d", uidOwner), nil, hdrOwner)
	if soleSt < 400 {
		t.Fatalf("expected sole owner removal to be blocked, got %d", soleSt)
	}

	delSt, _, delRaw := doJSON(t, env.appConfigured, "DELETE", fmt.Sprintf("/api/organizations/me/members/%d", uidStaff), nil, hdrOwner)
	if delSt != 200 {
		t.Fatalf("remove staff member failed (%d): %s", delSt, string(delRaw))
	}
}

func TestMaster_10_Task05SecurityAndOTPIsolation(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()
	userRepo := repository.NewUserRepo(env.db)
	otpCrypto, _ := security.NewOTPCrypto(env.cfg.OTPEncryptKey)
	userRepo = userRepo.WithOTPCrypto(otpCrypto)

	// 1. Register user A (generates OTP) and ensure DevPeekOTP for empty or unmatched phone never leaks another user's OTP
	pA := env.uniquePhone(81)
	uidA, _ := env.registerMasterUser(t, pA, "OTP Isolation User", "849271")
	_ = uidA
	if code, err := userRepo.DevPeekOTP(ctx, ""); err == nil || code != "" {
		t.Fatalf("expected DevPeekOTP('') to fail cleanly without cross-user leak, got code=%q", code)
	}
	if code, err := userRepo.DevPeekOTP(ctx, "+251988887777"); err == nil || code != "" {
		t.Fatalf("expected DevPeekOTP(unmatched) to return no match, got code=%q", code)
	}

	// 2. Normal OTP send+verify without explicit user_type verifies buyer-created master user properly
	pB := env.uniquePhone(82)
	env.trackUser(0, pB)
	rSt, _, rRaw := doJSON(t, env.appConfigured, "POST", "/api/auth/register", map[string]any{
		"name":         "NoUserType Buyer",
		"display_name": "NoUserType Buyer",
		"phone":        pB,
		"password":     "849271",
		"role":         "buyer",
	}, nil)
	if rSt != 200 {
		t.Fatalf("register failed (%d): %s", rSt, string(rRaw))
	}
	var uidB int
	_ = env.db.QueryRow(ctx, `SELECT id FROM users WHERE phone = $1`, pB).Scan(&uidB)
	env.trackUser(uidB, pB)

	codeB, ok := env.lastOTP(pB, "register")
	if !ok {
		t.Fatalf("expected OTP for %s", pB)
	}
	// Reset otp_verified false first if dev disabled OTP setting, or test VerifyOTP direct endpoint without user_type
	_, _ = env.db.Exec(ctx, `UPDATE users SET otp_verified = FALSE WHERE id = $1`, uidB)
	vSt, _, vRaw := doJSON(t, env.appConfigured, "POST", "/api/auth/otp/verify", map[string]any{
		"phone":   pB,
		"code":    codeB,
		"purpose": "register",
	}, nil)
	if vSt != 200 {
		t.Fatalf("verify OTP failed (%d): %s", vSt, string(vRaw))
	}
	var otpVerAfter bool
	_ = env.db.QueryRow(ctx, `SELECT COALESCE(otp_verified, FALSE) FROM users WHERE id = $1`, uidB).Scan(&otpVerAfter)
	if !otpVerAfter {
		t.Fatalf("expected master user %d to have otp_verified=TRUE even when user_type defaulted", uidB)
	}

	// 3. Hardcoded magic OTP '123456' on /api/admin/login/verify must be rejected even in dev mode
	admEmail := fmt.Sprintf("admin_sec_%d@huntiq.test", time.Now().UnixNano())
	admPhone := env.uniquePhone(83)
	pwHash, _ := bcrypt.GenerateFromPassword([]byte("AdminSec#2026"), bcrypt.MinCost)
	admRef := fmt.Sprintf("E2ES%06d", time.Now().UnixNano()%1_000_000)
	var admID int
	if err := env.db.QueryRow(ctx, `
		INSERT INTO users (name, display_name, email, phone, password_hash, referral_code, role, admin_role, membership_tier, tier, buyer_tier, otp_verified, phone_verified_at, is_active)
		VALUES ('Sec Admin', 'Sec Admin', $1, $2, $3, $4, 'admin', 'platform_owner', 'normal', 'normal', 'normal', TRUE, NOW(), TRUE)
		RETURNING id`, admEmail, admPhone, string(pwHash), admRef).Scan(&admID); err != nil {
		t.Fatalf("create test admin failed: %v", err)
	}
	env.trackUser(admID, admPhone)
	badAdmSt, _, _ := doJSON(t, env.appConfigured, "POST", "/api/admin/login/verify", map[string]any{
		"email": admEmail,
		"code":  "123456",
	}, nil)
	if badAdmSt < 400 {
		t.Fatalf("expected hardcoded '123456' admin OTP backdoor to be rejected, got %d", badAdmSt)
	}
}

func TestMaster_11_CentralizedEntitlementsAndPricingAuthority(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	// 1. PaymentRepo pricing includes authoritative ultra pricing aligned with membership_plans
	payRepo := repository.NewPaymentRepo(env.db)
	prices, err := payRepo.GetTierPricing(ctx)
	if err != nil {
		t.Fatalf("GetTierPricing failed: %v", err)
	}
	if prices["seller_ultra_price_etb"] <= prices["seller_premium_price_etb"] {
		t.Fatalf("expected seller_ultra_price_etb > seller_premium_price_etb, got ultra=%v premium=%v",
			prices["seller_ultra_price_etb"], prices["seller_premium_price_etb"])
	}

	// 2. PaymentService.InitiateUpgradePayment charges ULTRA price (NOT Gold fallback!) for a Premium user
	pUser := env.uniquePhone(91)
	uid, tok := env.registerMasterUser(t, pUser, "Ultra Pricing Test", "849271")
	env.completeOfficialKYC(t, uid, tok, pUser, "112299887766", "Abebe Pricing Test")
	env.completeUpgradeViaWebhook(t, uid, tok, "gold", pUser, "IDEMP-PR-G")
	env.completeUpgradeViaWebhook(t, uid, tok, "premium", pUser, "IDEMP-PR-P")

	userRepo := repository.NewUserRepo(env.db)
	smsRepo := repository.NewSMSRepo(env.db)
	smsMgr := service.NewSMSManager(smsRepo, true)
	idRepo := repository.NewIdentityRepo(env.db)
	idSvc := service.NewIdentityService(idRepo, true)
	paySvc := service.NewPaymentService(payRepo, userRepo, smsMgr, env.cfg.FrontendURL).WithIdentityService(idSvc)

	ord, oErr := paySvc.InitiateUpgradePayment(ctx, uid, "seller", "ultra", 30, "telebirr", pUser, true)
	if oErr != nil {
		t.Fatalf("InitiateUpgradePayment ultra failed: %v", oErr)
	}
	if ord.Amount != prices["seller_ultra_price_etb"] {
		t.Fatalf("expected ultra checkout order amount %.2f, got %.2f (must never fall back to gold price)",
			prices["seller_ultra_price_etb"], ord.Amount)
	}

	// 3. ProductService fee calculation honors centralized EntitlementService rate dynamically
	entRepo := repository.NewEntitlementRepo(env.db)
	entSvc := service.NewEntitlementService(entRepo)
	prodRepo := repository.NewProductRepo(env.db)
	catRepo := repository.NewCategoryRepo(env.db)
	locRepo := repository.NewLocationRepo(env.db)
	prodSvc := service.NewProductService(prodRepo, catRepo, locRepo, userRepo).WithEntitlementService(entSvc)

	opts := prodSvc.FeeOptions(ctx, service.TierUltra, 10000)
	if len(opts) == 0 || opts[0].StartupPct <= 0 {
		t.Fatalf("expected valid ULTRA fee options from centralized entitlements, got %+v", opts)
	}
}

func TestMaster_12_TaxonomyIntegrityAndCrossDiscovery(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	// 1. Roots API must return exact 34 consolidated active roots, excluding archived containers (3,7,8,37,3125)
	st, envRoots, rawRoots := doJSON(t, env.appConfigured, "GET", "/api/categories/roots?lang=am", nil, nil)
	if st != 200 || !envRoots.Success {
		t.Fatalf("GET /api/categories/roots failed (%d): %s", st, string(rawRoots))
	}
	var roots []models.CategoryHierarchy
	if err := json.Unmarshal(envRoots.Data, &roots); err != nil {
		t.Fatalf("decode roots failed: %v", err)
	}
	if len(roots) != 34 {
		t.Fatalf("expected 34 consolidated active roots, got %d", len(roots))
	}
	for _, r := range roots {
		if r.ID == 3 || r.ID == 7 || r.ID == 8 || r.ID == 37 || r.ID == 3125 {
			t.Fatalf("archived container root %d (%s) leaked into /categories/roots", r.ID, r.Slug)
		}
		if strings.Contains(r.NameAm, "ምዳ2") || strings.TrimSpace(r.NameAm) == "" {
			t.Fatalf("root %d has invalid Amharic label %q", r.ID, r.NameAm)
		}
	}

	// 2. Tree depth=6 & Amharic localization
	stT, envTree, rawTree := doJSON(t, env.appConfigured, "GET", "/api/categories/tree?lang=am&depth=6", nil, nil)
	if stT != 200 || !envTree.Success {
		t.Fatalf("GET /api/categories/tree failed (%d): %s", stT, string(rawTree))
	}
	var tree []models.CategoryTree
	if err := json.Unmarshal(envTree.Data, &tree); err != nil {
		t.Fatalf("decode tree failed: %v", err)
	}
	if len(tree) != 34 {
		t.Fatalf("expected 34 active roots in /categories/tree, got %d", len(tree))
	}

	// 3. Cross-category discovery API (Cycle 3): 2000010 (Portable Concrete Mixers) & 1500 (Solar Inverters)
	for _, cid := range []int{2000010, 1500} {
		stR, envR, rawR := doJSON(t, env.appConfigured, "GET", fmt.Sprintf("/api/categories/%d/related?lang=en", cid), nil, nil)
		if stR != 200 || !envR.Success {
			t.Fatalf("GET /api/categories/%d/related failed (%d): %s", cid, stR, string(rawR))
		}
		var rel []models.CategoryHierarchy
		_ = json.Unmarshal(envR.Data, &rel)
		if len(rel) == 0 {
			t.Fatalf("expected cross-discovery related categories for %d, got 0", cid)
		}
	}

	// 4. Dynamic attribute inheritance (Cycle 4): deep leaf inherits parent schema attributes
	classRepo := repository.NewClassificationRepo(env.db)
	for _, catID := range []int{2000036, 2000072, 14, 1020266, 2121} {
		attrs, aErr := classRepo.GetEffectiveAttributes(ctx, catID)
		if aErr != nil {
			t.Fatalf("GetEffectiveAttributes(%d) failed: %v", catID, aErr)
		}
		if len(attrs) == 0 {
			t.Fatalf("expected inherited dynamic attributes for category %d, got 0", catID)
		}
	}

	// 5. Product #5 & Canonical Entities #15 / #17 integrity check
	var pCat, pHier, pEnt int
	if err := env.db.QueryRow(ctx, `SELECT category_id, category_hierarchy_id, COALESCE(canonical_entity_id,0) FROM products WHERE id = 5`).Scan(&pCat, &pHier, &pEnt); err == nil {
		if pCat != 1 || pHier != 2000036 || pEnt != 1 {
			t.Fatalf("expected Product #5 in Electronics/iPhone/Smartphone (1, 2000036, 1), got (%d, %d, %d)", pCat, pHier, pEnt)
		}
	}
	var ce15, ce17 int
	_ = env.db.QueryRow(ctx, `SELECT primary_category_id FROM canonical_entities WHERE id = 15`).Scan(&ce15)
	_ = env.db.QueryRow(ctx, `SELECT primary_category_id FROM canonical_entities WHERE id = 17`).Scan(&ce17)
	if ce15 != 1500 || ce17 != 1020001 {
		t.Fatalf("expected canonical_entities #15=1500 & #17=1020001, got %d & %d", ce15, ce17)
	}
}

func TestMaster_13_SolidPolymorphicConsolidation(t *testing.T) {
	env := setupE2EEnv(t)
	ctx := context.Background()

	var tableCount int
	if err := env.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM information_schema.tables
		WHERE table_schema = 'public' AND table_type = 'BASE TABLE'`).Scan(&tableCount); err != nil {
		t.Fatalf("count base tables failed: %v", err)
	}
	if tableCount > 60 {
		t.Fatalf("expected consolidated SOLID schema <= 60 base tables, got %d", tableCount)
	}

	requiredSupertypes := []string{
		"audit_logs", "verification_sessions", "admin_credentials", "moderation_cases",
		"provider_configs", "fpa_records", "ultra_resources", "referral_events",
	}
	for _, tbl := range requiredSupertypes {
		var exists bool
		_ = env.db.QueryRow(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, tbl).Scan(&exists)
		if !exists {
			t.Fatalf("expected polymorphic supertype table %q to exist", tbl)
		}
	}

	droppedTables := []string{
		"admin_logs", "user_activity_logs", "user_tier_history", "identity_audit_logs",
		"ultra_audit_logs", "sms_delivery_logs", "payment_provider_configs", "sms_provider_configs",
		"referral_commissions", "referral_withdrawals", "telebirr_orders", "buyer_tier_payments",
		"ledger_transactions", "membership_upgrade_transactions", "admin_notifications",
	}
	for _, tbl := range droppedTables {
		var isBase bool
		_ = env.db.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM information_schema.tables
				WHERE table_schema = 'public' AND table_type = 'BASE TABLE' AND table_name = $1
			)`, tbl).Scan(&isBase)
		if isBase {
			t.Fatalf("expected redundant legacy table %q to be consolidated/dropped", tbl)
		}
	}

	for _, vw := range []string{"category_attributes", "category_applicable_attributes", "referral_balance_view"} {
		var exists bool
		_ = env.db.QueryRow(ctx, `
			SELECT EXISTS(
				SELECT 1 FROM information_schema.views
				WHERE table_schema = 'public' AND table_name = $1
			)`, vw).Scan(&exists)
		if !exists {
			t.Fatalf("expected compatibility view %q to exist", vw)
		}
	}

	var payProvCount, smsProvCount int
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM provider_configs WHERE provider_kind = 'payment'`).Scan(&payProvCount)
	_ = env.db.QueryRow(ctx, `SELECT COUNT(*) FROM provider_configs WHERE provider_kind = 'sms'`).Scan(&smsProvCount)
	if payProvCount < 3 || smsProvCount < 3 {
		t.Fatalf("expected preserved provider configs (>=3 each), got payment=%d sms=%d", payProvCount, smsProvCount)
	}
}
