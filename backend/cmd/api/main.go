package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/joho/godotenv"

	"github.com/your-org/used-tools-marketplace/internal/ai"
	"github.com/your-org/used-tools-marketplace/internal/cache"
	"github.com/your-org/used-tools-marketplace/internal/config"
	"github.com/your-org/used-tools-marketplace/internal/database"
	handlers "github.com/your-org/used-tools-marketplace/internal/handler"
	"github.com/your-org/used-tools-marketplace/internal/middleware"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/payment"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/security"
	"github.com/your-org/used-tools-marketplace/internal/service"
	jobs "github.com/your-org/used-tools-marketplace/internal/worker"
	"github.com/your-org/used-tools-marketplace/pkg/search"
)

func main() {
	_ = godotenv.Load()
	_ = godotenv.Load("backend/.env")
	_ = godotenv.Load("../backend/.env")
	migrateOnly := flag.Bool("migrate-only", false, "Run database migrations and exit")
	seedOnly := flag.Bool("seed-only", false, "Run master data seed and exit")
	flag.Parse()

	cfg := config.Load()
	handlers.AppBaseURL = cfg.AppBaseURL

	otpCrypto, err := security.NewOTPCrypto(cfg.OTPEncryptKey)
	if err != nil {
		log.Fatalf("OTP crypto initialization failed: %v", err)
	}

	db, err := database.NewPool(cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	if *migrateOnly {
		if err := database.RunMigrations(context.Background(), db, ""); err != nil {
			log.Fatalf("Migration failed: %v", err)
		}
		os.Exit(0)
	}
	if *seedOnly {
		if err := database.VerifyOrSeed(context.Background(), db, ""); err != nil {
			log.Fatalf("Seed failed: %v", err)
		}
		os.Exit(0)
	}

	// Always verify migrations and seeds on every run with auto-recovery
	startupCtx, startupCancel := context.WithTimeout(context.Background(), 2*time.Minute)
	if err := database.AutoMigrateAndSeed(startupCtx, db); err != nil {
		log.Fatalf("Database auto-migrate/seed failed: %v", err)
	}
	startupCancel()

	searchConfigCandidates := []string{
		"internal/database/loccatdata/search_config.json",
		"backend/internal/database/loccatdata/search_config.json",
		"../internal/database/loccatdata/search_config.json",
		"../../internal/database/loccatdata/search_config.json",
	}
	searchLoaded := false
	for _, sc := range searchConfigCandidates {
		if err := search.LoadSearchConfig(sc); err == nil {
			log.Printf("[HUNTIQ] Loaded search config from %s", sc)
			searchLoaded = true
			break
		}
	}
	if !searchLoaded {
		log.Printf("[INFO] Search config: default settings loaded")
	}

	// Background worker context with graceful cancellation and WaitGroup synchronization
	jobCtx, cancelJobs := context.WithCancel(context.Background())
	defer cancelJobs()
	var workerWG sync.WaitGroup
	jobs.StartExpiryJob(jobCtx, db, &workerWG)
	jobs.StartUnverifiedUserCleanup(jobCtx, db, &workerWG)
	jobs.StartOTPCleanup(jobCtx, db, &workerWG)
	jobs.StartCommissionConfirmJob(jobCtx, db, &workerWG)

	// Repositories
	productRepo := repository.NewProductRepo(db)
	contactPrivacyRepo := repository.NewContactPrivacyRepo(db)
	categoryRepo := repository.NewCategoryRepo(db)
	categoryHierarchyRepo := repository.NewCategoryHierarchyRepo(db)
	attributeRepo := repository.NewAttributeRepo(db)
	searchRepo := repository.NewSearchRepo(db)
	locationRepo := repository.NewLocationRepo(db)
	locationHierarchyRepo := repository.NewLocationHierarchyRepo(db)
	userRepo := repository.NewUserRepo(db).WithOTPCrypto(otpCrypto)
	txRepo := repository.NewTransactionRepo(db)
	adminRepo := repository.NewAdminRepo(db)
	adminApprovalRepo := repository.NewAdminApprovalRepo(db)
	sellerRepo := repository.NewSellerRepo(db)
	bannerRepo := repository.NewBannerRepo(db)
	referralRepo := repository.NewReferralRepo(db)
	sessionRepo := repository.NewSessionRepo(db)
	classificationRepo := repository.NewClassificationRepo(db)
	adminPasskeyRepo := repository.NewAdminPasskeyRepo(db)
	fpaRepo := repository.NewFPARepo(db)
	smsRepo := repository.NewSMSRepo(db)
	ledgerRepo := repository.NewLedgerRepo(db)
	referralTokenRepo := repository.NewReferralTokenRepo(db)
	telebirrRepo := repository.NewTelebirrRepo(db)
	identityRepo := repository.NewIdentityRepo(db)
	orgRepo := repository.NewOrganizationRepo(db)
	recoveryRepo := repository.NewRecoveryRepo(db)
	masterDataRepo := repository.NewMasterDataRepo(db)
	paymentRepo := repository.NewPaymentRepo(db)
	entityRepo := repository.NewEntityRepo(db)

	// In-memory active user cache
	const isActiveCacheMax = 10_000
	var (
		isActiveMu    sync.Mutex
		isActiveCache = map[int]struct {
			active  bool
			expires time.Time
		}{}
	)
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				now := time.Now()
				isActiveMu.Lock()
				for id, e := range isActiveCache {
					if now.After(e.expires) {
						delete(isActiveCache, id)
					}
				}
				isActiveMu.Unlock()
			case <-jobCtx.Done():
				return
			}
		}
	}()

	// Services
	productSvc := service.NewProductService(productRepo, categoryRepo, locationRepo, userRepo).
		WithBackendBase(cfg.AppBaseURL).
		WithAttributeRepo(attributeRepo).
		WithCategoryHierarchyRepo(categoryHierarchyRepo).
		WithLocationHierarchyRepo(locationHierarchyRepo)
	contactPrivacySvc := service.NewContactPrivacyService(contactPrivacyRepo)
	locationSvc := service.NewLocationService(locationRepo).WithHierarchy(locationHierarchyRepo)
	categoryHierarchySvc := service.NewCategoryHierarchyService(categoryHierarchyRepo)
	classificationSvc := service.NewClassificationService(classificationRepo).
		WithHierarchyRepo(categoryHierarchyRepo).
		WithEntityRepo(entityRepo).
		WithAttributeRepo(attributeRepo)
	attributeSvc := service.NewAttributeService(attributeRepo)
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret).WithDevMode(cfg.DevMode)
	sessionSvc := service.NewSessionService(sessionRepo, userRepo, cfg.JWTSecret, cfg.DevMode)
	authSvc.WithPasswordUpdater(sessionSvc.UpdatePasswordAndRevokeAll)
	txSvc := service.NewTransactionService(txRepo, productRepo, userRepo)
	adminSvc := service.NewAdminService(adminRepo)
	adminApprovalSvc := service.NewAdminApprovalService(adminApprovalRepo, adminSvc.HasPermission)
	sellerSvc := service.NewSellerService(sellerRepo)
	ledgerSvc := service.NewLedgerService(ledgerRepo)
	smsMgr := service.NewSMSManager(smsRepo).
		WithAfroMessageCredentials(cfg.AfroMessageAPIKey, cfg.AfroMessageIdentifierID, cfg.AfroMessageSender)
	referralTokenSvc := service.NewReferralTokenService(referralTokenRepo, ledgerSvc)
	telebirrCfg := &service.TelebirrConfig{
		AppID:       cfg.TelebirrAppID,
		AppKey:      cfg.TelebirrAppKey,
		ShortCode:   cfg.TelebirrShortCode,
		APIEndpoint: cfg.TelebirrAPIEndpoint,
		NotifyURL:   cfg.TelebirrNotifyURL,
		ReturnURL:   cfg.TelebirrReturnURL,
	}
	telebirrSvc := service.NewTelebirrService(telebirrRepo, referralTokenSvc, ledgerSvc, telebirrCfg, cfg.DevMode)

	referralSvc := service.NewReferralService(referralRepo).
		WithSettingsReader(func(ctx context.Context, k string) string {
			return adminSvc.GetSetting(ctx, k)
		}).
		WithLedgerService(ledgerSvc)
	fpaSvc := service.NewFPAService(fpaRepo)
	identitySvc := service.NewIdentityService(identityRepo, cfg.DevMode)
	orgSvc := service.NewOrganizationService(orgRepo)
	masterDataSvc := service.NewMasterDataService(masterDataRepo)
	sellerSvc.WithIdentityService(identitySvc)
	paymentSvc := service.NewPaymentService(paymentRepo, userRepo, smsMgr, cfg.FrontendURL).
		WithIdentityService(identitySvc).
		WithDevelopmentSimulator(cfg.DevMode, cfg.EnableDevelopmentPaymentSimulator, cfg.DevelopmentTestAccountIDs)
	entitySvc := service.NewEntityService(entityRepo)

	// Master Account, Dual-OTP, Entitlements, Official NIDP, Progressive Membership & ULTRA Services
	entitlementRepo := repository.NewEntitlementRepo(db)
	dualOTPRepo := repository.NewDualOTPRepo(db, otpCrypto)
	developmentOTPSvc := service.NewDevelopmentOTPService(
		dualOTPRepo,
		userRepo,
		cfg.DevMode && cfg.EnableDevelopmentOTPConsole,
		cfg.DevelopmentTestAccountIDs,
	)
	nidpRepo := repository.NewNIDPRepo(db)
	membershipRepo := repository.NewMembershipRepo(db)
	ultraRepo := repository.NewUltraRepo(db)

	entitlementSvc := service.NewEntitlementService(entitlementRepo)
	productSvc.WithEntitlementService(entitlementSvc)
	normalOTPSvc := service.NewNormalSMSOTPService(dualOTPRepo, smsMgr, cfg.DevMode)
	nidOTPSvc := service.NewNationalIDOTPService(dualOTPRepo, smsMgr, cfg.DevMode)
	nidpAdapter := service.NewOfficialEthiopianNIDPAdapter(cfg)
	nidpSvc := service.NewNIDPService(nidpRepo, userRepo, normalOTPSvc, nidOTPSvc, nidpAdapter, otpCrypto, cfg.AppBaseURL)
	telebirrPaymentAdapter := payment.NewTelebirrAdapter(payment.TelebirrAdapterConfig{
		AppID:       cfg.TelebirrAppID,
		AppKey:      cfg.TelebirrAppKey,
		ShortCode:   cfg.TelebirrShortCode,
		APIEndpoint: cfg.TelebirrAPIEndpoint,
		NotifyURL:   cfg.TelebirrNotifyURL,
		ReturnURL:   cfg.TelebirrReturnURL,
		IsProd:      !cfg.DevMode,
	})
	ethioPaymentAdapter := payment.NewEthioTelecomAdapter(payment.EthioTelecomAdapterConfig{
		IsProd: !cfg.DevMode,
	})
	membershipSvc := service.NewMembershipService(membershipRepo, entitlementRepo, entitlementSvc, nidpRepo, telebirrPaymentAdapter, ethioPaymentAdapter, cfg)
	ultraSvc := service.NewUltraService(ultraRepo, entitlementSvc, cfg.UltraBaseCNAME)

	txSvc.WithReferralService(referralSvc)
	authSvc.WithReferralService(referralSvc).
		WithAdminService(adminSvc).
		WithSMSManager(smsMgr).
		WithReferralTokenService(referralTokenSvc).
		WithRecoveryRepo(recoveryRepo).
		WithIdentityService(identitySvc).
		WithOrganizationService(orgSvc).
		WithDualOTPRepo(dualOTPRepo)
	adminSvc.WithReferralService(referralSvc).WithSellerService(sellerSvc)

	// WebAuthn Manager
	rpID := security.DeriveRPID(cfg.FrontendURL)
	waManager, err := security.NewWebAuthnManager(rpID, []string{cfg.FrontendURL, cfg.AppBaseURL, "http://localhost:3000", "http://localhost:8080"})
	if err != nil {
		log.Fatalf("WebAuthn initialization failed: %v", err)
	}
	adminAuthSvc := service.NewAdminAuthService(adminPasskeyRepo, userRepo, adminRepo, waManager, cfg.JWTSecret)
	adminAuthSvc.WithActiveSessionCreator(sessionSvc.CreateAdminAuthSession)
	adminAuthSvc.WithActiveSessionRevoker(sessionSvc.RevokeAllUserSessions)
	adminSvc.WithSessionRevoker(func(ctx context.Context, userID int, reason string) error {
		isActiveMu.Lock()
		delete(isActiveCache, userID)
		isActiveMu.Unlock()
		return adminAuthSvc.RevokeAllSessions(ctx, userID, reason)
	})
	authSvc.WithSessionCreator(func(ctx context.Context, userID int, portal, ip, ua, deviceID string) (string, int, string, error) {
		rawToken, sess, err := adminAuthSvc.CreateAdminBootstrapSessionWithDevice(ctx, userID, portal, ip, ua, deviceID)
		if err != nil {
			return "", 0, "", err
		}
		return rawToken, sess.ID, sess.AuthSessionIDHash, nil
	}).WithAdminPasskeyChecker(adminAuthSvc.HasActivePasskeys)

	// Middleware
	mw := middleware.New(cfg.JWTSecret).
		WithSessionValidator(adminAuthSvc.ValidateSession).
		WithAdminSessionValidator(adminAuthSvc.ValidateSessionByID).
		WithActiveSessionValidator(sessionSvc.ValidateActiveSession).
		WithReauthValidator(adminAuthSvc.VerifyReauth).
		WithIsActiveChecker(func(userID int) (bool, error) {
			isActiveMu.Lock()
			if e, ok := isActiveCache[userID]; ok && time.Now().Before(e.expires) {
				isActiveMu.Unlock()
				return e.active, nil
			}
			if len(isActiveCache) >= isActiveCacheMax {
				i := 0
				for id := range isActiveCache {
					if i%2 == 0 {
						delete(isActiveCache, id)
					}
					i++
				}
			}
			isActiveMu.Unlock()

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			u, err := userRepo.GetByID(ctx, userID)
			if err != nil {
				return false, err
			}
			active := u.IsActive
			if u.Role != "admin" && !u.OTPVerified && authSvc.IsOTPRequired(ctx) {
				active = false
			}

			isActiveMu.Lock()
			isActiveCache[userID] = struct {
				active  bool
				expires time.Time
			}{active, time.Now().Add(10 * time.Second)}
			isActiveMu.Unlock()
			return active, nil
		}).
		WithSellerTierChecker(func(sellerID int) (string, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			u, err := userRepo.GetByID(ctx, sellerID)
			if err != nil {
				return "normal", err
			}
			return u.EffectiveTier(), nil
		}).
		WithPermissionChecker(func(adminID int, permission string) (bool, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			return adminSvc.HasPermission(ctx, adminID, permission)
		}).
		WithAdminScopeLoader(func(ctx context.Context, adminID int) (models.AdminScope, error) {
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			return adminSvc.GetAdminScope(ctx, adminID)
		}).
		WithMaintenanceChecker(func() (bool, error) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			return adminSvc.GetSetting(ctx, "maintenance_mode") == "true", nil
		})

	appCache := cache.New(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	defer appCache.Close()

	// Handlers
	productHandler := handlers.NewProductHandler(productSvc, authSvc).WithSearchLogger(searchRepo).WithCategoryHierarchy(categoryHierarchySvc).WithCache(appCache).WithContactPrivacy(contactPrivacySvc)
	contactPrivacyHandler := handlers.NewContactPrivacyHandler(contactPrivacySvc)
	locationHandler := handlers.NewLocationHandler(locationSvc)
	categoryHandler := handlers.NewCategoryHandler(categoryHierarchySvc).WithClassificationService(classificationSvc).WithCache(appCache).WithAdminLogger(func(ctx context.Context, adminID int, action, notes string) {
		adminSvc.InsertAdminLog(ctx, models.AdminLog{AdminID: adminID, Action: action, Notes: notes})
	})
	attributeHandler := handlers.NewAttributeHandler(attributeSvc).WithProductService(productSvc)
	authHandler := handlers.NewAuthHandler(authSvc, db).
		WithSessionService(sessionSvc).
		WithAdminService(adminSvc).
		WithDevMode(cfg.DevMode).
		WithDevelopmentOTPService(developmentOTPSvc)
	adminAuthHandler := handlers.NewAdminAuthHandler(adminAuthSvc, authSvc, adminSvc, !cfg.DevMode)
	txHandler := handlers.NewTransactionHandler(txSvc)
	adminHandler := handlers.NewAdminHandler(adminSvc, authSvc).WithCategoryRepo(categoryRepo).WithProductRepo(productRepo)
	adminApprovalHandler := handlers.NewAdminApprovalHandler(adminApprovalSvc)
	sellerHandler := handlers.NewSellerHandler(sellerSvc).WithAdminService(adminSvc)
	bannerHandler := handlers.NewBannerHandler(bannerRepo)
	buyerHandler := handlers.NewBuyerHandler(authSvc).WithAdminService(adminSvc)
	fpaHandler := handlers.NewFPAHandler(fpaSvc)
	classificationHandler := handlers.NewClassificationHandler(classificationSvc)
	referralHandler := handlers.NewReferralHandler(referralSvc, cfg.FrontendURL).
		WithAdminNotifier(func(ctx context.Context, userID int, amount float64) {
			notifyCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			msg := fmt.Sprintf("User #%d requested withdrawal of ETB %.2f", userID, amount)
			_ = adminSvc.CreateNotification(notifyCtx, "Withdrawal Request", msg, "warning", "")
		}).
		WithAdminLogger(func(ctx context.Context, adminID int, targetUserID *int, action, notes string) {
			adminSvc.InsertAdminLog(ctx, models.AdminLog{AdminID: adminID, TargetUserID: targetUserID, Action: action, Notes: notes})
		})
	searchHandler := handlers.NewSearchHandler(searchRepo)
	telebirrHandler := handlers.NewTelebirrHandler(telebirrSvc)
	walletHandler := handlers.NewWalletHandler(ledgerSvc, referralTokenSvc, cfg.FrontendURL)
	adminFinancialHandler := handlers.NewAdminFinancialHandler(ledgerSvc, smsRepo)
	identityHandler := handlers.NewIdentityHandler(identitySvc).WithNIDP(nidpSvc, entitlementRepo)
	organizationHandler := handlers.NewOrganizationHandler(orgSvc)
	masterDataHandler := handlers.NewMasterDataHandler(masterDataSvc)
	paymentHandler := handlers.NewPaymentHandler(paymentSvc, adminRepo).WithMembershipService(membershipSvc)
	membershipHandler := handlers.NewMembershipHandler(entitlementSvc, entitlementRepo, membershipSvc, membershipRepo, nidpSvc, nidpRepo, userRepo, sellerRepo)
	ultraHandler := handlers.NewUltraHandler(ultraSvc)
	uploadHandler := handlers.NewUploadHandler(cfg.AppBaseURL, handlers.UploadDir, 20).WithUserRepo(userRepo)
	entityHandler := handlers.NewEntityHandler(entitySvc)

	// ── HUNTIQ AI Supervisor ────────────────────────────────────────────────
	pySupervisor := ai.NewPythonSupervisor(cfg.GeminiAPIKey, cfg.GeminiModel)
	if err := pySupervisor.Start(); err != nil {
		log.Printf("[HUNTIQ AI] Warning: failed to start Python AI supervisor: %v", err)
	}
	defer pySupervisor.Stop()
	aiSvc := ai.NewAIService(pySupervisor, productRepo, searchRepo)
	aiHandler := handlers.NewAIHandler(aiSvc)

	// Configure trusted reverse proxies to prevent X-Forwarded-For IP spoofing attacks (CWE-345)
	trustedProxies := []string{
		"127.0.0.1",
		"::1",
		"10.0.0.0/8",
		"172.16.0.0/12",
		"192.168.0.0/16",
	}
	if envProxies := os.Getenv("TRUSTED_PROXIES"); envProxies != "" {
		for _, p := range strings.Split(envProxies, ",") {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				trustedProxies = append(trustedProxies, trimmed)
			}
		}
	}

	// Fiber HTTP Server
	app := fiber.New(fiber.Config{
		BodyLimit:               22 * 1024 * 1024,
		ProxyHeader:             fiber.HeaderXForwardedFor,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          trustedProxies,
		EnableIPValidation:      true,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			msg := "an internal error occurred"
			if e, ok := err.(*fiber.Error); ok {
				code = e.Code
				msg = e.Message
				if code == fiber.StatusNotFound && strings.HasPrefix(msg, "Cannot ") {
					msg = "endpoint not found"
				} else if code == fiber.StatusRequestEntityTooLarge {
					msg = "image is too large — maximum size is 20 MB"
				}
			} else {
				log.Printf("[ERROR] unhandled (IP: %s): %s %s: %v", c.IP(), c.Method(), c.Path(), err)
			}
			return c.Status(code).JSON(fiber.Map{"success": false, "error": msg})
		},
	})

	app.Use(middleware.CorrelationID)
	app.Use(middleware.RequestLogger)
	app.Use(func(c *fiber.Ctx) error {
		c.Set("X-Content-Type-Options", "nosniff")
		c.Set("X-Frame-Options", "DENY")
		c.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		if !cfg.DevMode {
			c.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		return c.Next()
	})
	app.Use(cors.New(cors.Config{
		AllowOriginsFunc: cfg.IsAllowedOrigin,
		AllowHeaders:     "Origin, Content-Type, Accept, Authorization, X-CSRF-Token",
		AllowMethods:     "GET, POST, PUT, PATCH, DELETE, OPTIONS",
		AllowCredentials: true,
	}))

	app.Static("/uploads", handlers.UploadDir)
	app.Get("/", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"success": true, "message": "HUNTIQ API is running"})
	})
	healthHandler := func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	}
	app.Get("/health", healthHandler)
	app.Get("/api/health", healthHandler)

	// Register all application routes
	registerRoutes(app, &AppDeps{
		Config:                cfg,
		MW:                    mw,
		ProductHandler:        productHandler,
		ContactPrivacyHandler: contactPrivacyHandler,
		LocationHandler:       locationHandler,
		CategoryHandler:       categoryHandler,
		AttributeHandler:      attributeHandler,
		ClassificationHandler: classificationHandler,
		AuthHandler:           authHandler,
		AdminAuthHandler:      adminAuthHandler,
		AdminHandler:          adminHandler,
		AdminApprovalHandler:  adminApprovalHandler,
		SellerHandler:         sellerHandler,
		BuyerHandler:          buyerHandler,
		TransactionHandler:    txHandler,
		BannerHandler:         bannerHandler,
		ReferralHandler:       referralHandler,
		TelebirrHandler:       telebirrHandler,
		WalletHandler:         walletHandler,
		AdminFinancialHandler: adminFinancialHandler,
		FPAHandler:            fpaHandler,
		SearchHandler:         searchHandler,
		IdentityHandler:       identityHandler,
		OrganizationHandler:   organizationHandler,
		MasterDataHandler:     masterDataHandler,
		PaymentHandler:        paymentHandler,
		MembershipHandler:     membershipHandler,
		UltraHandler:          ultraHandler,
		UploadHandler:         uploadHandler,
		AIHandler:             aiHandler,
		EntityHandler:         entityHandler,
	})

	// Background listener with resilience for port binding
	serverErr := make(chan error, 1)
	go func() {
		listenAddr := ":" + cfg.AppPort
		if cfg.DevMode {
			// Dev-only OTP inspection and MFA bypass routes must never be reachable from the LAN.
			listenAddr = "127.0.0.1:" + cfg.AppPort
		}
		log.Printf("Server starting on %s", listenAddr)
		var listenErr error
		for attempt := 1; attempt <= 5; attempt++ {
			listenErr = app.Listen(listenAddr)
			if listenErr == nil || !strings.Contains(listenErr.Error(), "address already in use") {
				break
			}
			log.Printf("Port %s busy (attempt %d/5), waiting 1s...", cfg.AppPort, attempt)
			time.Sleep(1 * time.Second)
		}
		if listenErr != nil {
			serverErr <- listenErr
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		log.Fatalf("Server startup failed: %v", err)
	case sig := <-quit:
		log.Printf("Received signal %v — initiating graceful shutdown...", sig)
	}

	cancelJobs()
	// Await graceful termination of background workers
	workerDone := make(chan struct{})
	go func() {
		workerWG.Wait()
		close(workerDone)
	}()
	select {
	case <-workerDone:
		log.Println("All background workers terminated cleanly.")
	case <-time.After(5 * time.Second):
		log.Println("Background workers shutdown reached timeout limit.")
	}

	if err := app.ShutdownWithTimeout(10 * time.Second); err != nil {
		log.Printf("Server shutdown warning: %v", err)
	}
	log.Println("Graceful shutdown completed cleanly.")
}
