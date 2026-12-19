package handlers

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5"
	"github.com/your-org/used-tools-marketplace/internal/cache"
	"github.com/your-org/used-tools-marketplace/internal/service"
	"github.com/your-org/used-tools-marketplace/pkg/dto"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
	"github.com/your-org/used-tools-marketplace/pkg/response"
	"github.com/your-org/used-tools-marketplace/pkg/search"
)

// timeNow is a package-level variable so tests can override it.
var timeNow = time.Now

// SearchLogger abstracts search analytics recording for testability and loose coupling.
type SearchLogger interface {
	LogSearch(ctx context.Context, query string, resultCount int, categoryID *int, filters map[string]interface{}, userID *int, sessionID, ipAddress string) error
}

type searchLogEvent struct {
	query       string
	resultCount int
	categoryID  *int
	filters     map[string]interface{}
	userID      *int
	sessionID   string
	ipAddress   string
}

type ProductHandler struct {
	svc                  *service.ProductService
	contactPrivacy       *service.ContactPrivacyService
	authSvc              *service.AuthService
	categoryHierarchySvc *service.CategoryHierarchyService
	cache                cache.Cache
	searchChan           chan searchLogEvent
	logger               SearchLogger
	droppedCount         uint64
}

func NewProductHandler(svc *service.ProductService, authSvc *service.AuthService) *ProductHandler {
	return &ProductHandler{svc: svc, authSvc: authSvc}
}

func (h *ProductHandler) WithContactPrivacy(svc *service.ContactPrivacyService) *ProductHandler {
	h.contactPrivacy = svc
	return h
}

// DroppedSearchEvents returns the number of search events dropped due to queue saturation.
func (h *ProductHandler) DroppedSearchEvents() uint64 {
	return atomic.LoadUint64(&h.droppedCount)
}

// WithCategoryHierarchy attaches the category hierarchy service for real taxonomy lookups.
func (h *ProductHandler) WithCategoryHierarchy(s *service.CategoryHierarchyService) *ProductHandler {
	h.categoryHierarchySvc = s
	return h
}

// WithCache attaches the Cache instance for query and search acceleration.
func (h *ProductHandler) WithCache(c cache.Cache) *ProductHandler {
	h.cache = c
	return h
}

// WithSearchLogger wires a bounded non-blocking worker for search query recording.
func (h *ProductHandler) WithSearchLogger(logger SearchLogger) *ProductHandler {
	if logger == nil {
		return h
	}
	h.logger = logger
	h.searchChan = make(chan searchLogEvent, 500)
	go func() {
		for ev := range h.searchChan {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			if err := h.logger.LogSearch(ctx, ev.query, ev.resultCount, ev.categoryID, ev.filters, ev.userID, ev.sessionID, ev.ipAddress); err != nil {
				log.Printf("search analytics logging failed: %v", err)
			}
			cancel()
		}
	}()
	return h
}

// isTierAuthorized verifies if the requester's buyer tier satisfies the product's required buyer tier.
func isTierAuthorized(userTier, requiredTier string, isAdmin bool) bool {
	if isAdmin {
		return true
	}
	if requiredTier == "" || requiredTier == "normal" {
		return true
	}
	tierRank := map[string]int{
		"guest":   0,
		"":        0,
		"normal":  1,
		"gold":    2,
		"premium": 3,
		"ultra":   4,
	}
	return tierRank[userTier] >= tierRank[requiredTier]
}

