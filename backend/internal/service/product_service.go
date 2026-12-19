package service

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/url"
	"strconv"
	"strings"

	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/pkg/constants"
	"github.com/your-org/used-tools-marketplace/pkg/dto"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
)

// sanitizeExternalURL validates untrusted user-submitted URLs (LinkedIn, portfolio, website, application URL),
// strictly enforcing http:// or https:// with a non-empty host and no dangerous schemes or control characters.
func sanitizeExternalURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	low := strings.ToLower(trimmed)
	if strings.HasPrefix(low, "javascript:") || strings.HasPrefix(low, "data:") || strings.HasPrefix(low, "vbscript:") {
		return "", errors.New("unsafe URL scheme is not allowed")
	}
	if strings.ContainsAny(trimmed, "\r\n\t<>\"' ") {
		return "", errors.New("URL contains invalid characters or whitespace")
	}
	if !strings.HasPrefix(low, "http://") && !strings.HasPrefix(low, "https://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.ParseRequestURI(trimmed)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || !strings.Contains(parsed.Host, ".") {
		return "", errors.New("external URL must be a valid http:// or https:// web address")
	}
	if len(trimmed) > 500 {
		return "", errors.New("external URL must be 500 characters or fewer")
	}
	return trimmed, nil
}

// isAllowedImageURL accepts /uploads/ paths from our own backend (both relative and absolute).
func (s *ProductService) isAllowedImageURL(u string) bool {
	// Accept relative /uploads/ paths
	if strings.HasPrefix(u, "/uploads/") {
		return true
	}
	// Accept absolute URLs matching backendBase, localhost, or 127.0.0.1
	if s.backendBase != "" && strings.HasPrefix(u, s.backendBase+"/uploads/") {
		return true
	}
	if strings.HasPrefix(u, "http://localhost:8080/uploads/") || strings.HasPrefix(u, "http://127.0.0.1:8080/uploads/") {
		return true
	}
	// Allow picsum.photos for seeded demo products only
	return strings.HasPrefix(u, "https://picsum.photos/")
}

type ProductService struct {
	repo                  *repository.ProductRepo
	catRepo               *repository.CategoryRepo
	catHierarchyRepo      *repository.CategoryHierarchyRepo
	locRepo               *repository.LocationRepo
	locationHierarchyRepo interface {
		ValidateOfferingLocation(context.Context, int) error
	}
	userRepo       *repository.UserRepo
	attrRepo       *repository.AttributeRepo
	entitlementSvc *EntitlementService
	backendBase    string // base URL of this server, used to validate /uploads/ image URLs
}

func (s *ProductService) WithLocationHierarchyRepo(repo interface {
	ValidateOfferingLocation(context.Context, int) error
}) *ProductService {
	s.locationHierarchyRepo = repo
	return s
}

func validateCoordinatePair(latitude, longitude *float64) error {
	if (latitude == nil) != (longitude == nil) {
		return errors.New("latitude and longitude must be supplied together")
	}
	if latitude != nil && (math.IsNaN(*latitude) || math.IsInf(*latitude, 0) || *latitude < -90 || *latitude > 90) {
		return errors.New("latitude must be between -90 and 90 degrees")
	}
	if longitude != nil && (math.IsNaN(*longitude) || math.IsInf(*longitude, 0) || *longitude < -180 || *longitude > 180) {
		return errors.New("longitude must be between -180 and 180 degrees")
	}
	return nil
}

func NewProductService(repo repository.ProductRepository, catRepo repository.CategoryRepository, locRepo repository.LocationRepository, userRepo repository.UserRepository) *ProductService {
	return &ProductService{repo: repo, catRepo: catRepo, locRepo: locRepo, userRepo: userRepo}
}

// WithEntitlementService wires the centralized DB entitlement engine for tier limits and fee rates.
func (s *ProductService) WithEntitlementService(entSvc *EntitlementService) *ProductService {
	s.entitlementSvc = entSvc
	return s
}

// WithCategoryHierarchyRepo sets the category hierarchy repository for strict database taxonomy validation.
func (s *ProductService) WithCategoryHierarchyRepo(r *repository.CategoryHierarchyRepo) *ProductService {
	s.catHierarchyRepo = r
	return s
}

// WithAttributeRepo sets the attribute repository for dynamic product attributes.
func (s *ProductService) WithAttributeRepo(attrRepo *repository.AttributeRepo) *ProductService {
	s.attrRepo = attrRepo
	return s
}

// WithBackendBase sets the backend base URL used to validate absolute /uploads/ image URLs.
// Call this at startup after config is loaded.
func (s *ProductService) WithBackendBase(base string) *ProductService {
	s.backendBase = base
	return s
}

