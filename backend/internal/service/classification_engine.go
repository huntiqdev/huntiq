package service

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

type brandRule struct {
	Brand       string
	Aliases     []string
	DomainHint  string
	CategoryID  int
	SubtypeHint string
	OS          string
}

// knownBrandRules maps brand names and aliases to domain hints and category IDs.
// All CategoryID values reference models.CategoryIDs constants — no raw integers here.
var knownBrandRules = []brandRule{
	{Brand: "Samsung", Aliases: []string{"samsung", "galaxy"}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "Apple", Aliases: []string{"iphone", "ipad", "airpods", "imac", "macbook", "apple watch"}, DomainHint: "smartphone", SubtypeHint: "ios-smartphones", OS: "iOS"},
	{Brand: "Tecno", Aliases: []string{"tecno", "spark", "camon", "phantom", "pop "}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "Infinix", Aliases: []string{"infinix", "hot ", "zero "}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "Xiaomi", Aliases: []string{"xiaomi", "redmi", "poco"}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "Huawei", Aliases: []string{"huawei", "matebook", "p30", "p40", "p50", "nova "}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "Google", Aliases: []string{"pixel"}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "OnePlus", Aliases: []string{"oneplus"}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "Nokia", Aliases: []string{"nokia"}, DomainHint: "smartphone"},
	{Brand: "Itel", Aliases: []string{"itel"}, DomainHint: "smartphone"},
	{Brand: "Oppo", Aliases: []string{"oppo", "reno"}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "Vivo", Aliases: []string{"vivo"}, DomainHint: "smartphone", SubtypeHint: "android-smartphones", OS: "Android"},
	{Brand: "Dell", Aliases: []string{"dell", "latitude", "inspiron", "xps", "precision", "alienware"}, DomainHint: "laptop", CategoryID: models.CatLaptops},
	{Brand: "HP", Aliases: []string{"hp ", "pavilion", "elitebook", "probook", "victus", "omen", "spectre", "envy"}, DomainHint: "laptop", CategoryID: models.CatLaptops},
	{Brand: "Lenovo", Aliases: []string{"lenovo", "thinkpad", "ideapad", "legion", "yoga"}, DomainHint: "laptop", CategoryID: models.CatLaptops},
	{Brand: "Asus", Aliases: []string{"asus", "rog", "zenbook", "vivobook", "tuf"}, DomainHint: "laptop", CategoryID: models.CatLaptops},
	{Brand: "Acer", Aliases: []string{"acer", "predator", "nitro", "aspire"}, DomainHint: "laptop", CategoryID: models.CatLaptops},
	{Brand: "MSI", Aliases: []string{"msi"}, DomainHint: "desktop", CategoryID: models.CatDesktopPC},
	{Brand: "Canon", Aliases: []string{"canon", "eos"}, DomainHint: "camera", CategoryID: models.CatCameras},
	{Brand: "Nikon", Aliases: []string{"nikon"}, DomainHint: "camera", CategoryID: models.CatCameras},
	{Brand: "Sony", Aliases: []string{"sony", "bravia", "playstation", "ps5", "ps4"}, DomainHint: "electronics"},
	{Brand: "Toyota", Aliases: []string{"toyota", "vitz", "corolla", "yaris", "rav4", "hilux", "land cruiser", "prado", "hiace", "probox", "succeed"}, DomainHint: "vehicle", CategoryID: models.CatCarsVehicles},
	{Brand: "Hyundai", Aliases: []string{"hyundai", "atos", "tucson", "elantra", "accent", "santa fe", "i10", "i20"}, DomainHint: "vehicle", CategoryID: models.CatCarsVehicles},
	{Brand: "Suzuki", Aliases: []string{"suzuki", "swift", "dzire", "alto", "vitara"}, DomainHint: "vehicle", CategoryID: models.CatCarsVehicles},
	{Brand: "Kia", Aliases: []string{"kia", "sportage", "picanto", "sorento"}, DomainHint: "vehicle", CategoryID: models.CatCarsVehicles},
	{Brand: "Isuzu", Aliases: []string{"isuzu", "npr", "fsr"}, DomainHint: "vehicle", CategoryID: models.CatCarsVehicles},
	{Brand: "Sinotruk", Aliases: []string{"sinotruk", "howo"}, DomainHint: "vehicle", CategoryID: models.CatCarsVehicles},
	{Brand: "Bosch", Aliases: []string{"bosch"}, DomainHint: "tool", CategoryID: models.CatPowerTools},
	{Brand: "Makita", Aliases: []string{"makita"}, DomainHint: "tool", CategoryID: models.CatPowerTools},
	{Brand: "DeWalt", Aliases: []string{"dewalt"}, DomainHint: "tool", CategoryID: models.CatPowerTools},
	{Brand: "Nike", Aliases: []string{"nike", "air jordan", "air force"}, DomainHint: "footwear", CategoryID: models.CatFootwear},
	{Brand: "Adidas", Aliases: []string{"adidas", "yeezy"}, DomainHint: "footwear", CategoryID: models.CatFootwear},
}