// GET /api/products
func (h *ProductHandler) List(c *fiber.Ctx) error {
	f := dto.ProductFilter{}

	if v := c.Query("category_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			return response.BadRequest(c, "invalid category_id")
		}
		f.CategoryID = &id
	}
	if v := c.Query("category_hierarchy_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			return response.BadRequest(c, "invalid category_hierarchy_id")
		}
		f.CategoryHierarchyID = &id
	}
	if f.CategoryHierarchyID == nil && f.CategoryID != nil {
		f.CategoryHierarchyID = f.CategoryID
	}
	if f.CategoryID == nil && f.CategoryHierarchyID != nil {
		f.CategoryID = f.CategoryHierarchyID
	}
	f.IncludeDescendants = true
	if v := c.Query("include_descendants"); v == "false" || v == "0" {
		f.IncludeDescendants = false
	}
	if v := c.Query("min_price"); v != "" {
		p, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return response.BadRequest(c, "invalid min_price")
		}
		f.MinPrice = &p
	}
	if v := c.Query("max_price"); v != "" {
		p, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return response.BadRequest(c, "invalid max_price")
		}
		f.MaxPrice = &p
	}
	if v := c.Query("location_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			return response.BadRequest(c, "invalid location_id")
		}
		f.LocationID = &id
	}
	if v := c.Query("location_hierarchy_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			return response.BadRequest(c, "invalid location_hierarchy_id")
		}
		f.LocationHierarchyID = &id
	}
	// Location hierarchy params — most specific takes precedence
	if v := c.Query("kebele"); v != "" {
		f.Kebele = &v
	}
	if v := c.Query("woreda"); v != "" {
		f.Woreda = &v
	} else if v := c.Query("subcity"); v != "" {
		f.Subcity = &v
	} else if v := c.Query("zone"); v != "" {
		f.Zone = &v
	} else if v := c.Query("region"); v != "" {
		f.Region = &v
	}
	if v := c.Query("search"); v != "" {
		v = truncate(v, 200)
		f.Search = &v
	}
	if v := c.Query("condition"); v != "" {
		switch v {
		case "new", "used":
			f.Condition = &v
		}
	}
	if v := c.Query("subcategory"); v != "" {
		v = truncate(v, 100)
		f.Subcategory = &v
	}
	if v := c.Query("item"); v != "" {
		v = truncate(v, 100)
		f.Item = &v
	}
	// Listing type filter: 'sale' (or 'buy') vs 'rent'
	listingTypeQuery := c.Query("listing_type")
	if listingTypeQuery == "" {
		listingTypeQuery = c.Query("type")
	}
	if listingTypeQuery != "" {
		lt := strings.ToLower(strings.TrimSpace(listingTypeQuery))
		if lt == "buy" {
			lt = "sale"
		}
		if lt == "sale" || lt == "rent" || lt == "announce" {
			f.ListingType = &lt
		}
	}
	if v := c.Query("sort_by"); v != "" {
		switch v {
		case "trending", "popular", "views", "most_viewed", "price_asc", "price_desc", "newest", "nearest":
			f.SortBy = &v
		}
	} else if v := c.Query("sort"); v != "" {
		switch v {
		case "trending", "popular", "views", "most_viewed", "price_asc", "price_desc", "newest", "nearest":
			f.SortBy = &v
		}
	}
	if v := c.Query("lat"); v != "" {
		if lat, err := strconv.ParseFloat(v, 64); err == nil && lat >= -90 && lat <= 90 {
			f.Lat = &lat
		}
	}
	if v := c.Query("lng"); v != "" {
		if lng, err := strconv.ParseFloat(v, 64); err == nil && lng >= -180 && lng <= 180 {
			f.Lng = &lng
		}
	}
	if v := c.Query("max_distance"); v != "" {
		if d, err := strconv.ParseFloat(v, 64); err == nil && d > 0 {
			f.MaxDistanceKM = &d
		}
	}
	f.Page = parseQueryInt(c, "page", 1)
	f.Limit = parseQueryInt(c, "limit", 20)
	// Hard cap — never return more than 100 products per request
	if f.Limit > 100 {
		f.Limit = 100
	}
	if f.Page < 1 {
		f.Page = 1
	}

	if f.Search != nil && *f.Search != "" {
		cleanTerm := search.CleanConversationalSearchTerm(*f.Search)
		if cleanTerm != "" && cleanTerm != "all" && cleanTerm != "products" && cleanTerm != "product" {
			f.Search = &cleanTerm
		}
	}

	// Query explicit seller_tier param if passed by client
	if f.SellerTier == nil {
		if st := c.Query("seller_tier", ""); st != "" {
			f.SellerTier = &st
		}
	}

	totalMatching, _ := h.svc.CountApproved(c.Context(), f)
	products, err := h.svc.ListApproved(c.Context(), f)
	if err != nil {
		return response.InternalError(c, err)
	}

	searchMeta := fiber.Map{
		"total_matching": totalMatching,
		"returned_count": len(products),
		"page":           f.Page,
		"limit":          f.Limit,
	}

	// Resolve requester tier & admin status from context
	userTier, _ := c.Locals("buyerTier").(string)
	role, _ := c.Locals("role").(string)
	adminRole, _ := c.Locals("adminRole").(string)
	isAdmin := role == "admin" || adminRole != ""

	for i := range products {
		// Discovery never returns exact coordinates. Detail access for the owner is handled separately.
		redactPublicProduct(&products[i], false)
		if !isTierAuthorized(userTier, products[i].RequiredBuyerTier, isAdmin) {
			products[i].SpecificationsLocked = true
			products[i].Attributes = nil // Strip restricted specifications from search/list results
		} else {
			products[i].SpecificationsLocked = false
		}
	}

	// Asynchronously record search analytics on the first page of search results
	if h.searchChan != nil && f.Search != nil && strings.TrimSpace(*f.Search) != "" && f.Page == 1 {
		var uid *int
		if uVal := c.Locals("userID"); uVal != nil {
			if id, ok := uVal.(int); ok && id > 0 {
				uid = &id
			}
		}
		filters := map[string]interface{}{}
		if f.CategoryID != nil {
			filters["category_id"] = *f.CategoryID
		}
		if f.CategoryHierarchyID != nil {
			filters["category_hierarchy_id"] = *f.CategoryHierarchyID
		}
		if f.Condition != nil {
			filters["condition"] = *f.Condition
		}
		if f.ListingType != nil {
			filters["listing_type"] = *f.ListingType
		}
		ev := searchLogEvent{
			query:       strings.TrimSpace(*f.Search),
			resultCount: len(products),
			categoryID:  f.CategoryID,
			filters:     filters,
			userID:      uid,
			sessionID:   c.Get("X-Session-ID"),
			ipAddress:   c.IP(),
		}
		select {
		case h.searchChan <- ev:
		default:
			// Queue full under burst traffic; drop non-blocking to protect response latency
			atomic.AddUint64(&h.droppedCount, 1)
		}
	}

	return response.OKListWithMeta(c, products, searchMeta)
}