// loadFeeSettings reads fee parameters from platform_settings.
// Falls back to defaults if any key is missing, unparseable, or out of bounds.
// Bounds: fee percentages must be in (0, 100], free_weeks must be >= 0.
func (s *ProductService) loadFeeSettings(ctx context.Context) FeeSettings {
	fs := DefaultFeeSettings()
	get := func(key string) (float64, bool) {
		v, err := s.userRepo.GetSetting(ctx, key)
		if err != nil || v == "" {
			return 0, false
		}
		f, err := strconv.ParseFloat(v, 64)
		if err != nil || f < 0 || f > 100 {
			return 0, false // reject out-of-bounds fee percentages; 0 is valid (fee-free tier)
		}
		return f, true
	}
	getInt := func(key string) (int, bool) {
		v, err := s.userRepo.GetSetting(ctx, key)
		if err != nil || v == "" {
			return 0, false
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 0 {
			return 0, false // reject negative values
		}
		return n, true
	}
	if v, ok := get("normal_startup_fee"); ok {
		fs.NormalStartupFee = v
	}
	if v, ok := get("gold_startup_fee"); ok {
		fs.GoldStartupFee = v
	}
	if v, ok := get("premium_startup_fee"); ok {
		fs.PremiumStartupFee = v
	}
	if v, ok := get("normal_weekly_increment"); ok {
		fs.NormalWeeklyIncrement = v
	}
	if v, ok := get("gold_weekly_increment"); ok {
		fs.GoldWeeklyIncrement = v
	}
	if v, ok := get("premium_weekly_increment"); ok {
		fs.PremiumWeeklyIncrement = v
	}
	if v, ok := getInt("listing_free_weeks"); ok {
		fs.FreeWeeks = v
	}
	if s.entitlementSvc != nil {
		fs.NormalStartupFee = s.entitlementSvc.GetRateForTier(ctx, "normal", "startup_fee_pct", fs.NormalStartupFee)
		fs.GoldStartupFee = s.entitlementSvc.GetRateForTier(ctx, "gold", "startup_fee_pct", fs.GoldStartupFee)
		fs.PremiumStartupFee = s.entitlementSvc.GetRateForTier(ctx, "premium", "startup_fee_pct", fs.PremiumStartupFee)
		fs.UltraStartupFee = s.entitlementSvc.GetRateForTier(ctx, "ultra", "startup_fee_pct", fs.UltraStartupFee)
		fs.NormalWeeklyIncrement = s.entitlementSvc.GetRateForTier(ctx, "normal", "weekly_increment_pct", fs.NormalWeeklyIncrement)
		fs.GoldWeeklyIncrement = s.entitlementSvc.GetRateForTier(ctx, "gold", "weekly_increment_pct", fs.GoldWeeklyIncrement)
		fs.PremiumWeeklyIncrement = s.entitlementSvc.GetRateForTier(ctx, "premium", "weekly_increment_pct", fs.PremiumWeeklyIncrement)
		fs.UltraWeeklyIncrement = s.entitlementSvc.GetRateForTier(ctx, "ultra", "weekly_increment_pct", fs.UltraWeeklyIncrement)
	}
	return fs
}

func (s *ProductService) ListApproved(ctx context.Context, f dto.ProductFilter) ([]models.Product, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 || f.Limit > 100 {
		f.Limit = 20
	}
	return s.repo.ListApproved(ctx, f)
}

func (s *ProductService) CountApproved(ctx context.Context, f dto.ProductFilter) (int, error) {
	return s.repo.CountApproved(ctx, f)
}

func (s *ProductService) GetByID(ctx context.Context, id int) (*models.Product, error) {
	if id <= 0 {
		return nil, errors.New("invalid product id")
	}
	p, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// Deep Scan: Block access if the seller is banned/inactive.
	// This ensures consistency even if someone has a direct link to a product.
	if !p.SellerActive {
		return nil, errors.New("product no longer available (seller account inactive)")
	}
	// Also ensure public only sees approved/sold products.
	// Pending/Rejected are for seller/admin eyes only.
	if p.Status != "approved" && p.Status != "sold" {
		return nil, errors.New("product is not yet available for public view")
	}
	if s.attrRepo != nil {
		attrs, err := s.attrRepo.GetProductAttributes(ctx, p.ID)
		if err == nil && len(attrs) > 0 {
			p.Attributes = attrs
		}
	}
	return p, nil
}

func (s *ProductService) ListCategories(ctx context.Context, langOpt ...string) ([]models.Category, error) {
	lang := "en"
	if len(langOpt) > 0 && langOpt[0] != "" {
		lang = langOpt[0]
	}
	if s.catHierarchyRepo != nil {
		roots, err := s.catHierarchyRepo.GetRoots(ctx, lang)
		if err == nil && len(roots) > 0 {
			cats := make([]models.Category, len(roots))
			for i, r := range roots {
				cats[i] = models.Category{
					ID:        r.ID,
					Name:      r.GetName(lang),
					Slug:      r.Slug,
					NameEn:    r.NameEn,
					NameAm:    r.NameAm,
					NameOr:    r.NameOm,
					NameTi:    r.NameTi,
					SortOrder: r.DisplayOrder,
					IsActive:  r.IsActive,
				}
			}
			return cats, nil
		}
	}
	if s.catRepo != nil {
		return s.catRepo.List(ctx)
	}
	return []models.Category{}, nil
}

// PreviewListingFee returns the fee breakdown for a given seller, price, and duration.
func (s *ProductService) PreviewListingFee(ctx context.Context, sellerID int, price float64, durationDays int) (FeeBreakdown, error) {
	tierStr, _, err := s.userRepo.GetTier(ctx, sellerID)
	if err != nil {
		tierStr = string(TierNormal)
	}
	feeSettings := s.loadFeeSettings(ctx)
	return CalculateListingFeeWithSettings(SellerTier(tierStr), price, durationDays, feeSettings), nil
}

// GetUploadEligibility checks if a seller is allowed to publish a listing or must pay first due to prior deletion.
func (s *ProductService) GetUploadEligibility(ctx context.Context, sellerID int) (*models.UploadEligibility, error) {
	return s.repo.GetUploadEligibility(ctx, sellerID)
}

// prohibitedKeywords defines illicit and dangerous goods blocked across EN, AM, OR, and TI.
var prohibitedKeywords = []struct {
	term     string
	category string
}{
	// Weapons & Explosives (EN)
	{"firearm", "weapons"}, {"handgun", "weapons"}, {"pistol", "weapons"},
	{"rifle", "weapons"}, {"ammunition", "weapons"}, {"explosive", "explosives"},
	{"grenade", "explosives"}, {"bomb", "explosives"},
	// Weapons & Explosives (AM, OR, TI)
	{"ሽጉጥ", "weapons"}, {"ጠመንጃ", "weapons"}, {"ጥይት", "weapons"}, {"ቦምብ", "explosives"},
	{"qawwee", "weapons"}, {"rasaasa", "weapons"}, {"bombaa", "explosives"},
	{"ቦምባ", "explosives"},
	// Narcotics & Controlled Substances
	{"cocaine", "controlled_substances"}, {"heroin", "controlled_substances"},
	{"methamphetamine", "controlled_substances"}, {"opium", "controlled_substances"},
	{"ኮኬይን", "controlled_substances"}, {"ሄሮይን", "controlled_substances"},
	{"kookeeyinii", "controlled_substances"}, {"heeroyinii", "controlled_substances"},
	// Counterfeits & Financial Fraud
	{"counterfeit money", "fraud"}, {"fake currency", "fraud"}, {"fake notes", "fraud"},
	{"የሐሰት ገንዘብ", "fraud"}, {"qarshii sobaa", "fraud"}, {"ናይ ሓሶት ቅርሺ", "fraud"},
}

func checkProhibitedContent(title, description string) error {
	combined := strings.ToLower(title + " " + description)
	for _, pk := range prohibitedKeywords {
		if strings.Contains(combined, strings.ToLower(pk.term)) {
			return fmt.Errorf("listing contains prohibited item (%s: '%s') — policy violation", pk.category, pk.term)
		}
	}
	return nil
}

func (s *ProductService) CreateForSeller(ctx context.Context, sellerID int, req dto.CreateProductRequest) (*models.Product, error) {
	// Pre-flight check: if seller previously deleted a listing, require an unconsumed paid upload credit (normal/gold/premium)
	if el, elErr := s.repo.GetUploadEligibility(ctx, sellerID); elErr == nil && !el.CanUpload {
		return nil, apperrors.PayReuploadPaymentRequired()
	}

	// Load all content limits from DB — admin can change these at any time
	minImages := s.getSettingInt(ctx, constants.SettingMinImagesPerListing, constants.DefaultMinImages)
	maxTitle := s.getSettingInt(ctx, constants.SettingMaxTitleLength, constants.DefaultMaxTitleLength)
	maxDesc := s.getSettingInt(ctx, constants.SettingMaxDescriptionLength, 20)
	if maxDesc > 20 {
		maxDesc = 20
	}

	// ── Listing type validation ──
	listingType := req.ListingType
	if listingType == "" {
		listingType = "sale" // default
	}
	if listingType != "sale" && listingType != "rent" && listingType != "announce" {
		return nil, errors.New("listing_type must be 'sale', 'rent', or 'announce'")
	}

	if listingType != "announce" && len(req.ImageURLs) < minImages {
		return nil, fmt.Errorf("minimum %d images required", minImages)
	}

	// ── GPS Coordinate Bounds Validation ──
	if err := validateCoordinatePair(req.Latitude, req.Longitude); err != nil {
		return nil, err
	}

	// ── Rental-specific validation & price synchronization ──
	if listingType == "rent" {
		if req.RentalPrice == nil || *req.RentalPrice <= 0 {
			return nil, errors.New("rental_price is required for rent listings")
		}
		if req.RentalDurationValue == nil || *req.RentalDurationValue <= 0 {
			return nil, errors.New("rental_duration_value is required for rent listings")
		}
		if req.RentalDurationUnit == nil || *req.RentalDurationUnit == "" {
			return nil, errors.New("rental_duration_unit is required for rent listings")
		}
		validUnits := map[string]bool{"hour": true, "day": true, "week": true, "month": true, "year": true}
		if !validUnits[*req.RentalDurationUnit] {
			return nil, errors.New("rental_duration_unit must be: hour, day, week, month, or year")
		}
		if req.AvailableFrom == nil || *req.AvailableFrom == "" {
			return nil, errors.New("available_from date is required for rent listings")
		}
		// For rental listings, synchronize price from rental_price if not set
		if req.Price <= 0 {
			req.Price = *req.RentalPrice
		}
	} else if listingType == "announce" {
		// Announcements / Job Vacancies / Services: price can be 0 or omitted
		if req.Price < 0 {
			return nil, errors.New("price cannot be negative")
		}
	} else {
		// Physical sales must have a positive price
		if req.Price <= 0 {
			return nil, errors.New("a valid positive price is required for sale listings")
		}
	}
	if req.DepositAmount != nil && *req.DepositAmount < 0 {
		return nil, errors.New("deposit_amount cannot be negative")
	}

	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("title is required")
	}
	if len(req.Title) > maxTitle {
		return nil, fmt.Errorf("title must be %d characters or fewer", maxTitle)
	}

	// Trust & Safety: Block prohibited illegal goods and dangerous items
	if err := checkProhibitedContent(req.Title, req.Description); err != nil {
		return nil, err
	}

	// Anti-Spam: Check for duplicates within the last 24h
	isDup, err := s.repo.CheckDuplicate(ctx, sellerID, req.Title, req.Price)
	if err == nil && isDup {
		return nil, errors.New("you already posted a similar product recently — please wait or edit the existing listing")
	}

	if len([]rune(strings.TrimSpace(req.Description))) < 1 {
		return nil, errors.New("description is required")
	}
	effectiveMaxDesc := maxDesc
	if listingType == "announce" && effectiveMaxDesc < 500 {
		effectiveMaxDesc = 500
	}
	if len([]rune(req.Description)) > effectiveMaxDesc {
		return nil, fmt.Errorf("description must be %d characters (letters) or fewer", effectiveMaxDesc)
	}

	// Validate image URLs — must be /uploads/ paths or trusted CDN URLs
	for _, u := range req.ImageURLs {
		if !s.isAllowedImageURL(u) {
			return nil, errors.New("invalid image URL: only uploaded or CDN images are allowed")
		}
	}
	if req.Region == "" && req.LocationID == nil && req.LocationHierarchyID == nil {
		return nil, errors.New("location (region) is required")
	}
	if req.LocationHierarchyID != nil {
		if s.locationHierarchyRepo == nil {
			return nil, errors.New("canonical location validation is unavailable")
		}
		if err := s.locationHierarchyRepo.ValidateOfferingLocation(ctx, *req.LocationHierarchyID); err != nil {
			return nil, fmt.Errorf("invalid offering location: %w", err)
		}
	}
	// Retain the legacy resolver for older clients, but do not require or fabricate
	// a legacy location row when the canonical hierarchy ID is supplied.
	if req.LocationID == nil && req.LocationHierarchyID == nil && req.Region != "" {
		id, err := s.locRepo.ResolveID(ctx, req.Region, req.Zone, req.Subcity, req.Woreda)
		if err != nil {
			return nil, errors.New("invalid location: " + err.Error())
		}
		req.LocationID = &id
	}
	// Resolve seller tier and calculate listing fee from DB settings
	tierStr, _, err := s.userRepo.GetTier(ctx, sellerID)
	if err != nil {
		tierStr = string(TierNormal)
	}

	// Enforce: seller cannot gate their product to a buyer tier higher than their own unified tier.
	if req.RequiredBuyerTier != "" && req.RequiredBuyerTier != "normal" {
		tierRank := map[string]int{"normal": 0, "gold": 1, "premium": 2, "ultra": 3}
		if tierRank[req.RequiredBuyerTier] > tierRank[tierStr] {
			return nil, fmt.Errorf("your %s tier cannot restrict products to %s buyers — you must first upgrade your own tier", tierStr, req.RequiredBuyerTier)
		}
	}

	// Enforce per-tier active listing & image limits from centralized EntitlementService / DB settings
	if s.entitlementSvc != nil {
		maxListings := s.entitlementSvc.GetIntLimitForTier(ctx, tierStr, "max_active_listings", 5)
		if maxListings > 0 {
			if activeCnt, cErr := s.repo.CountActiveBySeller(ctx, sellerID); cErr == nil && activeCnt >= maxListings {
				return nil, fmt.Errorf("active listing limit (%d) reached for %s tier — upgrade membership to publish more", maxListings, strings.ToUpper(tierStr))
			}
		}
	}

	maxImages := s.maxImagesForTier(ctx, SellerTier(tierStr))
	if len(req.ImageURLs) > maxImages {
		return nil, errors.New("too many images for your tier")
	}

	// External links: safe LinkedIn / Portfolio / Company website / Application URLs are permitted
	// on announcements for all accounts, while merchant showcase links on sales/rentals require Gold/Premium/ULTRA.
	var customURL *string
	var socialLinks map[string]interface{}
	hasExternalLinks := (req.CustomURL != nil && strings.TrimSpace(*req.CustomURL) != "") || len(req.SocialLinks) > 0
	if hasExternalLinks {
		if listingType != "announce" && tierStr != "gold" && tierStr != "premium" && tierStr != "ultra" {
			return nil, errors.New("custom URLs and verified social channels on sales/rentals are an exclusive benefit for Gold, Premium, and ULTRA tiers")
		}
		if req.CustomURL != nil && strings.TrimSpace(*req.CustomURL) != "" {
			cleanURL, urlErr := sanitizeExternalURL(*req.CustomURL)
			if urlErr != nil {
				return nil, fmt.Errorf("invalid custom_url: %w", urlErr)
			}
			if cleanURL != "" {
				customURL = &cleanURL
			}
		}
		if len(req.SocialLinks) > 0 {
			sanitizedSocial := make(map[string]interface{}, len(req.SocialLinks))
			urlKeys := map[string]bool{
				"linkedin": true, "portfolio": true, "website": true, "application_url": true,
			}
			for k, v := range req.SocialLinks {
				sVal := strings.TrimSpace(fmt.Sprintf("%v", v))
				if sVal == "" {
					continue
				}
				if urlKeys[strings.ToLower(k)] || strings.HasPrefix(strings.ToLower(sVal), "http") || strings.Contains(sVal, "javascript:") {
					cleanVal, urlErr := sanitizeExternalURL(sVal)
					if urlErr != nil {
						return nil, fmt.Errorf("invalid %s URL: %w", k, urlErr)
					}
					sanitizedSocial[k] = cleanVal
				} else {
					if len(sVal) > 120 || strings.ContainsAny(sVal, "<>\"'\r\n") {
						return nil, fmt.Errorf("invalid handle for %s", k)
					}
					sanitizedSocial[k] = sVal
				}
			}
			if len(sanitizedSocial) > 0 {
				socialLinks = sanitizedSocial
			}
		}
	}
	duration := req.ListingDurationDays
	if duration < 1 {
		duration = 30 // default 1 month
	}
	// Validate duration is one of the allowed values.
	// If not a match, snap to the nearest valid option (permissive — don't reject).
	validDurations := constants.ListingDurations
	isValidDuration := false
	for _, d := range validDurations {
		if duration == d {
			isValidDuration = true
			break
		}
	}
	if !isValidDuration {
		// Snap to nearest valid duration rather than rejecting
		nearest := validDurations[0]
		for _, d := range validDurations {
			if abs(d-duration) < abs(nearest-duration) {
				nearest = d
			}
		}
		duration = nearest
	}
	feeSettings := s.loadFeeSettings(ctx)
	fee := CalculateListingFeeWithSettings(SellerTier(tierStr), req.Price, duration, feeSettings)
	cond := req.Condition
	// Map frontend condition values to DB enum (new | like_new | good | fair | poor)
	switch cond {
	case "new":
		cond = "new"
	case "like_new":
		cond = "like_new"
	case "fair":
		cond = "fair"
	case "poor":
		cond = "poor"
	default:
		cond = "good" // "used", "" or anything else → good
	}
	// ── Category Hierarchy & Legacy Category Resolution ──
	catHierarchyID := req.CategoryHierarchyID
	if catHierarchyID == nil {
		catHierarchyID = req.CategoryID
	}
	if catHierarchyID == nil {
		return nil, errors.New("category is required")
	}

	var legacyCatID *int
	if s.catHierarchyRepo != nil {
		eligibility, err := s.catHierarchyRepo.ValidateListingCategory(ctx, *catHierarchyID)
		if err != nil {
			return nil, fmt.Errorf("failed to validate category: %w", err)
		}
		if eligibility == nil {
			return nil, errors.New("invalid category: category does not exist in taxonomy")
		}
		if !eligibility.IsActive || eligibility.IsArchived {
			return nil, errors.New("cannot create listing under an inactive or archived category")
		}
		if eligibility.NeedsReview {
			return nil, errors.New("category is pending taxonomy review and cannot be used for a new listing")
		}
		if !eligibility.IsLeaf {
			return nil, errors.New("category must be a selectable leaf category")
		}
		if req.ClassificationSystemCode != "" && !strings.EqualFold(strings.TrimSpace(req.ClassificationSystemCode), eligibility.ClassificationSystemCode) {
			return nil, errors.New("selected category does not belong to the chosen classification system")
		}

		// Resolve authoritative legacy category ID by walking up to the root ancestor
		rootID, rootSlug, err := s.catHierarchyRepo.GetRootAncestor(ctx, *catHierarchyID)
		if err == nil {
			mappedID := s.catHierarchyRepo.ResolveLegacyCategoryID(ctx, rootSlug, rootID)
			if mappedID > 0 {
				legacyCatID = &mappedID
			}
		} else if req.CategoryID != nil && *req.CategoryID > 0 {
			legacyCatID = req.CategoryID
		}

		// If a legacy CategoryID was also explicitly supplied, verify relationship in database
		if req.CategoryID != nil && *req.CategoryID > 0 && *req.CategoryID != *catHierarchyID {
			isDescendant, err := s.catHierarchyRepo.IsDescendantOf(ctx, *catHierarchyID, *req.CategoryID)
			if err != nil {
				return nil, fmt.Errorf("failed to validate category hierarchy relationship: %w", err)
			}
			if !isDescendant {
				return nil, errors.New("invalid category selection: subcategory does not belong to the selected parent category")
			}
			legacyCatID = req.CategoryID
		}
	} else if s.catRepo != nil {
		cat, err := s.catRepo.GetByID(ctx, *catHierarchyID)
		if err != nil {
			return nil, errors.New("invalid category: category does not exist")
		}
		legacyCatID = &cat.ID
	}
	p := &models.Product{
		SellerID:                  sellerID,
		Title:                     req.Title,
		Price:                     req.Price,
		Description:               req.Description,
		CategoryID:                legacyCatID,
		CategoryHierarchyID:       catHierarchyID,
		ConceptID:                 req.ConceptID,
		PlacementID:               req.PlacementID,
		CanonicalEntityID:         req.CanonicalEntityID,
		CustomModelName:           req.CustomModelName,
		AttributesJSON:            req.Attributes,
		Subcategory:               req.Subcategory,
		Item:                      req.Item,
		Condition:                 cond,
		LocationID:                req.LocationID,
		LocationHierarchyID:       req.LocationHierarchyID,
		Kebele:                    req.Kebele,
		SpecificArea:              req.SpecificArea,
		Latitude:                  req.Latitude,
		Longitude:                 req.Longitude,
		ListingDurationDays:       &duration,
		StartupFeePercent:         &fee.StartupPct,
		WeeklyIncrementPercent:    &fee.WeeklyIncrementPct,
		TotalFeePercent:           &fee.TotalFeePercent,
		TotalFeeAmount:            &fee.TotalFeeAmount,
		ListingType:               listingType,
		RentalPrice:               req.RentalPrice,
		RentalDurationValue:       req.RentalDurationValue,
		RentalDurationUnit:        req.RentalDurationUnit,
		DepositAmount:             req.DepositAmount,
		AvailableFrom:             req.AvailableFrom,
		AvailableUntil:            req.AvailableUntil,
		CustomURL:                 customURL,
		SocialLinks:               socialLinks,
		PublisherRole:             req.PublisherRole,
		OrganizationID:            req.OrganizationID,
		BrokerageDisclosureAgreed: req.BrokerageDisclosureAgreed,
	}
	if p.PublisherRole == "" {
		p.PublisherRole = "owner"
	}
	if p.PublisherRole == "broker_agent" || p.PublisherRole == "representative" {
		p.BrokerageDisclosureAgreed = true
	}
	id, err := s.repo.Create(ctx, p, req.ImageURLs)
	if err != nil {
		return nil, err
	}
	p.ID = id
	p.Status = "pending"

	if len(req.Attributes) > 0 && s.attrRepo != nil {
		for key, val := range req.Attributes {
			def, err := s.attrRepo.GetAttributeBySlug(ctx, key)
			if err != nil || def == nil {
				continue
			}
			pa := &models.ProductAttribute{
				ProductID:   id,
				AttributeID: def.ID,
			}
			switch v := val.(type) {
			case string:
				pa.ValueText = &v
			case float64:
				pa.ValueNumber = &v
			case bool:
				pa.ValueBool = &v
			case map[string]interface{}:
				pa.ValueJSON = v
			case []interface{}:
				pa.ValueJSON = map[string]interface{}{"list": v}
			default:
				strVal := fmt.Sprintf("%v", v)
				pa.ValueText = &strVal
			}
			_ = s.attrRepo.SetProductAttribute(ctx, pa)
		}
	}
	return p, nil
}