var (
	whitespaceRe  = regexp.MustCompile(`\s+`)
	appleTechRe   = regexp.MustCompile(`(?i)\b(iphone|ipad|macbook|imac|airpods|mac\s+mini|mac\s+pro|watch|apple\s+(tv|pencil|store|silicon))\b`)
	storageAttrRe = regexp.MustCompile(`(?i)\b(\d{2,4})\s?(gb|tb)\b`)
	ramAttrRe     = regexp.MustCompile(`(?i)\b(\d{1,3})\s?(gb)\s?(ram|memory)\b`)
	ambiguousHint = map[string]string{
		"apple":  "Did you mean Apple electronics (iPhone, MacBook, iPad) or fresh apples / fruit?",
		"drill":  "Did you mean a power drill tool, drilling service, or agricultural seed drill?",
		"camera": "Did you mean a photography camera, CCTV security camera, or videography service?",
		"mouse":  "Did you mean a computer mouse or pet/pest related items?",
		"bank":   "Did you mean banking/financial services, power bank, or river/land bank?",
		"crane":  "Did you mean heavy lifting crane machinery or origami/decor?",
	}
)

func levenshteinDist(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	la, lb := len(ra), len(rb)
	if la == 0 {
		return lb
	}
	if lb == 0 {
		return la
	}
	prev := make([]int, lb+1)
	curr := make([]int, lb+1)
	for j := 0; j <= lb; j++ {
		prev[j] = j
	}
	for i := 1; i <= la; i++ {
		curr[0] = i
		for j := 1; j <= lb; j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			m := curr[j-1] + 1
			if prev[j]+1 < m {
				m = prev[j] + 1
			}
			if prev[j-1]+cost < m {
				m = prev[j-1] + cost
			}
			curr[j] = m
		}
		copy(prev, curr)
	}
	return prev[lb]
}

// extractConditionIntent distinguishes physical item conditions ("Used", "New") from taxonomy concepts.
func extractConditionIntent(normalized string) (detectedCondition, strippedQuery string, conditionOnly bool) {
	trimmed := strings.TrimSpace(normalized)
	exactCondMap := map[string]string{
		"used": "used", "second hand": "used", "second-hand": "used", "secondhand": "used",
		"pre-owned": "used", "pre owned": "used", "refurbished": "used", "fair": "used", "like new": "used",
		"ያገለገለ": "used", "haaraa": "new", "brand new": "new", "new": "new", "አዲስ": "new",
	}
	if c, ok := exactCondMap[trimmed]; ok {
		return c, "", true
	}
	words := strings.Fields(trimmed)
	var kept []string
	for _, w := range words {
		switch w {
		case "used", "secondhand", "pre-owned", "refurbished", "ያገለገለ":
			if detectedCondition == "" {
				detectedCondition = "used"
			}
		case "new", "brand-new", "አዲስ", "haaraa":
			if detectedCondition == "" {
				detectedCondition = "new"
			}
		default:
			kept = append(kept, w)
		}
	}
	stripped := strings.TrimSpace(strings.Join(kept, " "))
	if detectedCondition != "" && stripped == "" {
		return detectedCondition, "", true
	}
	return detectedCondition, stripped, false
}

// extractAttributeIntent recognizes specification values ("256 GB", "16GB RAM") without treating them as categories.
func extractAttributeIntent(normalized string) (attrs map[string]string, strippedQuery string, attrOnly bool) {
	attrs = make(map[string]string)
	work := strings.TrimSpace(normalized)

	if m := ramAttrRe.FindStringSubmatch(work); len(m) >= 3 {
		attrs["ram_gb"] = strings.ToUpper(m[1] + m[2])
		work = strings.TrimSpace(ramAttrRe.ReplaceAllString(work, " "))
	}
	if m := storageAttrRe.FindStringSubmatch(work); len(m) >= 3 {
		attrs["storage_gb"] = strings.ToUpper(m[1] + m[2])
		work = strings.TrimSpace(storageAttrRe.ReplaceAllString(work, " "))
	}
	work = whitespaceRe.ReplaceAllString(work, " ")
	if len(attrs) > 0 && strings.TrimSpace(work) == "" {
		return attrs, "", true
	}
	return attrs, strings.TrimSpace(work), false
}

var (
	tiMarkers = []string{"ኣብ", "ተሌፎን", "ሞባይል", "ስራሕ", "ገዛ", "ከባቢ", "ምሸት", "ንብረት", "ኤሌክትሮኒክስ", "ኮምፒዩተር"}
	omMarkers = []string{"bilbila", "mana", "konkolaataa", "hojii", "kiraa", "kompiitara", "meeshaa", "qonna", "barnoota", "beeksis"}
)