// GET /api/products/:id  — public, only approved and non-expired products visible
func (h *ProductHandler) Get(c *fiber.Ctx) error {
	id, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	product, err := h.svc.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NotFound(c, "product not found")
		}
		return response.InternalError(c, err)
	}
	// Resolve requester identity & admin status from context
	callerID, _ := c.Locals("userID").(int)
	userTier, _ := c.Locals("buyerTier").(string)
	role, _ := c.Locals("role").(string)
	adminRole, _ := c.Locals("adminRole").(string)
	isAdmin := role == "admin" || adminRole != ""
	isOwner := callerID > 0 && product.SellerID == callerID

	// Non-admin and non-owner callers can only view approved, active, unexpired listings
	if !isAdmin && !isOwner {
		if product.Status != "approved" || product.AvailabilityStatus != "available" || !product.SellerActive {
			return response.NotFound(c, "product not found")
		}
		if product.ExpiresAt != nil && !product.ExpiresAt.After(timeNow()) {
			return response.NotFound(c, "product not found")
		}
		// Exact location is private by default. Discovery and the normalized area on the listing
		// remain available; precise location is only returned to its owner or authorized staff.
		phoneVisible := false
		if h.contactPrivacy != nil {
			if prefs, prefErr := h.contactPrivacy.GetPreferences(c.Context(), product.SellerID); prefErr == nil {
				product.SellerPhoneVisibility = prefs.PhoneVisibility
				// Public opt-in can be shown on listing detail. Approval-based access
				// is returned only by the audited contact-request phone endpoint.
				phoneVisible = prefs.PhoneVisibility == "public"
			}
		}
		redactPublicProduct(product, phoneVisible)
	}

	// Server-enforced specification locking: unauthorized users receive clean public data without restricted specs
	if !isTierAuthorized(userTier, product.RequiredBuyerTier, isAdmin) {
		product.SpecificationsLocked = true
		product.Attributes = nil // Strip restricted specifications from response payload
	} else {
		product.SpecificationsLocked = false
	}

	// Product details can contain contact data. Keep this response out of shared
	// browser and intermediary caches so privacy changes take effect immediately.
	c.Set(fiber.HeaderCacheControl, "private, no-store")
	return response.OK(c, product)
}

// PUT /api/seller/products/:id/availability
func (h *ProductHandler) SetAvailability(c *fiber.Ctx) error {
	sellerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	productID, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var body struct {
		AvailabilityStatus string `json:"availability_status"`
	}
	if err := c.BodyParser(&body); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := h.svc.SetAvailabilityStatus(c.Context(), productID, sellerID, strings.TrimSpace(body.AvailabilityStatus)); err != nil {
		return response.BadRequest(c, err.Error())
	}
	return response.OK(c, fiber.Map{"message": "listing availability updated", "availability_status": body.AvailabilityStatus})
}