func (s *ProductService) UpdateForSeller(ctx context.Context, productID, sellerID int, req dto.UpdateProductRequest) error {
	existing, err := s.repo.GetByIDAndSeller(ctx, productID, sellerID)
	if err != nil {
		return errors.New("product not found")
	}
	if existing.Status != "pending" && existing.Status != "rejected" {
		return errors.New("only pending or rejected products can be edited")
	}
	if existing.FeePaymentPending {
		return errors.New("cannot edit product while listing fee payment verification is pending — wait for admin review")
	}
	oldPrice := existing.Price
	priceChanged := false
	if len(req.ImageURLs) > 0 {
		minImages := s.getSettingInt(ctx, constants.SettingMinImagesPerListing, constants.DefaultMinImages)
		if existing.ListingType != "announce" && len(req.ImageURLs) < minImages {
			return fmt.Errorf("minimum %d images required", minImages)
		}
		for _, u := range req.ImageURLs {
			if !s.isAllowedImageURL(u) {
				return errors.New("invalid image URL: only uploaded or CDN images are allowed")
			}
		}
		tierStr, _, terr := s.userRepo.GetTier(ctx, sellerID)
		if terr != nil {
			tierStr = string(TierNormal)
		}
		if len(req.ImageURLs) > s.maxImagesForTier(ctx, SellerTier(tierStr)) {
			return errors.New("too many images for your tier")
		}
	}

	maxTitle := s.getSettingInt(ctx, constants.SettingMaxTitleLength, constants.DefaultMaxTitleLength)
	maxDesc := s.getSettingInt(ctx, constants.SettingMaxDescriptionLength, 20)
	if maxDesc > 20 {
		maxDesc = 20
	}

	if req.Title != nil {
		if *req.Title == "" {
			return errors.New("title cannot be empty")
		}
		if len(*req.Title) > maxTitle {
			return fmt.Errorf("title must be %d characters or fewer", maxTitle)
		}
		existing.Title = *req.Title
	}
	if req.Price != nil {
		var newP float64
		if existing.ListingType == "rent" && *req.Price <= 0 {
			if req.RentalPrice != nil && *req.RentalPrice > 0 {
				newP = *req.RentalPrice
			} else if existing.RentalPrice != nil && *existing.RentalPrice > 0 {
				newP = *existing.RentalPrice
			}
		} else if existing.ListingType == "announce" {
			if *req.Price < 0 {
				return errors.New("price cannot be negative")
			}
			newP = *req.Price
		} else {
			if *req.Price <= 0 {
				return errors.New("price must be greater than zero")
			}
			newP = *req.Price
		}
		if newP != oldPrice {
			existing.Price = newP
			priceChanged = true
		}
	}
	if req.Description != nil {
		if len([]rune(strings.TrimSpace(*req.Description))) < 1 {
			return errors.New("description is required")
		}
		effectiveMaxDesc := maxDesc
		if existing.ListingType == "announce" && effectiveMaxDesc < 500 {
			effectiveMaxDesc = 500
		}
		if len([]rune(*req.Description)) > effectiveMaxDesc {
			return fmt.Errorf("description must be %d characters (letters) or fewer", effectiveMaxDesc)
		}
		existing.Description = *req.Description
	}

	// Trust & Safety: Block prohibited illegal goods and dangerous items on update
	if err := checkProhibitedContent(existing.Title, existing.Description); err != nil {
		return err
	}

	if req.CategoryHierarchyID != nil || req.CategoryID != nil {
		var catHierarchyID *int
		var legacyCatID *int

		if req.CategoryHierarchyID != nil {
			catHierarchyID = req.CategoryHierarchyID
		} else if req.CategoryID != nil {
			catHierarchyID = req.CategoryID
		}

		if catHierarchyID != nil && s.catHierarchyRepo != nil {
			eligibility, err := s.catHierarchyRepo.ValidateListingCategory(ctx, *catHierarchyID)
			if err != nil {
				return fmt.Errorf("failed to validate category: %w", err)
			}
			if eligibility == nil {
				return errors.New("invalid category: category does not exist in taxonomy")
			}
			if !eligibility.IsActive || eligibility.IsArchived {
				return errors.New("cannot assign an inactive or archived category")
			}
			if eligibility.NeedsReview {
				return errors.New("category is pending taxonomy review and cannot be assigned")
			}
			if !eligibility.IsLeaf {
				return errors.New("category must be a selectable leaf category")
			}
			if req.ClassificationSystemCode != nil && strings.TrimSpace(*req.ClassificationSystemCode) != "" && !strings.EqualFold(strings.TrimSpace(*req.ClassificationSystemCode), eligibility.ClassificationSystemCode) {
				return errors.New("selected category does not belong to the chosen classification system")
			}

			// Resolve authoritative legacy category ID by walking up to the root ancestor
			rootID, rootSlug, err := s.catHierarchyRepo.GetRootAncestor(ctx, *catHierarchyID)
			if err == nil {
				mappedID := s.catHierarchyRepo.ResolveLegacyCategoryID(ctx, rootSlug, rootID)
				if mappedID > 0 {
					legacyCatID = &mappedID
				}
			} else if req.CategoryID != nil && *req.CategoryID > 0 {
				legacyCatID = req.CategoryID
			} else if existing.CategoryID != nil && *existing.CategoryID > 0 {
				legacyCatID = existing.CategoryID
			}

			// If a legacy CategoryID was also explicitly supplied, verify relationship in database
			if req.CategoryID != nil && *req.CategoryID > 0 && *req.CategoryID != *catHierarchyID {
				isDescendant, err := s.catHierarchyRepo.IsDescendantOf(ctx, *catHierarchyID, *req.CategoryID)
				if err != nil {
					return fmt.Errorf("failed to validate category hierarchy relationship: %w", err)
				}
				if !isDescendant {
					return errors.New("invalid category selection: subcategory does not belong to the selected parent category")
				}
				legacyCatID = req.CategoryID
			}
		} else if catHierarchyID != nil && s.catRepo != nil {
			cat, err := s.catRepo.GetByID(ctx, *catHierarchyID)
			if err != nil {
				return errors.New("invalid category: category does not exist")
			}
			legacyCatID = &cat.ID
		}

		existing.CategoryHierarchyID = catHierarchyID
		existing.CategoryID = legacyCatID
		// Classification concepts and placements use their own identifier space.
		// A category change invalidates prior links unless the caller supplies an
		// explicit mapping in that same update.
		existing.ConceptID = nil
		existing.PlacementID = nil
		existing.CanonicalEntityID = nil
	}
	if req.ConceptID != nil {
		existing.ConceptID = req.ConceptID
	}
	if req.PlacementID != nil {
		existing.PlacementID = req.PlacementID
	}
	if req.CanonicalEntityID != nil {
		existing.CanonicalEntityID = req.CanonicalEntityID
	}
	if req.CustomModelName != nil {
		existing.CustomModelName = *req.CustomModelName
	}
	if len(req.Attributes) > 0 {
		existing.AttributesJSON = req.Attributes
	}
	if req.Condition != nil {
		cond := *req.Condition
		switch cond {
		case "new", "like_new", "fair", "poor":
			// valid DB enum values
		default:
			cond = "good" // "used" or anything else → good
		}
		existing.Condition = cond
	}
	if req.Subcategory != nil {
		existing.Subcategory = *req.Subcategory
	}
	if req.Item != nil {
		existing.Item = *req.Item
	}
	if req.LocationID != nil {
		existing.LocationID = req.LocationID
	}
	if req.LocationHierarchyID != nil {
		if s.locationHierarchyRepo == nil {
			return errors.New("canonical location validation is unavailable")
		}
		if err := s.locationHierarchyRepo.ValidateOfferingLocation(ctx, *req.LocationHierarchyID); err != nil {
			return fmt.Errorf("invalid offering location: %w", err)
		}
		existing.LocationHierarchyID = req.LocationHierarchyID
	}
	if req.Kebele != nil {
		existing.Kebele = *req.Kebele
	}
	if req.SpecificArea != nil {
		existing.SpecificArea = *req.SpecificArea
	}
	if req.Latitude != nil {
		if *req.Latitude < -90.0 || *req.Latitude > 90.0 {
			return errors.New("latitude must be between -90 and 90 degrees")
		}
		existing.Latitude = req.Latitude
	}
	if req.Longitude != nil {
		if *req.Longitude < -180.0 || *req.Longitude > 180.0 {
			return errors.New("longitude must be between -180 and 180 degrees")
		}
		existing.Longitude = req.Longitude
	}
	if err := validateCoordinatePair(existing.Latitude, existing.Longitude); err != nil {
		return err
	}
	// Rental fields — only update if listing_type is 'rent'
	if existing.ListingType == "rent" {
		if req.RentalPrice != nil {
			if *req.RentalPrice <= 0 {
				return errors.New("rental_price must be greater than zero")
			}
			existing.RentalPrice = req.RentalPrice
			if req.Price == nil || *req.Price <= 0 {
				if *req.RentalPrice != oldPrice {
					existing.Price = *req.RentalPrice
					priceChanged = true
				}
			}
		}
		if req.RentalDurationValue != nil {
			if *req.RentalDurationValue <= 0 {
				return errors.New("rental_duration_value must be greater than zero")
			}
			existing.RentalDurationValue = req.RentalDurationValue
		}
		if req.RentalDurationUnit != nil {
			validUnits := map[string]bool{"hour": true, "day": true, "week": true, "month": true, "year": true}
			if !validUnits[*req.RentalDurationUnit] {
				return errors.New("rental_duration_unit must be: hour, day, week, month, or year")
			}
			existing.RentalDurationUnit = req.RentalDurationUnit
		}
		if req.DepositAmount != nil {
			if *req.DepositAmount < 0 {
				return errors.New("deposit_amount cannot be negative")
			}
			existing.DepositAmount = req.DepositAmount
		}
		if req.AvailableFrom != nil {
			existing.AvailableFrom = req.AvailableFrom
		}
		if req.AvailableUntil != nil {
			existing.AvailableUntil = req.AvailableUntil
		}
	}

	if priceChanged {
		if existing.FeePaid && existing.Price > oldPrice {
			existing.FeePaid = false // Price increased after fee payment — reset fee_paid
		}
		duration := 30
		if existing.ListingDurationDays != nil && *existing.ListingDurationDays > 0 {
			duration = *existing.ListingDurationDays
		}
		tierStr, _, terr := s.userRepo.GetTier(ctx, sellerID)
		if terr != nil {
			tierStr = string(TierNormal)
		}
		feeSettings := s.loadFeeSettings(ctx)
		fee := CalculateListingFeeWithSettings(SellerTier(tierStr), existing.Price, duration, feeSettings)
		existing.StartupFeePercent = &fee.StartupPct
		existing.WeeklyIncrementPercent = &fee.WeeklyIncrementPct
		existing.TotalFeePercent = &fee.TotalFeePercent
		existing.TotalFeeAmount = &fee.TotalFeeAmount
	}

	if req.CustomURL != nil || req.SocialLinks != nil {
		tierStr, _, terr := s.userRepo.GetTier(ctx, sellerID)
		if terr != nil {
			tierStr = string(TierNormal)
		}
		if (req.CustomURL != nil && strings.TrimSpace(*req.CustomURL) != "") || len(req.SocialLinks) > 0 {
			if existing.ListingType != "announce" && tierStr != "gold" && tierStr != "premium" && tierStr != "ultra" {
				return errors.New("custom URLs and verified social channels on sales/rentals are an exclusive benefit for Gold, Premium, and ULTRA tiers")
			}
		}
		if req.CustomURL != nil {
			cleanURL, urlErr := sanitizeExternalURL(*req.CustomURL)
			if urlErr != nil {
				return fmt.Errorf("invalid custom_url: %w", urlErr)
			}
			if cleanURL == "" {
				existing.CustomURL = nil
			} else {
				existing.CustomURL = &cleanURL
			}
		}
		if req.SocialLinks != nil {
			sanitizedSocial := make(map[string]interface{}, len(req.SocialLinks))
			urlKeys := map[string]bool{
				"linkedin": true, "portfolio": true, "website": true, "application_url": true,
			}
			for k, v := range req.SocialLinks {
				sVal := strings.TrimSpace(fmt.Sprintf("%v", v))
				if sVal == "" {
					continue
				}
				if urlKeys[strings.ToLower(k)] || strings.HasPrefix(strings.ToLower(sVal), "http") || strings.Contains(sVal, "javascript:") {
					cleanVal, urlErr := sanitizeExternalURL(sVal)
					if urlErr != nil {
						return fmt.Errorf("invalid %s URL: %w", k, urlErr)
					}
					sanitizedSocial[k] = cleanVal
				} else {
					if len(sVal) > 120 || strings.ContainsAny(sVal, "<>\"'\r\n") {
						return fmt.Errorf("invalid handle for %s", k)
					}
					sanitizedSocial[k] = sVal
				}
			}
			existing.SocialLinks = sanitizedSocial
		}
	}

	if err := s.repo.Update(ctx, existing, req.ImageURLs); err != nil {
		return err
	}

	if len(req.Attributes) > 0 && s.attrRepo != nil {
		for key, val := range req.Attributes {
			def, err := s.attrRepo.GetAttributeBySlug(ctx, key)
			if err != nil || def == nil {
				continue
			}
			pa := &models.ProductAttribute{
				ProductID:   productID,
				AttributeID: def.ID,
			}
			switch v := val.(type) {
			case string:
				pa.ValueText = &v
			case float64:
				pa.ValueNumber = &v
			case bool:
				pa.ValueBool = &v
			case map[string]interface{}:
				pa.ValueJSON = v
			case []interface{}:
				pa.ValueJSON = map[string]interface{}{"list": v}
			default:
				strVal := fmt.Sprintf("%v", v)
				pa.ValueText = &strVal
			}
			_ = s.attrRepo.SetProductAttribute(ctx, pa)
		}
	}
	return nil
}

