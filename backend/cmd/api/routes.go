package main

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"
	"github.com/your-org/used-tools-marketplace/internal/config"
	handlers "github.com/your-org/used-tools-marketplace/internal/handler"
	"github.com/your-org/used-tools-marketplace/internal/middleware"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type AppDeps struct {
	Config                *config.Config
	MW                    *middleware.Middleware
	ProductHandler        *handlers.ProductHandler
	ContactPrivacyHandler *handlers.ContactPrivacyHandler
	LocationHandler       *handlers.LocationHandler
	CategoryHandler       *handlers.CategoryHandler
	AttributeHandler      *handlers.AttributeHandler
	ClassificationHandler *handlers.ClassificationHandler
	AuthHandler           *handlers.AuthHandler
	AdminAuthHandler      *handlers.AdminAuthHandler
	AdminHandler          *handlers.AdminHandler
	AdminApprovalHandler  *handlers.AdminApprovalHandler
	SellerHandler         *handlers.SellerHandler
	BuyerHandler          *handlers.BuyerHandler
	TransactionHandler    *handlers.TransactionHandler
	BannerHandler         *handlers.BannerHandler
	ReferralHandler       *handlers.ReferralHandler
	TelebirrHandler       *handlers.TelebirrHandler
	WalletHandler         *handlers.WalletHandler
	AdminFinancialHandler *handlers.AdminFinancialHandler
	FPAHandler            *handlers.FPAHandler
	SearchHandler         *handlers.SearchHandler
	IdentityHandler       *handlers.IdentityHandler
	OrganizationHandler   *handlers.OrganizationHandler
	MasterDataHandler     *handlers.MasterDataHandler
	PaymentHandler        *handlers.PaymentHandler
	MembershipHandler     *handlers.MembershipHandler
	UltraHandler          *handlers.UltraHandler
	UploadHandler         *handlers.UploadHandler
	AIHandler             *handlers.AIHandler
	EntityHandler         *handlers.EntityHandler
}