// GET /api/categories
func (h *ProductHandler) ListCategories(c *fiber.Ctx) error {
	lang := c.Query("lang", "en")
	cats, err := h.svc.ListCategories(c.Context(), lang)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OKList(c, cats)
}

// GET /api/categories/popular?days=7&limit=8
// Returns categories ranked by activity (new listings + orders) in the last N days.
func (h *ProductHandler) PopularCategories(c *fiber.Ctx) error {
	days := parseQueryInt(c, "days", 7)
	limit := parseQueryInt(c, "limit", 8)
	if days < 1 || days > 90 {
		days = 7
	}
	if limit < 1 || limit > 20 {
		limit = 8
	}
	popular, err := h.svc.PopularCategories(c.Context(), days, limit)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OKList(c, popular)
}

// GET /api/seller/fee-preview?price=X&duration_days=Y
func (h *ProductHandler) FeePreview(c *fiber.Ctx) error {
	sellerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	price, err := strconv.ParseFloat(c.Query("price", "0"), 64)
	if err != nil || price <= 0 {
		return response.BadRequest(c, "invalid price")
	}
	duration := parseQueryInt(c, "duration_days", 30)
	if duration <= 0 {
		duration = 30
	}
	breakdown, err := h.svc.PreviewListingFee(c.Context(), sellerID, price, duration)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, breakdown)
}

// GET /api/fee-options — public, returns all duration options with fee breakdown for a given price+tier
func (h *ProductHandler) FeeOptions(c *fiber.Ctx) error {
	price, err := strconv.ParseFloat(c.Query("price", "0"), 64)
	if err != nil || price <= 0 {
		return response.BadRequest(c, "invalid price")
	}
	tierStr := c.Query("tier", "normal")
	validTiers := map[string]bool{"normal": true, "gold": true, "premium": true, "ultra": true}
	if !validTiers[tierStr] {
		tierStr = "normal"
	}
	tier := service.SellerTier(tierStr)
	type option struct {
		DurationDays int    `json:"duration_days"`
		Label        string `json:"label"`
		service.FeeBreakdown
	}
	labels := map[int]string{2: "2 days", 7: "1 week", 30: "1 month", 180: "6 months", 365: "1 year"}
	breakdowns := h.svc.FeeOptions(c.Context(), tier, price)
	var opts []option
	for _, b := range breakdowns {
		opts = append(opts, option{DurationDays: b.DurationDays, Label: labels[b.DurationDays], FeeBreakdown: b})
	}
	return response.OKList(c, opts)
}

// POST /api/seller/products
func (h *ProductHandler) SellerCreate(c *fiber.Ctx) error {
	sellerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	var req dto.CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	product, err := h.svc.CreateForSeller(c.Context(), sellerID, req)
	if err != nil {
		var appErr *apperrors.AppError
		if errors.As(err, &appErr) {
			return response.AppError(c, appErr)
		}
		return response.BadRequest(c, err.Error())
	}
	if h.cache != nil {
		_ = h.cache.Delete(c.Context(), fmt.Sprintf("cache:product:%d", product.ID))
	}
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"success": true, "data": product})
}

// GET /api/seller/upload-eligibility
func (h *ProductHandler) UploadEligibility(c *fiber.Ctx) error {
	sellerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	el, err := h.svc.GetUploadEligibility(c.Context(), sellerID)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OK(c, el)
}

// PUT /api/seller/products/:id
func (h *ProductHandler) SellerUpdate(c *fiber.Ctx) error {
	sellerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	id, err := parseIDParam(c, "id")
	if err != nil {
		return err
	}
	var req dto.UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.BadRequest(c, "invalid request body")
	}
	if err := h.svc.UpdateForSeller(c.Context(), id, sellerID, req); err != nil {
		return response.BadRequest(c, err.Error())
	}
	if h.cache != nil {
		_ = h.cache.Delete(c.Context(), fmt.Sprintf("cache:product:%d", id))
	}
	return response.OK(c, fiber.Map{"message": "product updated"})
}

// GET /api/seller/products
func (h *ProductHandler) SellerList(c *fiber.Ctx) error {
	sellerID, err := mustUserID(c)
	if err != nil {
		return err
	}
	products, err := h.svc.ListForSeller(c.Context(), sellerID)
	if err != nil {
		return response.InternalError(c, err)
	}
	return response.OKList(c, products)
}