func (s *ProductService) ListForSeller(ctx context.Context, sellerID int) ([]models.Product, error) {
	return s.repo.ListBySeller(ctx, sellerID)
}

// GetByIDAndSeller returns a product verifying seller ownership.
func (s *ProductService) GetByIDAndSeller(ctx context.Context, id, sellerID int) (*models.Product, error) {
	if id <= 0 || sellerID <= 0 {
		return nil, errors.New("invalid product id or seller id")
	}
	return s.repo.GetByIDAndSeller(ctx, id, sellerID)
}

func (s *ProductService) SetAvailabilityStatus(ctx context.Context, id, sellerID int, status string) error {
	allowed := map[string]bool{
		"available":                   true,
		"temporarily_unavailable":     true,
		"withdrawn":                   true,
		"owner_confirmed_unavailable": true,
	}
	if !allowed[status] {
		return errors.New("invalid availability_status")
	}
	return s.repo.SetAvailabilityStatus(ctx, id, sellerID, status)
}

// getSettingInt reads an integer setting from DB, returning defaultVal if missing/invalid.
func (s *ProductService) getSettingInt(ctx context.Context, key string, defaultVal int) int {
	v, _ := s.userRepo.GetSetting(ctx, key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return defaultVal
	}
	return n
}

// maxImagesForTier returns the max images allowed for a tier from centralized EntitlementService / platform_settings.
func (s *ProductService) maxImagesForTier(ctx context.Context, tier SellerTier) int {
	key := constants.SettingNormalMaxImages
	defaultVal := constants.DefaultNormalMax
	switch tier {
	case TierGold:
		key = constants.SettingGoldMaxImages
		defaultVal = constants.DefaultGoldMax
	case TierPremium:
		key = constants.SettingPremiumMaxImages
		defaultVal = constants.DefaultPremiumMax
	case TierUltra:
		defaultVal = 35
	}
	if s.entitlementSvc != nil {
		return s.entitlementSvc.GetIntLimitForTier(ctx, string(tier), "max_images", s.getSettingInt(ctx, key, defaultVal))
	}
	if tier == TierUltra {
		return defaultVal
	}
	return s.getSettingInt(ctx, key, defaultVal)
}

// FeeOptions returns all duration options with fee breakdown for a given price+tier, using DB settings.
func (s *ProductService) FeeOptions(ctx context.Context, tier SellerTier, price float64) []FeeBreakdown {
	feeSettings := s.loadFeeSettings(ctx)
	var out []FeeBreakdown
	for _, d := range ListingDurations {
		out = append(out, CalculateListingFeeWithSettings(tier, price, d, feeSettings))
	}
	return out
}

// PopularCategories returns categories ranked by activity in the last N days.
func (s *ProductService) PopularCategories(ctx context.Context, days, limit int) ([]models.PopularCategory, error) {
	return s.repo.PopularCategories(ctx, days, limit)
}

// abs returns the absolute value of an integer.
func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