func registerRoutes(app *fiber.App, d *AppDeps) {
	api := app.Group("/api")
	api.Use(d.MW.OptionalAuth)
	api.Use(d.MW.RequireNoMaintenance)
	api.Use(middleware.EthiopiaGeoAccess(middleware.GeoPolicyConfig{
		DevMode: d.Config.DevMode,
		EnabledCheck: func() bool {
			return d.Config.EnableEthiopiaGeoBlock
		},
		ExemptPaths: []string{
			"/api/telebirr/webhook",
			"/api/chapa/webhook",
			"/api/cbe/webhook",
			"/api/payments/webhook",
			"/api/identity/callback",
		},
	}))
	api.Use(middleware.CSRFProtect(middleware.CSRFConfig{
		CookieName:      "huntiq_csrf",
		HeaderName:      "X-CSRF-Token",
		Secure:          !d.Config.DevMode,
		IsOriginAllowed: d.Config.IsAllowedOrigin,
		ExemptPaths: []string{
			"/api/chapa/webhook",
			"/api/telebirr/webhook",
			"/api/cbe/webhook",
			"/api/webhooks",
			"/api/payments/webhook",
			"/api/identity/callback",
			"/api/ai/chat",      // AI chat should work for anonymous users
			"/api/ai/translate", // Multilingual translation for listing creation
			"/api/ai/health",    // Health check is read-only
		},
	}))

	publicLimiter := limiter.New(limiter.Config{
		Max:          10,
		Expiration:   1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string { return c.IP() },
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "too many requests — please wait a minute and try again",
			})
		},
	})

	searchLimiter := limiter.New(limiter.Config{
		Max:          60,
		Expiration:   1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string { return c.IP() },
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "search rate limit reached — please slow down",
			})
		},
	})

	maxAuth := 10
	if d.Config != nil && d.Config.DevMode {
		maxAuth = 120
	}
	authLimiter := limiter.New(limiter.Config{
		Max:          maxAuth,
		Expiration:   1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string { return c.IP() },
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "too many requests — please wait a minute and try again",
			})
		},
	})

	otpMax := 10
	if d.Config != nil && d.Config.DevMode {
		otpMax = 50
	}
	otpLimiter := limiter.New(limiter.Config{
		Max:          otpMax,
		Expiration:   1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string { return c.IP() },
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "too many OTP requests — please wait a minute",
			})
		},
	})

	referralLimiter := limiter.New(limiter.Config{
		Max:        3,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			if id, ok := c.Locals("userID").(int); ok {
				return fmt.Sprintf("referral:%d", id)
			}
			return "referral:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "too many referral code attempts — please wait a minute",
			})
		},
	})

	contactLimiter := limiter.New(limiter.Config{
		Max:        10,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			if id, ok := c.Locals("userID").(int); ok {
				return fmt.Sprintf("contact:%d", id)
			}
			return "contact:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "contact request rate limit reached — please wait a minute",
			})
		},
	})

	uploadLimiter := limiter.New(limiter.Config{
		Max:        20,
		Expiration: 1 * time.Hour,
		KeyGenerator: func(c *fiber.Ctx) string {
			if id, ok := c.Locals("userID").(int); ok {
				return fmt.Sprintf("upload:%d", id)
			}
			return "upload:" + c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "upload limit reached — max 20 images per hour",
			})
		},
	})

	// ── Public Routes ────────────────────────────────────────────────────────
	api.Get("/products", searchLimiter, d.MW.OptionalAuth, d.ProductHandler.List)
	api.Get("/products/search", searchLimiter, d.MW.OptionalAuth, d.ProductHandler.List)
	api.Get("/products/:id", d.MW.OptionalAuth, d.ProductHandler.Get)
	api.Get("/categories", d.ProductHandler.ListCategories)
	api.Get("/categories/roots", d.CategoryHandler.GetRoots)
	api.Get("/categories/tree", d.CategoryHandler.GetCategoryTree)
	api.Get("/categories/search", d.CategoryHandler.SearchCategories)
	api.Get("/categories/catalog", d.CategoryHandler.BrowseCatalog)
	api.Get("/categories/resolve", d.CategoryHandler.ResolveCategory)
	api.Get("/categories/intent", d.CategoryHandler.ResolveCategoryIntent)
	api.Get("/categories/popular", d.ProductHandler.PopularCategories)
	api.Get("/categories/check-slug", d.CategoryHandler.CheckSlug)
	api.Get("/categories/slug/:slug", d.CategoryHandler.GetCategoryBySlug)
	api.Get("/categories/:id/aliases", d.CategoryHandler.ListCategoryAliases)
	api.Get("/categories/:id", d.CategoryHandler.GetCategory)
	api.Get("/categories/:id/children", d.CategoryHandler.GetCategoryChildren)
	api.Get("/categories/:id/related", d.CategoryHandler.GetCategoryRelated)
	api.Get("/categories/:id/ancestors", d.CategoryHandler.GetCategoryBreadcrumbs)
	api.Get("/categories/:id/attributes", d.AttributeHandler.GetCategoryAttributes)

	// Universal Entity Intelligence Engine (Public)
	d.EntityHandler.RegisterRoutes(api)

	// Universal Classification (Public)
	api.Get("/classification/classify", d.ClassificationHandler.ClassifyListing)
	api.Post("/classification/classify", d.ClassificationHandler.ClassifyListing)
	api.Get("/classification/schemes", d.ClassificationHandler.ListSchemes)
	api.Get("/classification/schemes/:code", d.ClassificationHandler.GetScheme)
	api.Get("/classification/schemes/:code/tree", d.ClassificationHandler.GetTree)
	api.Get("/classification/schemes/:code/roots", d.ClassificationHandler.GetRoots)
	api.Get("/classification/placements/:id/breadcrumbs", d.ClassificationHandler.GetBreadcrumbs)
	api.Get("/classification/placements/:id", d.ClassificationHandler.GetPlacement)
	api.Get("/classification/placements/:id/children", d.ClassificationHandler.GetChildren)
	api.Get("/classification/placements/:id/attributes", d.ClassificationHandler.GetPlacementAttributes)
	api.Get("/classification/concepts", d.ClassificationHandler.SearchConcepts)
	api.Get("/classification/concepts/:id", d.ClassificationHandler.GetConcept)
	api.Get("/classification/concepts/:id/relationships", d.ClassificationHandler.GetRelationships)
	api.Get("/classification/relationship-types", d.ClassificationHandler.ListRelationshipTypes)
	api.Get("/classification/search", d.ClassificationHandler.SearchUniversal)

	api.Get("/attributes", d.AttributeHandler.ListAttributeDefinitions)
	api.Get("/products/:id/attributes", d.MW.OptionalAuth, d.AttributeHandler.GetProductAttributes)
	api.Post("/orders", publicLimiter, d.MW.OptionalAuth, d.SellerHandler.CreateOrder)
	api.Get("/fee-options", d.ProductHandler.FeeOptions)
	api.Get("/locations/regions", d.LocationHandler.ListRegions)
	api.Get("/locations/zones", d.LocationHandler.ListZones)
	api.Get("/locations/subcities", d.LocationHandler.ListSubcities)
	api.Get("/locations/woredas", d.LocationHandler.ListWoredas)
	api.Get("/locations/search", d.LocationHandler.SearchLocations)
	api.Post("/locations/reverse-geocode", d.LocationHandler.ReverseGeocode)
	api.Get("/locations/tree", d.LocationHandler.GetLocationTree)
	api.Get("/locations/children", d.LocationHandler.ListChildren)
	api.Get("/locations/search-hierarchy", d.LocationHandler.SearchHierarchy)
	api.Get("/locations/cities", d.LocationHandler.SearchCities)
	api.Get("/banners", d.BannerHandler.ListPublic)
	api.Get("/public/payment-settings", d.AdminHandler.GetPublicPaymentSettings)
	api.Get("/public/settings", d.AdminHandler.GetPublicSettings)
	api.Post("/reports", d.BuyerHandler.CreateAbuseReport)
	api.Post("/appeals", d.BuyerHandler.CreateAccountAppeal)
	api.Post("/contact", publicLimiter, d.BuyerHandler.SubmitContactMessage)
	api.Get("/public/promotion", d.AdminHandler.GetPublicPromotion)

	// ── HUNTIQ AI Marketplace Intelligence Route ──────────────────────
	aiLimiter := limiter.New(limiter.Config{
		Max:          30,
		Expiration:   1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string { return c.IP() },
		LimitReached: func(c *fiber.Ctx) error {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"success": false,
				"error":   "Too many AI inquiries. Please wait a moment before asking again.",
			})
		},
	})
	api.Post("/ai/chat", aiLimiter, d.MW.OptionalAuth, d.AIHandler.Chat)
	api.Post("/ai/translate", aiLimiter, d.MW.OptionalAuth, d.AIHandler.Translate)
	api.Get("/ai/health", d.AIHandler.Health)

	// ── Auth & Capabilities ──────────────────────────────────────────────────
	api.Post("/auth/otp/send", otpLimiter, d.AuthHandler.SendOTP)
	api.Post("/auth/otp/verify", otpLimiter, d.AuthHandler.VerifyOTP)
	api.Post("/auth/otp/login", authLimiter, d.AuthHandler.OTPLogin)
	api.Post("/auth/demand", d.MW.RequireAuth, d.AuthHandler.SetDemand)
	api.Post("/auth/register", authLimiter, d.AuthHandler.UnifiedRegister)
	api.Post("/auth/login", authLimiter, d.AuthHandler.UnifiedLogin)
	api.Post("/auth/refresh", authLimiter, d.AuthHandler.Refresh)
	api.Post("/auth/logout", d.AuthHandler.Logout)
	api.Post("/auth/logout-all", d.MW.RequireAuth, d.AuthHandler.LogoutAll)
	api.Get("/auth/me", d.MW.RequireAuth, d.AuthHandler.GetMe)
	api.Get("/auth/capabilities", d.MW.RequireAuth, d.AuthHandler.GetCapabilities)
	api.Post("/auth/capabilities/activate", d.MW.RequireAuth, d.AuthHandler.ActivateCapability)
	api.Post("/auth/forgot-password", authLimiter, d.AuthHandler.UnifiedForgotPassword)
	api.Post("/auth/verify-recovery-otp", authLimiter, d.AuthHandler.VerifyRecoveryOTP)
	api.Post("/auth/reset-password", authLimiter, d.AuthHandler.UnifiedResetPassword)

	// ── National Identity Verification (Official NIDP Adapter & Phone Reconciliation) ──
	api.Post("/identity/verify", d.MW.RequireAuth, d.IdentityHandler.VerifyIdentity)
	api.Get("/identity/status", d.MW.RequireAuth, d.IdentityHandler.GetMyIdentityStatus)
	api.Post("/identity/callback", d.MembershipHandler.NIDPCallback)
	api.Post("/identity/otp/verify", otpLimiter, d.MW.RequireAuth, d.MembershipHandler.VerifyNationalIDOTP)
	api.Post("/identity/reconciliation/verify", otpLimiter, d.MW.RequireAuth, d.MembershipHandler.VerifyPhoneReconciliation)

	// ── Centralized Entitlements, Progressive Membership (NORMAL -> GOLD -> PREMIUM -> ULTRA) & Profile Display Name ──
	api.Get("/membership/plans", d.MembershipHandler.ListPlans)
	api.Get("/entitlements/me", d.MW.RequireAuth, d.MembershipHandler.GetMyEntitlements)
	api.Put("/profile/display-name", d.MW.RequireAuth, d.MembershipHandler.UpdateDisplayName)
	api.Put("/membership/badge-visibility", d.MW.RequireAuth, d.MembershipHandler.SetBadgeVisibility)
	api.Get("/contact-preferences", d.MW.RequireAuth, d.ContactPrivacyHandler.GetPreferences)
	api.Put("/contact-preferences", d.MW.RequireAuth, d.ContactPrivacyHandler.SetPreferences)
	api.Post("/contact-requests", d.MW.RequireAuth, contactLimiter, d.ContactPrivacyHandler.RequestPhone)
	api.Get("/contact-requests/incoming", d.MW.RequireAuth, d.ContactPrivacyHandler.Incoming)
	api.Get("/contact-requests/mine", d.MW.RequireAuth, d.ContactPrivacyHandler.Mine)
	api.Put("/contact-requests/:id/decision", d.MW.RequireAuth, contactLimiter, d.ContactPrivacyHandler.Resolve)
	api.Get("/contact-requests/:id/phone", d.MW.RequireAuth, contactLimiter, d.ContactPrivacyHandler.Phone)
	api.Post("/membership/upgrades", d.MW.RequireAuth, d.MembershipHandler.InitiateUpgrade)
	api.Get("/membership/upgrades", d.MW.RequireAuth, d.MembershipHandler.ListMyUpgrades)
	api.Post("/membership/upgrades/:uid/cancel", d.MW.RequireAuth, d.MembershipHandler.CancelUpgrade)

	// ── ULTRA Enterprise Workspaces, Domains, Staff, API Keys, Webhooks, CRM, Billing, Delivery & Audit ──
	ultra := api.Group("/ultra", d.MW.RequireAuth)
	ultra.Get("/workspaces", d.UltraHandler.ListWorkspaces)
	ultra.Post("/workspaces", d.UltraHandler.CreateWorkspace)
	ultra.Get("/workspaces/:id/domains", d.UltraHandler.ListDomains)
	ultra.Post("/workspaces/:id/domains", d.UltraHandler.AddDomain)
	ultra.Post("/workspaces/:id/domains/:domainId/verify", d.UltraHandler.VerifyDomain)
	ultra.Get("/workspaces/:id/staff", d.UltraHandler.ListStaff)
	ultra.Post("/workspaces/:id/staff", d.UltraHandler.AddStaff)
	ultra.Delete("/workspaces/:id/staff/:userId", d.UltraHandler.RevokeStaff)
	ultra.Get("/workspaces/:id/api-keys", d.UltraHandler.ListAPIKeys)
	ultra.Post("/workspaces/:id/api-keys", d.UltraHandler.CreateAPIKey)
	ultra.Delete("/workspaces/:id/api-keys/:keyId", d.UltraHandler.RevokeAPIKey)
	ultra.Get("/workspaces/:id/webhooks", d.UltraHandler.ListWebhooks)
	ultra.Post("/workspaces/:id/webhooks", d.UltraHandler.CreateWebhook)
	ultra.Get("/workspaces/:id/payment-requests", d.UltraHandler.ListPaymentRequests)
	ultra.Post("/workspaces/:id/payment-requests", d.UltraHandler.CreatePaymentRequest)
	ultra.Get("/workspaces/:id/delivery-integrations", d.UltraHandler.ListDeliveryIntegrations)
	ultra.Post("/workspaces/:id/delivery-integrations", d.UltraHandler.CreateDeliveryIntegration)
	ultra.Get("/workspaces/:id/crm", d.UltraHandler.ListCRMCustomers)
	ultra.Post("/workspaces/:id/crm", d.UltraHandler.CreateCRMCustomer)
	ultra.Get("/workspaces/:id/automations", d.UltraHandler.ListAutomations)
	ultra.Post("/workspaces/:id/automations", d.UltraHandler.CreateAutomation)
	ultra.Get("/workspaces/:id/audit-logs", d.UltraHandler.ListAuditLogs)

	// ── Business & Government Organizations ─────────────────────────────────
	api.Post("/organizations", d.MW.RequireAuth, d.OrganizationHandler.RegisterOrganization)
	api.Get("/organizations/me", d.MW.RequireAuth, d.OrganizationHandler.GetMyOrganization)
	api.Get("/organizations/me/members", d.MW.RequireAuth, d.OrganizationHandler.ListMyMembers)
	api.Post("/organizations/me/members", d.MW.RequireAuth, d.OrganizationHandler.AddMember)
	api.Put("/organizations/me/members/:memberId", d.MW.RequireAuth, d.OrganizationHandler.UpdateMemberRole)
	api.Delete("/organizations/me/members/:memberId", d.MW.RequireAuth, d.OrganizationHandler.RemoveMember)

	api.Post("/seller/register", authLimiter, d.AuthHandler.Register)
	api.Post("/seller/login", authLimiter, d.AuthHandler.Login)
	api.Post("/seller/check", authLimiter, d.AuthHandler.CheckSellerExists)
	api.Post("/seller/forgot-password", authLimiter, d.AuthHandler.SellerForgotPassword)
	api.Post("/seller/reset-password", authLimiter, d.AuthHandler.SellerResetPassword)
	api.Post("/buyer/register", authLimiter, d.AuthHandler.BuyerRegister)
	api.Post("/buyer/login", authLimiter, d.AuthHandler.BuyerLogin)
	api.Post("/buyer/check", authLimiter, d.AuthHandler.CheckBuyerExists)
	api.Post("/buyer/forgot-password", authLimiter, d.AuthHandler.BuyerForgotPassword)
	api.Post("/buyer/reset-password", authLimiter, d.AuthHandler.BuyerResetPassword)
	api.Post("/admin/login", authLimiter, d.AuthHandler.AdminLogin)
	api.Post("/admin/login/verify", otpLimiter, d.AuthHandler.AdminLoginVerifyOTP)
	api.Post("/admin/forgot-password", authLimiter, d.AuthHandler.AdminForgotPassword)
	api.Post("/admin/reset-password", authLimiter, d.AuthHandler.AdminResetPassword)

	// ── WebAuthn Passkeys ───────────────────────────────────────────────────
	api.Post("/admin/passkeys/login/begin", d.AdminAuthHandler.BeginLogin)
	api.Post("/admin/auth/passkey/login/begin", d.AdminAuthHandler.BeginLogin)
	api.Post("/admin/passkeys/login/finish", d.AdminAuthHandler.FinishLogin)
	api.Post("/admin/auth/passkey/login/verify", d.AdminAuthHandler.FinishLogin)
	api.Post("/admin/passkeys/register/begin", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.BeginRegistration)
	api.Post("/admin/auth/passkey/register/begin", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.BeginRegistration)
	api.Post("/admin/passkeys/register/finish", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.FinishRegistration)
	api.Post("/admin/auth/passkey/register/verify", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.FinishRegistration)
	api.Get("/admin/passkeys", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.ListPasskeys)
	api.Get("/admin/auth/passkey/list", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.ListPasskeys)
	api.Delete("/admin/passkeys/:id", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.RevokePasskey)
	api.Delete("/admin/auth/passkey/:id", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.RevokePasskey)
	api.Post("/admin/reauth/begin", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.BeginReauth)
	api.Post("/admin/reauth/finish", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.FinishReauth)
	api.Post("/admin/auth/reauth", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.ReauthPassword)
	api.Post("/admin/logout", d.MW.RequireAuth, middleware.RequireRole("admin"), d.AdminAuthHandler.Logout)
	api.Post("/admin/auth/session/revoke", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminAuthHandler.RevokeSessionEndpoint)

	// ── Seller Routes ────────────────────────────────────────────────────────
	seller := api.Group("/seller", d.MW.RequireAuth, middleware.RequireRole("seller"))
	seller.Get("/stats", d.SellerHandler.GetStats)
	seller.Get("/fee-preview", d.ProductHandler.FeePreview)
	seller.Get("/upload-eligibility", d.ProductHandler.UploadEligibility)
	seller.Get("/products", d.ProductHandler.SellerList)
	seller.Get("/products/detailed", d.SellerHandler.ListProductsDetailed)
	seller.Post("/products", d.ProductHandler.SellerCreate)
	seller.Put("/products/:id", d.ProductHandler.SellerUpdate)
	seller.Put("/products/:id/availability", d.ProductHandler.SetAvailability)
	seller.Delete("/products/:id", d.SellerHandler.DeleteProduct)
	seller.Get("/transactions", d.MW.RequireSellerTier("gold"), d.SellerHandler.ListTransactions)
	seller.Get("/orders", d.MW.RequireSellerTier("gold"), d.SellerHandler.ListOrders)
	seller.Put("/orders/:id", d.MW.RequireSellerTier("gold"), d.SellerHandler.UpdateOrder)
	seller.Get("/profile", d.SellerHandler.GetProfile)
	seller.Put("/profile", d.SellerHandler.UpdateProfile)
	seller.Put("/preference", d.SellerHandler.UpdatePreference)
	seller.Put("/password", d.AuthHandler.SellerChangePassword)
	seller.Post("/listing-fee", d.SellerHandler.PayListingFee)
	seller.Post("/upgrade-tier", d.SellerHandler.RequestUpgrade)
	seller.Get("/upgrade-tier", d.SellerHandler.GetUpgradeRequests)
	seller.Get("/notifications", d.SellerHandler.ListNotifications)
	seller.Put("/notifications/:id/read", d.SellerHandler.MarkNotificationRead)
	seller.Get("/referral", d.ReferralHandler.GetSellerStats)
	seller.Get("/referral/commissions", d.ReferralHandler.GetCommissions)
	seller.Post("/referral/accept", referralLimiter, d.ReferralHandler.AcceptInvitation)
	seller.Get("/referral/balance", d.ReferralHandler.GetBalance)
	seller.Post("/referral/withdraw", d.ReferralHandler.RequestWithdrawal)
	seller.Get("/referral/withdrawals", d.ReferralHandler.GetMyWithdrawals)
	seller.Post("/products/:id/attributes", d.AttributeHandler.SetProductAttributes)
	seller.Get("/verification/documents", d.SellerHandler.ListVerificationDocuments)
	seller.Post("/verification/documents", d.SellerHandler.UploadVerificationDocument)
	seller.Post("/refunds", d.SellerHandler.CreateRefundRequest)

	api.Post("/upload/image", d.MW.RequireAuth, uploadLimiter, handlers.UploadImage)
	api.Post("/upload/image-url", d.MW.RequireAuth, uploadLimiter, d.UploadHandler.ImportImageFromURL)
	api.Put("/auth/change-password", d.MW.RequireAuth, authLimiter, d.AuthHandler.SellerChangePassword)
	api.Post("/transactions", d.MW.RequireAuth, middleware.RequireRole("seller"), authLimiter, d.TransactionHandler.Create)

	// ── Unified FinTech Payments & Membership Upgrades ─────────────────────────
	api.Get("/payments/pricing", d.PaymentHandler.GetPricing)
	api.Get("/payments/upgrade-requirements", d.MW.RequireAuth, d.PaymentHandler.GetUpgradeRequirements)
	api.Post("/payments/checkout", d.MW.RequireAuth, d.PaymentHandler.Checkout)
	api.Get("/payments/orders/:orderId", d.MW.RequireAuth, d.PaymentHandler.GetOrder)
	api.Post("/payments/orders/:orderId/verification-reference", d.MW.RequireAuth, d.PaymentHandler.SubmitPaymentReference)
	api.Get("/payments/orders/:orderId/verification-reference", d.MW.RequireAuth, d.PaymentHandler.GetMyPaymentVerificationCase)
	api.Post("/payments/verify/:orderId", d.MW.RequireAuth, d.PaymentHandler.VerifyOrder)
	api.Post("/payments/demo/simulate", d.MW.RequireAuth, d.PaymentHandler.SimulateDemoOutcome)
	api.Post("/payments/webhook/:provider", d.PaymentHandler.Webhook)
	api.Post("/membership/otp/send", d.MW.RequireAuth, d.PaymentHandler.SendMembershipOTP)
	api.Post("/membership/otp/verify", d.MW.RequireAuth, d.PaymentHandler.VerifyMembershipOTP)

	// ── Financial Wallet & Telebirr Payments ──────────────────────────────────
	api.Get("/wallet", d.MW.RequireAuth, d.WalletHandler.GetMyWallet)
	api.Get("/wallet/ledger", d.MW.RequireAuth, d.WalletHandler.GetMyLedger)
	api.Get("/referrals/token-link", d.MW.RequireAuth, d.WalletHandler.GetMyReferralLink)
	api.Post("/referrals/click", d.WalletHandler.TrackReferralClick)
	api.Post("/telebirr/webhook", d.TelebirrHandler.HandleWebhook)
	api.Get("/telebirr/orders/:outTradeNo", d.TelebirrHandler.GetOrderStatus)
	api.Post("/telebirr/orders", d.MW.RequireAuth, d.TelebirrHandler.CreateOrder)
	api.Get("/telebirr/my-orders", d.MW.RequireAuth, d.TelebirrHandler.GetUserOrders)

	// ── Buyer Routes ─────────────────────────────────────────────────────────
	buyer := api.Group("/buyer", d.MW.RequireAuth, middleware.RequireRole("buyer"))
	buyer.Post("/upgrade-tier", d.BuyerHandler.UpgradeTier)
	buyer.Get("/upgrade-tier", d.BuyerHandler.GetUpgradeRequests)
	buyer.Get("/profile", d.BuyerHandler.GetProfile)
	buyer.Put("/profile", d.BuyerHandler.UpdateProfile)
	buyer.Get("/orders", d.BuyerHandler.GetOrders)
	buyer.Put("/orders/:id", d.BuyerHandler.CancelOrder)
	buyer.Put("/password", d.BuyerHandler.ChangePassword)
	buyer.Get("/notifications", d.BuyerHandler.ListNotifications)
	buyer.Put("/notifications/:id/read", d.BuyerHandler.MarkNotificationRead)
	buyer.Get("/referral", d.ReferralHandler.GetBuyerStats)
	buyer.Get("/referral/commissions", d.ReferralHandler.GetCommissions)
	buyer.Post("/referral/accept", referralLimiter, d.ReferralHandler.AcceptInvitation)
	buyer.Get("/referral/balance", d.ReferralHandler.GetBalance)
	buyer.Post("/referral/withdraw", d.ReferralHandler.RequestWithdrawal)
	buyer.Get("/referral/withdrawals", d.ReferralHandler.GetMyWithdrawals)
	buyer.Post("/refunds", d.BuyerHandler.CreateRefundRequest)

	// ── Admin Routes ─────────────────────────────────────────────────────────
	// Keep self-permission discovery available to the restricted first-passkey
	// enrollment session; the handler returns no permissions for that session.
	api.Get("/admin/me/permissions", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.AdminHandler.GetMyPermissions)
	admin := api.Group("/admin", d.MW.RequireAuth, middleware.RequireRole("admin"), d.MW.RequireAdminPasskeySession, d.MW.RequireAdminScope, d.MW.RequireAdminGeographicAuthorization)
	admin.Get("/me", d.AdminHandler.GetMe)
	admin.Put("/password", d.AdminHandler.ChangePassword)
	if d.Config != nil && d.Config.DevMode && d.Config.EnableDevelopmentOTPConsole {
		admin.Get("/development/test-accounts", d.MW.RequirePermission("development.otp.generate"), d.AuthHandler.ListDevelopmentTestAccounts)
		admin.Post("/development/otp", d.MW.RequirePermission("development.otp.generate"), d.AuthHandler.GenerateDevelopmentOTP)
		admin.Get("/development/otp", d.MW.RequirePermission("development.otp.generate"), d.AuthHandler.GetDevelopmentOTP)
		admin.Get("/development/otp/history", d.MW.RequirePermission("development.otp.generate"), d.AuthHandler.ListDevelopmentOTPHistory)
		admin.Delete("/development/otp/:userID", d.MW.RequirePermission("development.otp.generate"), d.AuthHandler.InvalidateDevelopmentOTP)
	}
	if d.Config != nil && d.Config.DevMode && d.Config.EnableDevelopmentPaymentSimulator {
		admin.Get("/development/payments", d.MW.RequirePermission("development.payment.approve"), d.PaymentHandler.AdminListDevelopmentPayments)
		admin.Post("/development/payments/:orderID/decision", d.MW.RequirePermission("development.payment.approve"), d.PaymentHandler.AdminDecideDevelopmentPayment)
	}

	// Multi-Computer Device Identity Governance
	admin.Get("/devices", d.AdminAuthHandler.ListDevices)
	admin.Post("/devices/register", d.AdminAuthHandler.RegisterDevice)
	admin.Delete("/devices/:id", d.AdminAuthHandler.RevokeDevice)

	// Central high-risk approval records. Domain actions still validate and
	// consume the approval in their own transactional handler before execution.
	admin.Get("/approval-policies", d.MW.RequireAnyPermission("admin.approvals.view", "admin.approvals.request"), d.AdminApprovalHandler.Policies)
	admin.Get("/approvals", d.MW.RequireAnyPermission("admin.approvals.view", "admin.approvals.request"), d.AdminApprovalHandler.List)
	admin.Post("/approvals", d.MW.RequirePermission("admin.approvals.request"), d.AdminApprovalHandler.Create)
	admin.Post("/approvals/:id/decisions", d.MW.RequirePermission("admin.approvals.decide"), d.AdminApprovalHandler.Decide)

	admin.Get("/products/pending", d.MW.RequirePermission("pending"), d.AdminHandler.ListPending)
	admin.Get("/products", d.MW.RequirePermission("products"), d.AdminHandler.ListAllProducts)
	admin.Put("/products/:id/review", d.MW.RequirePermission("pending"), d.AdminHandler.ReviewProduct)
	admin.Delete("/products/:id", d.MW.RequirePermission("products"), d.AdminHandler.DeleteProduct)

	admin.Get("/sellers", d.MW.RequirePermission("sellers"), d.AdminHandler.ListSellers)
	admin.Put("/sellers/:id/active", d.MW.RequirePermission("sellers"), d.AdminHandler.SetSellerActive)

	admin.Get("/locations", d.MW.RequirePermission("locations"), d.AdminHandler.ListLocations)
	admin.Post("/locations", d.MW.RequirePermission("locations"), d.AdminHandler.AddLocation)
	admin.Put("/locations/:id", d.MW.RequirePermission("locations"), d.AdminHandler.UpdateLocation)
	admin.Delete("/locations/:id", d.MW.RequirePermission("locations"), d.AdminHandler.DeleteLocation)

	admin.Get("/location-hierarchy", d.MW.RequirePermission("locations"), d.LocationHandler.AdminListLocations)
	admin.Get("/location-hierarchy/:id", d.MW.RequirePermission("locations"), d.LocationHandler.AdminGetLocation)
	admin.Post("/location-hierarchy", d.MW.RequirePermission("locations"), d.LocationHandler.AdminCreateLocation)
	admin.Put("/location-hierarchy/:id", d.MW.RequirePermission("locations"), d.LocationHandler.AdminUpdateLocation)
	admin.Delete("/location-hierarchy/:id", d.MW.RequirePermission("locations"), d.LocationHandler.AdminDeleteLocation)
	admin.Post("/location-hierarchy/import", d.MW.RequirePermission("locations"), d.LocationHandler.AdminImportLocations)
	admin.Post("/location-hierarchy/test-geocode", d.MW.RequirePermission("locations"), d.LocationHandler.ReverseGeocode)

	admin.Get("/analytics/overview", d.MW.RequirePermission("analytics"), d.AdminHandler.AnalyticsOverview)
	admin.Get("/analytics/heatmap", d.MW.RequirePermission("analytics"), d.AdminHandler.AnalyticsHeatmap)
	admin.Get("/analytics/monthly", d.MW.RequirePermission("analytics"), d.AdminHandler.AnalyticsMonthly)
	admin.Get("/analytics/gantt", d.MW.RequirePermission("analytics"), d.AdminHandler.AnalyticsGantt)
	admin.Get("/analytics/fee-revenue", d.MW.RequireAnyPermission("analytics", "finance", "profit"), d.AdminHandler.AnalyticsFeeRevenue)

	admin.Get("/transactions", d.MW.RequirePermission("transactions"), d.AdminHandler.ListTransactions)
	admin.Put("/transactions/:id/status", d.MW.RequirePermission("transactions"), d.TransactionHandler.UpdateStatus)

	admin.Get("/profit/summary", d.MW.RequirePermission("profit"), d.AdminHandler.ProfitSummary)
	admin.Get("/profit/by-tier", d.MW.RequirePermission("profit"), d.AdminHandler.ProfitByTier)
	admin.Get("/profit/monthly", d.MW.RequirePermission("profit"), d.AdminHandler.ProfitMonthly)
	admin.Get("/profit/weekly", d.MW.RequirePermission("profit"), d.AdminHandler.ProfitWeekly)
	admin.Get("/profit/annual", d.MW.RequirePermission("profit"), d.AdminHandler.ProfitAnnual)

	financeView := d.MW.RequireAnyPermission("profit", "finance", "finance:view")
	financeManage := d.MW.RequireAnyPermission("finance:manage", "finance_manage")
	admin.Get("/finance/forecast", financeView, d.FPAHandler.GetForecast)
	admin.Get("/finance/scenarios", financeView, d.FPAHandler.GetScenarios)
	admin.Get("/finance/capacity-20m", financeView, d.FPAHandler.GetCapacityPlanning20M)
	admin.Get("/finance/tax-rules", financeView, d.FPAHandler.GetTaxRules)
	admin.Get("/finance/actuals", financeView, d.FPAHandler.GetActuals)
	admin.Get("/finance/audit-logs", financeView, d.FPAHandler.GetAuditLogs)
	admin.Put("/finance/assumptions", financeManage, d.FPAHandler.UpdateAssumptions)
	admin.Post("/finance/assumptions/reset", financeManage, d.FPAHandler.ResetAssumptions)
	admin.Get("/finance/export", financeView, d.FPAHandler.ExportForecast)

	admin.Get("/fee-payments/pending", d.MW.RequireAnyPermission("products", "transactions", "pending"), d.AdminHandler.ListPendingFeePayments)
	admin.Put("/fee-payments/:id/verify", d.MW.RequireAnyPermission("products", "transactions", "pending"), d.AdminHandler.VerifyListingFeePayment)
	admin.Put("/fee-payments/:id/reject", d.MW.RequireAnyPermission("products", "transactions", "pending"), d.AdminHandler.RejectListingFeePayment)

	admin.Get("/settings", d.MW.RequirePermission("settings"), d.AdminHandler.GetSettings)
	admin.Put("/settings", d.MW.RequirePermission("settings"), d.AdminHandler.UpdateSettings)
	admin.Put("/settings/with-reason", d.MW.RequirePermission("settings"), d.AdminHandler.UpdateSettingsWithReason)
	admin.Get("/settings/log", d.MW.RequirePermission("settings"), d.AdminHandler.SettingsChangeLog)

	admin.Post("/users/:id/warn", d.MW.RequirePermission("sellers"), d.AdminHandler.IssueWarning)
	admin.Put("/users/:id/ban", middleware.RequirePlatformOwner, d.AdminHandler.BanUser)
	admin.Get("/system/health", d.MW.RequireAnyPermission("operations", "settings"), d.AdminHandler.SystemHealth)
	admin.Post("/system/health/repair", middleware.RequirePlatformAdmin, d.AdminHandler.RepairSystemHealth)

	admin.Get("/notifications", d.MW.RequirePermission("notifications"), d.AdminHandler.ListNotifications)
	admin.Put("/notifications/:id/read", d.MW.RequirePermission("notifications"), d.AdminHandler.MarkNotificationRead)
	admin.Post("/notifications", d.MW.RequirePermission("notifications"), d.AdminHandler.CreateNotification)

	admin.Get("/categories", d.MW.RequirePermission("categories"), d.AdminHandler.ListCategories)
	admin.Get("/category-hierarchy", d.MW.RequirePermission("categories"), d.CategoryHandler.ListCategories)
	admin.Get("/category-hierarchy/:id/stats", d.MW.RequirePermission("categories"), d.CategoryHandler.GetCategoryStats)
	admin.Post("/category-hierarchy", d.MW.RequirePermission("categories"), d.CategoryHandler.CreateCategory)
	admin.Put("/category-hierarchy/:id", d.MW.RequirePermission("categories"), d.CategoryHandler.UpdateCategory)
	admin.Put("/category-hierarchy/:id/status", d.MW.RequirePermission("categories"), d.CategoryHandler.SetCategoryStatus)
	admin.Put("/category-hierarchy/:id/reorder", d.MW.RequirePermission("categories"), d.CategoryHandler.ReorderCategory)
	admin.Delete("/category-hierarchy/:id", d.MW.RequirePermission("categories"), d.CategoryHandler.DeleteCategory)

	admin.Get("/classification/schemes", d.MW.RequirePermission("categories"), d.ClassificationHandler.ListSchemes)
	admin.Post("/classification/schemes", d.MW.RequirePermission("categories"), d.ClassificationHandler.CreateScheme)
	admin.Put("/classification/schemes/:id", d.MW.RequirePermission("categories"), d.ClassificationHandler.UpdateScheme)
	admin.Post("/classification/placements", d.MW.RequirePermission("categories"), d.ClassificationHandler.CreatePlacement)
	admin.Put("/classification/placements/:id", d.MW.RequirePermission("categories"), d.ClassificationHandler.UpdatePlacement)
	admin.Put("/classification/placements/:id/move", d.MW.RequirePermission("categories"), d.ClassificationHandler.MovePlacement)
	admin.Delete("/classification/placements/:id", d.MW.RequirePermission("categories"), d.ClassificationHandler.DeletePlacement)
	admin.Post("/classification/concepts", d.MW.RequirePermission("categories"), d.ClassificationHandler.CreateConcept)
	admin.Put("/classification/concepts/:id", d.MW.RequirePermission("categories"), d.ClassificationHandler.UpdateConcept)
	admin.Post("/classification/concepts/check-duplicates", d.MW.RequirePermission("categories"), d.ClassificationHandler.CheckDuplicateCandidates)
	admin.Post("/classification/relationships", d.MW.RequirePermission("categories"), d.ClassificationHandler.CreateRelationship)
	admin.Delete("/classification/relationships/:id", d.MW.RequirePermission("categories"), d.ClassificationHandler.DeleteRelationship)
	admin.Post("/classification/placements/:id/attributes", d.MW.RequirePermission("categories"), d.ClassificationHandler.SaveAttributeRule)
	admin.Delete("/classification/attribute-rules/:id", d.MW.RequirePermission("categories"), d.ClassificationHandler.DeleteAttributeRule)
	admin.Get("/classification/impact-analysis", d.MW.RequirePermission("categories"), d.ClassificationHandler.AnalyzeImpact)
	admin.Get("/classification/audit-logs", d.MW.RequireAnyPermission("logs", "categories"), d.ClassificationHandler.ListAuditLogs)

	admin.Get("/attributes", d.MW.RequirePermission("categories"), d.AttributeHandler.ListAttributeDefinitions)
	admin.Post("/attributes", d.MW.RequirePermission("categories"), d.AttributeHandler.CreateAttributeDefinition)
	admin.Post("/categories/:id/aliases", d.MW.RequirePermission("categories"), d.CategoryHandler.AddCategoryAlias)
	admin.Delete("/categories/:id/aliases/:alias_id", d.MW.RequirePermission("categories"), d.CategoryHandler.DeleteCategoryAlias)
	admin.Post("/categories/:id/attributes", d.MW.RequirePermission("categories"), d.AttributeHandler.AssignAttributeToCategory)
	admin.Delete("/categories/:id/attributes/:attribute_id", d.MW.RequirePermission("categories"), d.AttributeHandler.RemoveAttributeFromCategory)

	// Master Data Management (Locations & Categories JSON Exchange Architecture)
	admin.Get("/masterdata/status", d.MW.RequireAnyPermission("locations", "categories"), d.MasterDataHandler.GetStatus)
	admin.Post("/masterdata/validate", d.MW.RequireAnyPermission("locations", "categories"), d.MasterDataHandler.ValidatePayload)
	admin.Post("/masterdata/import/locations", d.MW.RequirePermission("locations"), d.MasterDataHandler.ImportLocations)
	admin.Post("/masterdata/import/categories", d.MW.RequirePermission("categories"), d.MasterDataHandler.ImportCategories)
	admin.Get("/masterdata/export/locations", d.MW.RequirePermission("locations"), d.MasterDataHandler.ExportLocations)
	admin.Get("/masterdata/export/categories", d.MW.RequirePermission("categories"), d.MasterDataHandler.ExportCategories)

	admin.Get("/admins", middleware.RequireExplicitAdminRole(
		models.RolePlatformOwner, models.LegacyRoleSuper,
		models.RoleCISO, models.RoleSecurityAdmin,
		models.RoleOperationsAdmin, models.RolePlatformAdmin,
		models.RoleFinanceDirector, models.RoleVIPAccountDirector,
	), d.AdminHandler.ListAdmins)
	admin.Post("/admins", middleware.RequireExplicitAdminRole(
		models.RolePlatformOwner, models.LegacyRoleSuper,
		models.RoleCISO, models.RoleSecurityAdmin,
		models.RoleOperationsAdmin, models.RolePlatformAdmin,
		models.RoleFinanceDirector, models.RoleVIPAccountDirector,
	), d.AdminHandler.CreateAdmin)
	admin.Get("/role-permission-defaults", middleware.RequirePlatformOwner, d.AdminHandler.GetAdminRolePermissionDefaults)
	admin.Put("/admins/:id/role", middleware.RequirePlatformOwner, d.AdminHandler.UpdateAdminRole)
	admin.Put("/admins/:id/scope", middleware.RequirePlatformOwner, d.AdminHandler.UpdateAdminScope)
	admin.Delete("/admins/:id", middleware.RequirePlatformOwner, d.AdminHandler.DeleteAdmin)
	admin.Get("/admins/:id/permissions", middleware.RequirePlatformOwner, d.AdminHandler.GetAdminPermissions)
	admin.Put("/admins/:id/permissions", middleware.RequirePlatformOwner, d.AdminHandler.SetAdminPermissions)

	// ── Admin Hierarchy & Regional Scoping ────────────────────────────────────
	admin.Get("/hierarchy/regions", d.AdminHandler.GetMyAdminScope)
	admin.Get("/hierarchy/regions/:region/check", d.AdminHandler.CheckMyRegionScope)
	admin.Put("/hierarchy/regions", middleware.RequirePlatformOwner, d.AdminHandler.UpdateAdminScope)

	admin.Get("/banners", d.MW.RequirePermission("banners"), d.BannerHandler.ListAll)
	admin.Post("/banners", d.MW.RequirePermission("banners"), d.BannerHandler.Create)
	admin.Put("/banners/:id", d.MW.RequirePermission("banners"), d.BannerHandler.Update)
	admin.Delete("/banners/:id", d.MW.RequirePermission("banners"), d.BannerHandler.Delete)

	admin.Get("/logs", d.MW.RequireAnyPermission("logs"), d.AdminHandler.ListAdminLogs)
	admin.Get("/activity-logs", d.MW.RequireAnyPermission("logs"), d.AuthHandler.ListActivityLogs)

	// ── Enterprise Sub-Security Separation & Real-Time Telemetry ──────────────
	admin.Get("/security/telemetry/me", d.AdminHandler.GetSecurityTelemetryMe)
	admin.Get("/security/active-sessions", d.MW.RequireAnyPermission("trust_safety", "logs", "security", "operations"), d.AdminHandler.GetActiveAdminSessions)
	admin.Post("/security/sessions/:id/revoke", d.MW.RequireAnyPermission("trust_safety", "logs", "security"), d.AdminHandler.RevokeAdminSession)
	admin.Get("/security/zones", d.MW.RequireAnyPermission("trust_safety", "logs", "security"), d.AdminHandler.ListSecurityZones)
	admin.Post("/security/zones/assign", middleware.RequireSecurityAdmin, d.AdminHandler.AssignSecurityZone)
	admin.Post("/security/zones/revoke", middleware.RequireSecurityAdmin, d.AdminHandler.RevokeSecurityZone)

	admin.Put("/users/:id/seller-tier", d.MW.RequireAnyPermission("seller_upgrades", "buyer_upgrades"), d.AdminHandler.SetSellerTier)
	admin.Put("/users/:id/buyer-tier", d.MW.RequireAnyPermission("seller_upgrades", "buyer_upgrades"), d.AdminHandler.SetBuyerTier)
	admin.Get("/users/:id/tier-history", d.MW.RequirePermission("premium_users"), d.AdminHandler.GetTierHistory)
	admin.Get("/premium-users", d.MW.RequirePermission("premium_users"), d.AdminHandler.ListPremiumUsers)

	admin.Get("/upgrade-requests", d.MW.RequirePermission("seller_upgrades"), d.AdminHandler.ListUpgradeRequests)
	admin.Put("/upgrade-requests/:id/approve", d.MW.RequirePermission("seller_upgrades"), d.AdminHandler.ApproveUpgradeRequest)
	admin.Put("/upgrade-requests/:id/reject", d.MW.RequirePermission("seller_upgrades"), d.AdminHandler.RejectUpgradeRequest)

	admin.Get("/buyer-upgrade-requests", d.MW.RequirePermission("buyer_upgrades"), d.AdminHandler.ListBuyerUpgradeRequests)
	admin.Put("/buyer-upgrade-requests/:id/approve", d.MW.RequirePermission("buyer_upgrades"), d.AdminHandler.ApproveBuyerUpgradeRequest)
	admin.Put("/buyer-upgrade-requests/:id/reject", d.MW.RequirePermission("buyer_upgrades"), d.AdminHandler.RejectBuyerUpgradeRequest)

	admin.Get("/categories/popularity", d.MW.RequirePermission("category_trends"), d.AdminHandler.CategoryPopularity)
	admin.Get("/referral/overview", d.MW.RequirePermission("referrals"), d.ReferralHandler.AdminOverview)
	admin.Get("/referral/list", d.MW.RequirePermission("referrals"), d.ReferralHandler.AdminList)
	admin.Put("/referral/users/:id/suspend", d.MW.RequireAnyPermission("referrals", "trust_safety"), d.ReferralHandler.AdminSetSuspended)
	admin.Put("/referral/users/:id/block", d.MW.RequireAnyPermission("referrals", "trust_safety"), d.ReferralHandler.AdminSetBlocked)
	admin.Get("/referral/withdrawals", d.MW.RequirePermissionOrSuper("withdrawals"), d.ReferralHandler.AdminListWithdrawals)
	admin.Put("/referral/withdrawals/:id/approve", d.MW.RequirePermissionOrSuper("withdrawals"), d.ReferralHandler.AdminApproveWithdrawal)
	admin.Put("/referral/withdrawals/:id/reject", d.MW.RequirePermissionOrSuper("withdrawals"), d.ReferralHandler.AdminRejectWithdrawal)
	admin.Put("/referral/withdrawals/:id/paid", d.MW.RequirePermissionOrSuper("withdrawals"), d.ReferralHandler.AdminMarkWithdrawalPaid)

	// ── Financial Ledger Governance & SMS Audit ──────────────────────────────
	admin.Get("/financial/ledger", d.MW.RequireAnyPermission("finance", "analytics"), d.AdminFinancialHandler.GetLedgerAuditTrail)
	admin.Get("/referral/policy", d.MW.RequireAnyPermission("finance", "finance:view", "referrals"), d.AdminFinancialHandler.GetRewardPolicy)
	admin.Put("/referral/policy", d.MW.RequireAnyPermission("finance:manage", "platform_owner"), middleware.RequirePortal("executive"), d.AdminFinancialHandler.UpdateRewardPolicy)
	admin.Get("/sms/logs", d.MW.RequireAnyPermission("logs", "operations"), d.AdminFinancialHandler.GetSMSDeliveryLogs)
	admin.Post("/financial/compensate", d.MW.RequireAnyPermission("finance:manage", "platform_owner"), middleware.RequirePortal("executive"), d.AdminFinancialHandler.CompensateLedger)

	admin.Get("/operations/health", d.MW.RequirePermission("operations"), middleware.RequirePortal("platform"), d.AdminHandler.GetOperationsHealth)
	admin.Get("/operations/jobs", d.MW.RequirePermission("operations"), middleware.RequirePortal("platform"), d.AdminHandler.GetJobStatusSummary)
	admin.Get("/operations/failed-jobs", d.MW.RequirePermission("operations"), middleware.RequirePortal("platform"), d.AdminHandler.GetFailedJobs)

	// ── Identity & Organization Governance ──
	admin.Get("/identity/pending", d.MW.RequireAnyPermission("sellers", "trust_safety", "operations"), d.IdentityHandler.AdminListPending)
	admin.Put("/identity/:id/resolve", d.MW.RequireAnyPermission("sellers", "trust_safety"), d.IdentityHandler.AdminResolveException)
	admin.Get("/organizations", d.MW.RequireAnyPermission("sellers", "operations", "trust_safety"), d.OrganizationHandler.AdminListOrganizations)
	admin.Put("/organizations/:id/review", d.MW.RequireAnyPermission("sellers", "trust_safety"), d.OrganizationHandler.AdminReviewOrganization)

	admin.Get("/verification/documents", d.MW.RequirePermission("seller_verification"), d.AdminHandler.ListVerificationDocuments)
	admin.Put("/verification/documents/:id/review", d.MW.RequirePermission("seller_verification"), d.AdminHandler.ReviewVerificationDocument)

	admin.Get("/trust/reports", d.MW.RequirePermission("trust_safety"), middleware.RequirePortal("security"), d.AdminHandler.ListAbuseReports)
	admin.Put("/trust/reports/:id/review", d.MW.RequirePermission("trust_safety"), middleware.RequirePortal("security"), d.AdminHandler.ReviewAbuseReport)
	admin.Put("/trust/reports/:id/priority", d.MW.RequirePermission("trust_safety"), middleware.RequirePortal("security"), d.AdminHandler.UpdateAbuseReportPriority)

	admin.Get("/refunds", d.MW.RequirePermission("refunds"), d.AdminHandler.ListRefundRequests)
	admin.Put("/refunds/:id/review", d.MW.RequirePermission("refunds"), d.AdminHandler.ReviewRefundRequest)
	admin.Put("/refunds/:id/processed", d.MW.RequirePermission("finance.refunds.execute"), d.AdminHandler.MarkRefundProcessed)

	admin.Get("/appeals", d.MW.RequirePermission("appeals"), d.AdminHandler.ListAccountAppeals)
	admin.Put("/appeals/:id/review", d.MW.RequirePermission("appeals"), d.AdminHandler.ReviewAccountAppeal)
	admin.Put("/appeals/:id/status", d.MW.RequirePermission("appeals"), d.AdminHandler.UpdateAppealStatus)

	admin.Get("/search/popular", d.MW.RequirePermission("analytics"), d.SearchHandler.PopularSearches)
	admin.Get("/search/zero-results", d.MW.RequirePermission("analytics"), d.SearchHandler.ZeroResultQueries)

	// ── Centralized Payment Governance & Provider Operations ──────────────────
	admin.Get("/payments/orders", d.MW.RequireAnyPermission("finance", "transactions"), d.PaymentHandler.AdminListOrders)
	admin.Get("/payments/orders/:id", d.MW.RequireAnyPermission("finance", "transactions"), d.PaymentHandler.AdminGetOrderDetail)
	admin.Get("/payments/providers", d.MW.RequireAnyPermission("finance", "settings"), d.PaymentHandler.AdminGetProviders)
	admin.Get("/payments/verification-cases", d.MW.RequireAnyPermission("finance.payment.investigate", "finance.payment.verify"), d.PaymentHandler.AdminListPaymentVerificationCases)
	admin.Post("/payments/verification-cases/:caseID/evidence", d.MW.RequirePermission("finance.payment.investigate"), d.PaymentHandler.AdminRecordPaymentVerificationEvidence)
	admin.Post("/payments/verification-cases/:caseID/decision", d.MW.RequirePermission("finance.payment.verify"), d.PaymentHandler.AdminDecidePaymentVerificationCase)
	admin.Put("/payments/providers/:code", middleware.RequirePlatformOwner, d.PaymentHandler.AdminUpdateProvider)
	admin.Post("/payments/switch-mode", middleware.RequirePlatformOwner, d.PaymentHandler.AdminSwitchOperatingMode)

	// ── Membership Plans, Entitlements, Upgrade & Identity Governance ──────
	admin.Get("/membership/plans", d.MW.RequireAnyPermission("settings", "finance", "seller_upgrades", "buyer_upgrades"), d.MembershipHandler.AdminListPlans)
	admin.Put("/membership/plans/:tier", d.MW.RequireAnyPermission("settings", "finance:manage"), d.MembershipHandler.AdminUpdatePlan)
	admin.Put("/membership/entitlements", d.MW.RequireAnyPermission("settings", "finance:manage"), d.MembershipHandler.AdminUpsertEntitlement)
	admin.Get("/membership/upgrades", d.MW.RequireAnyPermission("seller_upgrades", "buyer_upgrades", "finance"), d.MembershipHandler.AdminListUpgrades)
	admin.Get("/membership/identity-sessions", d.MW.RequireAnyPermission("seller_verification", "trust_safety", "operations"), d.MembershipHandler.AdminListIdentitySessions)
	admin.Put("/membership/accounts/:id/status", d.MW.RequireAnyPermission("sellers", "trust_safety", "operations"), d.MembershipHandler.AdminSetAccountStatus)

}