// DetectLanguageAndNormalize normalizes whitespace/casing without altering the caller's preserved title.
func DetectLanguageAndNormalize(rawQuery, preferredLang string) (preserved string, normalized string, detectedLang string) {
	preserved = strings.TrimSpace(rawQuery)
	normalized = strings.ToLower(strings.TrimSpace(whitespaceRe.ReplaceAllString(preserved, " ")))

	hasEthiopic := false
	for _, r := range preserved {
		if r >= 0x1200 && r <= 0x137F {
			hasEthiopic = true
			break
		}
	}

	if hasEthiopic {
		if preferredLang == "ti" {
			return preserved, normalized, "ti"
		}
		for _, tok := range tiMarkers {
			if strings.Contains(preserved, tok) {
				return preserved, normalized, "ti"
			}
		}
		return preserved, normalized, "am"
	}

	if preferredLang == "om" || preferredLang == "or" {
		return preserved, normalized, "om"
	}
	for _, tok := range omMarkers {
		if strings.Contains(normalized, tok) {
			return preserved, normalized, "om"
		}
	}

	switch preferredLang {
	case "am", "om", "ti", "en":
		return preserved, normalized, preferredLang
	default:
		return preserved, normalized, "en"
	}
}

func extractBrandAndModel(preserved, normalized string) (brand, model, impliedConcept, subtypeHint, osHint, brandTypoFix string, isBrandOnly bool, impliedCategoryID int) {
	tokens := strings.Fields(preserved)
	lowerTokens := strings.Fields(normalized)

	for _, rule := range knownBrandRules {
		matched := false
		matchedAliasLen := 0
		for _, alias := range rule.Aliases {
			a := strings.TrimSpace(alias)
			for idx, lt := range lowerTokens {
				if lt == a || (strings.HasPrefix(lt, a) && len(a) >= 4) {
					matched = true
					matchedAliasLen = idx
					break
				}
			}
			if !matched && strings.Contains(a, " ") && strings.Contains(normalized, a) {
				matched = true
				break
			}
			if matched {
				break
			}
		}
		if !matched {
			continue
		}

		brand = rule.Brand
		subtypeHint = rule.SubtypeHint
		osHint = rule.OS
		impliedCategoryID = rule.CategoryID
		isBrandOnly = len(lowerTokens) == 1 && lowerTokens[0] == strings.ToLower(rule.Brand)

		switch rule.DomainHint {
		case "smartphone":
			impliedConcept = "smartphone"
			// Laptops made by Apple
			if strings.Contains(normalized, "macbook") || strings.Contains(normalized, "imac") {
				impliedConcept = "laptop"
				impliedCategoryID = models.CatLaptops
				subtypeHint = ""
				osHint = "macOS"
			} else if strings.Contains(normalized, "ipad") {
				impliedConcept = "tablet"
				subtypeHint = ""
				osHint = "iPadOS"
			}
		case "laptop":
			impliedConcept = "laptop"
		case "desktop":
			impliedConcept = "desktop pc"
		case "vehicle":
			impliedConcept = "car"
		case "camera":
			impliedConcept = "camera"
		case "tool":
			impliedConcept = "power drill"
		case "footwear":
			impliedConcept = "shoes"
		}

		// Extract model tokens right after the brand token
		if len(tokens) > 1 {
			var modelParts []string
			for idx, tok := range tokens {
				lt := strings.ToLower(tok)
				if idx == matchedAliasLen && lt == strings.ToLower(brand) {
					continue
				}
				if lt == "for" || lt == "sale" || lt == "rent" || lt == "price" || lt == "new" || lt == "used" {
					break
				}
				modelParts = append(modelParts, tok)
			}
			model = strings.TrimSpace(strings.Join(modelParts, " "))
		} else if !isBrandOnly && len(tokens) == 1 && !strings.EqualFold(tokens[0], brand) {
			// Model entered without explicit brand prefix (e.g. "Corolla", "iPhone")
			model = tokens[0]
		}
		break
	}

	// Safe fuzzy brand typo recovery for single/multi-token inputs (e.g., "Samsng" -> "Samsung")
	if brand == "" && len(lowerTokens) > 0 {
		for _, tok := range lowerTokens {
			if len(tok) < 5 {
				continue
			}
			maxDist := 1
			if len(tok) >= 7 {
				maxDist = 2
			}
			for _, rule := range knownBrandRules {
				target := strings.ToLower(rule.Brand)
				if len(target) >= 5 && levenshteinDist(tok, target) <= maxDist {
					brand = rule.Brand
					brandTypoFix = rule.Brand
					subtypeHint = rule.SubtypeHint
					osHint = rule.OS
					impliedCategoryID = rule.CategoryID
					if rule.DomainHint == "smartphone" {
						impliedConcept = "smartphone"
					} else if rule.DomainHint != "" {
						impliedConcept = rule.DomainHint
					}
					isBrandOnly = len(lowerTokens) == 1
					break
				}
			}
			if brand != "" {
				break
			}
		}
	}

	// Explicit model/OS/category phrasing overrides
	if strings.Contains(normalized, "macbook") {
		brand = "Apple"
		impliedCategoryID = models.CatLaptops
		impliedConcept = "laptop"
		subtypeHint = ""
		osHint = "macOS"
		isBrandOnly = false
	} else if strings.Contains(normalized, "gaming pc") || strings.Contains(normalized, "gaming computer") || strings.Contains(normalized, "desktop pc") || strings.Contains(preserved, "ጌሚንግ ፒሲ") || strings.Contains(preserved, "ዴስክቶፕ") {
		impliedCategoryID = models.CatDesktopPC
		impliedConcept = "desktop pc"
		isBrandOnly = false
	} else if strings.Contains(normalized, "android") && brand == "" {
		subtypeHint = "android-smartphones"
		osHint = "Android"
	}

	return brand, model, impliedConcept, subtypeHint, osHint, brandTypoFix, isBrandOnly, impliedCategoryID
}

func isServiceOrNonProductCategory(c models.CategoryIntentCandidate) bool {
	s := strings.ToLower(c.Slug + " " + c.NameEn + " " + c.Hierarchy)
	return strings.Contains(s, "repair") || strings.Contains(s, "service") || strings.Contains(s, "cafe") || strings.Contains(s, "rental")
}

func isAnnouncementOrServiceCategory(c models.CategoryHierarchy) bool {
	// Use the authoritative set of announcement category IDs from constants
	// rather than brittle substring matching on names (which would misfire on
	// "Job Tools", "Event Lighting", "Service Road", etc.).
	announcementIDs := map[int]bool{
		models.CatJobVacancy:               true,
		models.CatRecruitment:              true,
		models.CatProfessionalAvailability: true,
		models.CatServiceAnnouncement:      true,
		models.CatBusinessOpportunity:      true,
		models.CatEvent:                    true,
		models.CatCommunityNotice:          true,
		models.CatJobSoftwareEngineer:      true,
		models.CatJobAccountant:            true,
		models.CatJobElectrician:           true,
		models.CatJobGraphicDesigner:       true,
		models.CatJobDriver:                true,
		models.CatJobTeacher:               true,
		models.CatJobHealthcare:            true,
		models.CatJobCivilEngineer:         true,
		models.CatJobSalesMarketing:        true,
		models.CatJobSecurity:              true,
		models.CatJobHospitality:           true,
		models.CatJobCleaning:              true,
		models.CatSrvSoftwareDev:           true,
		models.CatSrvElectrician:           true,
		models.CatSrvPlumber:               true,
		models.CatSrvGraphicDesigner:       true,
		models.CatSrvSalesMarketing:        true,
		models.CatSrvCleaning:              true,
	}
	return announcementIDs[c.ID]
}

func isRentableCategory(c models.CategoryHierarchy) bool {
	s := strings.ToLower(c.Slug + " " + c.NameEn)
	return strings.Contains(s, "apartment") || strings.Contains(s, "house") || strings.Contains(s, "villa") || strings.Contains(s, "condo") || strings.Contains(s, "office") || strings.Contains(s, "shop") || strings.Contains(s, "warehouse") || strings.Contains(s, "real estate") || strings.Contains(s, "car") || strings.Contains(s, "vehicle") || strings.Contains(s, "truck") || strings.Contains(s, "equipment") || strings.Contains(s, "machinery") || strings.Contains(s, "drill") || strings.Contains(s, "camera") || strings.Contains(s, "generator") || strings.Contains(s, "tent") || strings.Contains(s, "tool")
}

// ClassifyListingInput performs product-name-first semantic classification without altering the user's title.
func (s *ClassificationService) ClassifyListingInput(ctx context.Context, req models.ClassifyProductRequest) (*models.ClassifyProductResponse, error) {
	preserved, normalized, detectedLang := DetectLanguageAndNormalize(req.Query, req.Lang)
	activity := strings.ToLower(strings.TrimSpace(req.Activity))
	if activity != "rent" && activity != "announce" {
		activity = "sale"
	}

	resp := &models.ClassifyProductResponse{
		PreservedTitle:   preserved,
		NormalizedQuery:  normalized,
		DetectedLanguage: detectedLang,
		Activity:         activity,
		ConfidenceTier:   "LOW",
		MatchLevel:       "NONE",
	}
	if normalized == "" {
		return resp, nil
	}

	if activity == "announce" {
		s.resolveAnnouncementClassification(ctx, resp, req, normalized, detectedLang)
		resp.InputRole = "announcement"
		return resp, nil
	}

	// 1. Distinguish pure condition queries ("Used", "New") so condition never becomes a category
	detectedCond, condStripped, condOnly := extractConditionIntent(normalized)
	if detectedCond != "" {
		resp.DetectedCondition = detectedCond
		if condOnly {
			resp.InputRole = "condition"
			resp.HasMatch = true
			resp.ConfidenceTier = "HIGH"
			resp.MatchLevel = "CONDITION_FILTER"
			resp.ClassificationHint = fmt.Sprintf("Condition filter recognized: %s (not a product category)", detectedCond)
			return resp, nil
		}
	}

	// 2. Distinguish specification/attribute queries ("256 GB", "16GB RAM") so attributes never become categories
	extractedAttrs, attrStripped, attrOnly := extractAttributeIntent(normalized)
	prefilled := make(map[string]interface{})
	for k, v := range extractedAttrs {
		prefilled[k] = v
	}
	if attrOnly {
		resp.InputRole = "attribute"
		resp.HasMatch = true
		resp.ConfidenceTier = "HIGH"
		resp.MatchLevel = "ATTRIBUTE_SPEC"
		resp.PrefilledAttributes = prefilled
		resp.ClassificationHint = "Specification attribute detected (not a category or subtype)"
		return resp, nil
	}

	queryForTaxonomy := preserved
	normForTaxonomy := normalized
	if detectedCond != "" && condStripped != "" && !condOnly {
		queryForTaxonomy = condStripped
		normForTaxonomy = condStripped
	} else if len(extractedAttrs) > 0 && attrStripped != "" && !attrOnly {
		queryForTaxonomy = attrStripped
		normForTaxonomy = attrStripped
	}

	brand, model, impliedConcept, subtypeHint, osHint, brandTypoFix, isBrandOnly, impliedCategoryID := extractBrandAndModel(queryForTaxonomy, normForTaxonomy)
	resp.DetectedBrand = brand
	resp.DetectedModel = model
	resp.IsBrandOnly = isBrandOnly
	if brandTypoFix != "" {
		resp.SuggestedCorrection = brandTypoFix
	}

	if brand != "" {
		prefilled["brand"] = brand
	}
	if model != "" {
		prefilled["model"] = model
	}
	if osHint != "" {
		prefilled["operating_system"] = osHint
	}
	if len(prefilled) > 0 {
		resp.PrefilledAttributes = prefilled
	}

	// Build query candidate sequence: raw query -> stripped -> extracted concept (e.g. Samsung Galaxy S25 -> smartphone)
	lookupTerms := []string{queryForTaxonomy}
	if impliedConcept != "" && impliedConcept != normForTaxonomy {
		lookupTerms = append(lookupTerms, impliedConcept)
	}

	var intentResp *models.CategoryIntentResponse
	var entityResults []models.EntityResolutionResult

	for _, term := range lookupTerms {
		if s.hierarchyRepo != nil {
			ir, iErr := s.hierarchyRepo.ResolveCategoryIntent(ctx, term, detectedLang, req.ClassificationSystemCode)
			if iErr == nil && ir != nil && (ir.HasIntent || len(ir.Alternatives) > 0) {
				if intentResp == nil || (brand != "" && intentResp.Category == nil) {
					intentResp = ir
				}
				// Prefer a product category over service/cafe branches when brand/concept matched clearly
				if ir.Category != nil && intentResp.Category != nil &&
					strings.Contains(strings.ToLower(intentResp.Category.Slug+" "+intentResp.Category.NameEn), "cafe") &&
					!strings.Contains(strings.ToLower(ir.Category.Slug+" "+ir.Category.NameEn), "cafe") {
					intentResp = ir
				}
			}
		}
		if s.entityRepo != nil && len(entityResults) == 0 {
			ers, eErr := s.entityRepo.ResolveCanonicalEntity(ctx, term, detectedLang, 8)
			if eErr == nil && len(ers) > 0 {
				entityResults = ers
			}
		}
		if intentResp != nil && intentResp.Category != nil && len(entityResults) > 0 {
			break
		}
	}

	// Handle explicit Desktop/Gaming PC or Sofa product preference if DB search landed on service/cafe
	if impliedCategoryID > 0 && s.hierarchyRepo != nil {
		if preferredCat, pErr := s.hierarchyRepo.GetByID(ctx, impliedCategoryID, detectedLang); pErr == nil && preferredCat != nil {
			if !selectableListingCategory(ctx, s.hierarchyRepo, preferredCat.ID, req.ClassificationSystemCode) {
				preferredCat = nil
			}
			if preferredCat != nil {
				if intentResp == nil {
					intentResp = &models.CategoryIntentResponse{HasIntent: true}
				}
				if intentResp.Category == nil || isServiceOrNonProductHierarchy(intentResp.Category) || impliedCategoryID == models.CatDesktopPC || impliedCategoryID == models.CatLaptops {
					intentResp.Category = preferredCat
					intentResp.Breadcrumbs = preferredCat.Breadcrumbs
					intentResp.ConfidenceTier = "HIGH"
					intentResp.HasIntent = true
				}
			}
		}
	}

	if strings.Contains(normalized, "sofa") || strings.Contains(normalized, "couch") || strings.Contains(normalized, "ሶፋ") || strings.Contains(normalized, "ሶፋው") {
		if s.hierarchyRepo != nil && intentResp != nil && intentResp.Category != nil && strings.Contains(strings.ToLower(intentResp.Category.NameEn), "repair") {
			if sofaCat, cErr := s.hierarchyRepo.GetByID(ctx, models.CatSofas, detectedLang); cErr == nil && sofaCat != nil &&
				selectableListingCategory(ctx, s.hierarchyRepo, sofaCat.ID, req.ClassificationSystemCode) {
				intentResp.Category = sofaCat
				intentResp.Breadcrumbs = sofaCat.Breadcrumbs
			}
		}
	}

	// Select primary canonical entity if available
	if len(entityResults) > 0 {
		top := entityResults[0]
		if s.entityRepo != nil {
			if full, fErr := s.entityRepo.GetEntityByID(ctx, top.EntityID); fErr == nil && full != nil {
				resp.CanonicalEntity = full
				resp.DiscoveryPaths = full.DiscoveryPaths
			}
		}
		if resp.CanonicalEntity == nil {
			resp.CanonicalEntity = &models.CanonicalEntity{
				ID:                top.EntityID,
				CanonicalNameEn:   top.CanonicalNameEn,
				CanonicalNameAm:   top.CanonicalNameAm,
				CanonicalSlug:     top.CanonicalSlug,
				EntityNature:      top.EntityNature,
				EntityType:        top.EntityType,
				ShortDefinitionEn: top.ShortDefinitionEn,
				ShortDefinitionAm: top.ShortDefinitionAm,
				PrimaryCategoryID: top.PrimaryCategoryID,
			}
		}
		resp.ConfidenceTier = top.ConfidenceTier
		resp.MatchLevel = strings.ToUpper(top.MatchMethod)

		// Attach primary category from canonical entity when intent lacked or mismatched for brand+model
		if (intentResp == nil || intentResp.Category == nil || (brand != "" && top.PrimaryCategoryID != nil && *top.PrimaryCategoryID != intentResp.Category.ID && impliedCategoryID == 0)) && top.PrimaryCategoryID != nil && s.hierarchyRepo != nil {
			if cat, cErr := s.hierarchyRepo.GetByID(ctx, *top.PrimaryCategoryID, detectedLang); cErr == nil && cat != nil {
				if !selectableListingCategory(ctx, s.hierarchyRepo, cat.ID, req.ClassificationSystemCode) {
					cat = nil
				}
				if cat == nil {
					// Canonical entities may have parent or cross-system category links; keep them as entity hints only.
				} else {
					if intentResp == nil {
						intentResp = &models.CategoryIntentResponse{HasIntent: true}
					}
					intentResp.Category = cat
					intentResp.Breadcrumbs = cat.Breadcrumbs
					intentResp.HasIntent = true
				}
			}
		}

		// Typo suggestion ONLY for actual misspellings/phonetic matches when no brand+model was extracted
		if brand == "" && model == "" {
			methodUpper := strings.ToUpper(top.MatchMethod)
			isTypoMethod := strings.Contains(methodUpper, "FUZZY") || strings.Contains(methodUpper, "TRIGRAM") || strings.Contains(methodUpper, "PHONETIC") || strings.Contains(methodUpper, "TYPO")
			if isTypoMethod && top.SuggestedCorrection != "" && strings.ToLower(top.SuggestedCorrection) != normalized {
				// Do not flag well-known localized names (e.g. phone, bilbila, ስልክ)
				if normalized != "phone" && normalized != "bilbila" && normalized != "ስልክ" && normalized != "mobile" {
					resp.SuggestedCorrection = top.SuggestedCorrection
				}
			}
		}
	}

	if intentResp != nil {
		resp.Candidates = intentResp.Alternatives
		resp.IsAmbiguous = intentResp.IsAmbiguous
		if intentResp.Category != nil {
			resp.HasMatch = true
			resp.PrimaryCategory = intentResp.Category
			if len(resp.PrimaryCategory.Breadcrumbs) == 0 && len(intentResp.Breadcrumbs) > 0 {
				resp.PrimaryCategory.Breadcrumbs = intentResp.Breadcrumbs
			}
			if len(resp.DiscoveryPaths) == 0 && len(intentResp.DiscoveryPaths) > 0 {
				resp.DiscoveryPaths = intentResp.DiscoveryPaths
			}
			if resp.ConfidenceTier == "LOW" && intentResp.ConfidenceTier != "" {
				resp.ConfidenceTier = intentResp.ConfidenceTier
			}
			if resp.MatchLevel == "NONE" {
				resp.MatchLevel = "CATEGORY_INTENT"
			}
		}
	}

	// Direct search fallback returns suggestions only. Broad text search is not strong enough to assign a category.
	if !resp.HasMatch && s.hierarchyRepo != nil {
		searchResults, sErr := s.hierarchyRepo.SearchLeafCategories(ctx, normalized, detectedLang, 8, req.ClassificationSystemCode)
		if sErr == nil && len(searchResults) > 0 {
			seenCandidates := make(map[int]bool)
			roots := make(map[string]bool)
			for _, existing := range resp.Candidates {
				seenCandidates[existing.ID] = true
				if root := extractCategoryRootFromPath(existing.Path); root != "" {
					roots[root] = true
				}
			}
			for _, sr := range searchResults {
				if seenCandidates[sr.ID] {
					continue
				}
				resp.Candidates = append(resp.Candidates, models.CategoryIntentCandidate{
					ID: sr.ID, Name: sr.Name, NameEn: sr.NameEn, NameAm: sr.NameAm,
					NameOm: sr.NameOm, NameTi: sr.NameTi,
					ClassificationSystemCode: sr.ClassificationSystemCode, NeedsReview: sr.NeedsReview,
					Slug: sr.Slug, Level: sr.Level,
					Path: sr.Path, Hierarchy: sr.Hierarchy, Breadcrumbs: sr.Breadcrumbs,
					Score: sr.Score, MatchSource: "CATALOG_SEARCH",
				})
				seenCandidates[sr.ID] = true
				if root := extractCategoryRootFromPath(sr.Path); root != "" {
					roots[root] = true
				}
			}
			resp.IsAmbiguous = resp.IsAmbiguous || len(roots) > 1
			if resp.IsAmbiguous && resp.ClarificationPrompt == "" {
				resp.ClarificationPrompt = "Several category branches may fit. Choose the right category before publishing."
			} else if resp.ClassificationHint == "" {
				resp.ClassificationHint = "Category suggestions found. Confirm the correct category before publishing."
			}
			if resp.MatchLevel == "NONE" {
				resp.MatchLevel = "CATALOG_SUGGESTION"
			}
			if resp.ConfidenceTier == "" || resp.ConfidenceTier == "HIGH" {
				resp.ConfidenceTier = "LOW"
			}
		}
	}

	// Ambiguity analysis
	baseToken := strings.TrimSpace(normalized)
	if hint, ok := ambiguousHint[baseToken]; ok && !appleTechRe.MatchString(normalized) {
		resp.IsAmbiguous = true
		resp.ClarificationPrompt = hint
		// Ensure Apple shows both Electronics and Fruits/Agriculture options if search only surfaced one side
		if baseToken == "apple" && s.hierarchyRepo != nil {
			fruitHits, _ := s.hierarchyRepo.SearchLeafCategories(ctx, "fruits", detectedLang, 2, req.ClassificationSystemCode)
			techHits, _ := s.hierarchyRepo.SearchLeafCategories(ctx, "smartphone", detectedLang, 2, req.ClassificationSystemCode)
			seenIDs := map[int]bool{}
			for _, c := range resp.Candidates {
				seenIDs[c.ID] = true
			}
			for _, hit := range append(techHits, fruitHits...) {
				if seenIDs[hit.ID] || (resp.PrimaryCategory != nil && resp.PrimaryCategory.ID == hit.ID) {
					continue
				}
				seenIDs[hit.ID] = true
				resp.Candidates = append(resp.Candidates, models.CategoryIntentCandidate{
					ID:          hit.ID,
					Name:        hit.Name,
					NameEn:      hit.NameEn,
					NameAm:      hit.NameAm,
					Slug:        hit.Slug,
					Level:       hit.Level,
					Path:        hit.Path,
					Hierarchy:   hit.Hierarchy,
					Breadcrumbs: hit.Breadcrumbs,
					Score:       0.75,
					MatchSource: "DISAMBIGUATION",
				})
			}
		}
	} else if intentResp != nil && intentResp.IsAmbiguous && len(resp.Candidates) > 1 && brand == "" {
		resp.IsAmbiguous = true
		resp.ClarificationPrompt = fmt.Sprintf("Multiple categories match \"%s\". Confirm the best match below.", preserved)
	}

	// Load child subtypes & pick smart subtype when brand/hint indicates one
	if resp.PrimaryCategory != nil && s.hierarchyRepo != nil {
		children, chErr := s.hierarchyRepo.GetChildrenChips(ctx, resp.PrimaryCategory.ID, detectedLang, req.ClassificationSystemCode)
		if chErr == nil && len(children) > 0 {
			resp.Subtypes = children
			if subtypeHint != "" {
				for i := range children {
					if strings.EqualFold(children[i].Slug, subtypeHint) || strings.Contains(strings.ToLower(children[i].Slug), strings.Split(subtypeHint, "-")[0]) {
						chip := children[i]
						resp.SuggestedSubtype = &chip
						break
					}
				}
			}
		}
	}

	// Load dynamic database attributes for selected subtype (preferred) or primary category
	attrCatID := 0
	if resp.SuggestedSubtype != nil {
		attrCatID = resp.SuggestedSubtype.ID
	} else if resp.PrimaryCategory != nil {
		attrCatID = resp.PrimaryCategory.ID
	}

	if attrCatID > 0 {
		var attrs []models.ApplicableAttribute
		if s.attributeRepo != nil {
			attrs, _ = s.attributeRepo.GetCategoryAttributes(ctx, attrCatID)
		}
		if len(attrs) == 0 && s.repo != nil {
			eff, effErr := s.repo.GetEffectiveAttributes(ctx, attrCatID)
			if effErr == nil {
				for _, ea := range eff {
					var rules map[string]interface{}
					if len(ea.ValidationRules) > 0 {
						_ = json.Unmarshal(ea.ValidationRules, &rules)
					}
					attrs = append(attrs, models.ApplicableAttribute{
						AttributeID:     ea.AttributeID,
						NameEn:          ea.NameEn,
						NameAm:          ea.NameAm,
						NameOm:          ea.NameOm,
						NameTi:          ea.NameTi,
						Slug:            ea.Slug,
						DataType:        ea.DataType,
						ValidationRules: rules,
						Unit:            ea.Unit,
						IsRequired:      ea.IsRequired,
						IsFilterable:    ea.IsFilterable,
						IsSearchable:    ea.IsSearchable,
						DisplayOrder:    ea.DisplayOrder,
					})
				}
			}
		}
		resp.ApplicableAttributes = attrs
	}

	if len(prefilled) > 0 {
		resp.PrefilledAttributes = prefilled
	}

	// Assign explicit contextual InputRole for SearchBar and Listing Studio
	switch {
	case resp.IsBrandOnly:
		resp.InputRole = "brand"
		resp.ClassificationHint = fmt.Sprintf("Brand detected: %s — browse products by %s without treating the brand as a standalone category family.", resp.DetectedBrand, resp.DetectedBrand)
	case resp.DetectedModel != "":
		resp.InputRole = "model"
		resp.ClassificationHint = fmt.Sprintf("Specific model detected (%s) — resolved to canonical product category with separated brand & model.", resp.DetectedModel)
	case resp.PrimaryCategory != nil:
		switch {
		case resp.PrimaryCategory.Level == 0:
			resp.InputRole = "root_family"
		case resp.PrimaryCategory.Level == 1:
			resp.InputRole = "category"
		case resp.PrimaryCategory.IsLeaf:
			resp.InputRole = "leaf"
		default:
			resp.InputRole = "subtype"
		}
	}

	// Rank alternatives cleanly by activity fit
	if len(resp.Candidates) > 1 {
		sort.SliceStable(resp.Candidates, func(i, j int) bool {
			return candidateActivityScore(resp.Candidates[i], activity) > candidateActivityScore(resp.Candidates[j], activity)
		})
	}

	return resp, nil
}

func extractCategoryRootFromPath(path string) string {
	trimmed := strings.Trim(path, "/")
	if trimmed == "" {
		return ""
	}
	root, _, _ := strings.Cut(trimmed, "/")
	return root
}

func isServiceOrNonProductHierarchy(cat *models.CategoryHierarchy) bool {
	if cat == nil {
		return false
	}
	s := strings.ToLower(cat.Slug + " " + cat.NameEn)
	return strings.Contains(s, "cafe") || strings.Contains(s, "repair")
}

func scoreSearchResultForActivity(results []models.CategorySearchResult, activity string) int {
	bestIdx := 0
	bestScore := -1e9
	for i, r := range results {
		sc := r.Score
		low := strings.ToLower(r.Slug + " " + r.NameEn + " " + r.Hierarchy)
		hasService := strings.Contains(low, "repair") || strings.Contains(low, "service") || strings.Contains(low, "cafe") || strings.Contains(low, "job")
		switch activity {
		case "announce":
			if hasService || strings.Contains(low, "event") || strings.Contains(low, "notice") {
				sc += 0.4
			}
		case "rent":
			if strings.Contains(low, "apartment") || strings.Contains(low, "house") || strings.Contains(low, "vehicle") || strings.Contains(low, "car") || strings.Contains(low, "tool") || strings.Contains(low, "equipment") {
				sc += 0.35
			}
		default: // sale
			if hasService {
				sc -= 0.35
			}
		}
		if r.IsLeaf {
			sc += 0.1
		}
		if sc > bestScore {
			bestScore = sc
			bestIdx = i
		}
	}
	return bestIdx
}

func candidateActivityScore(c models.CategoryIntentCandidate, activity string) float64 {
	sc := c.Score
	switch activity {
	case "announce":
		if isServiceOrNonProductCategory(c) || strings.Contains(strings.ToLower(c.Hierarchy), "job") {
			sc += 0.3
		}
	case "sale":
		if isServiceOrNonProductCategory(c) {
			sc -= 0.3
		}
	}
	return sc
}

// Unused import guard for unicode helper if needed
var _ = unicode.IsLetter
