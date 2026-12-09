package models

import "time"

// Category represents the legacy flat category structure (kept for backward compatibility)
type Category struct {
	ID        int        `json:"id"`
	Name      string     `json:"name"` // default display name (English)
	Slug      string     `json:"slug"`
	NameEn    string     `json:"name_en"`
	NameAm    string     `json:"name_am"`
	NameOr    string     `json:"name_or"`
	NameTi    string     `json:"name_ti"`
	SortOrder int        `json:"sort_order"`
	IsActive  bool       `json:"is_active"`
	ParentID  *int       `json:"parent_id,omitempty"`
	Children  []Category `json:"children,omitempty"`
}

// CategoryHierarchy represents the new dynamic N-level category system
type CategoryHierarchy struct {
	ID                       int                       `json:"id"`
	ParentID                 *int                      `json:"parent_id,omitempty"`
	NameEn                   string                    `json:"name_en"`
	NameAm                   string                    `json:"name_am,omitempty"`
	NameOm                   string                    `json:"name_om,omitempty"` // Afaan Oromo
	NameTi                   string                    `json:"name_ti,omitempty"` // Tigrinya
	ClassificationSystemCode string                    `json:"classification_system_code"`
	Slug                     string                    `json:"slug"`
	Description              string                    `json:"description,omitempty"`
	Level                    int                       `json:"level"`
	Path                     string                    `json:"path"` // Materialized path: /1/5/12/
	DisplayOrder             int                       `json:"display_order"`
	Icon                     string                    `json:"icon,omitempty"`
	ImageURL                 string                    `json:"image_url,omitempty"`
	IsActive                 bool                      `json:"is_active"`
	IsLeaf                   bool                      `json:"is_leaf"` // Can products be attached?
	NeedsReview              bool                      `json:"needs_review"`
	ReviewReasons            []string                  `json:"review_reasons,omitempty"`
	MetaTitle                string                    `json:"meta_title,omitempty"`
	MetaDescription          string                    `json:"meta_description,omitempty"`
	I18N                     map[string]string         `json:"i18n,omitempty"` // Dynamic open i18n map (e.g. {"en": "...", "am": "...", "so": "..."})
	ExternalClassifications  []CategoryStandardMapping `json:"external_classifications,omitempty"`
	CreatedAt                time.Time                 `json:"created_at"`
	UpdatedAt                time.Time                 `json:"updated_at"`

	// Relationships (populated on demand)
	Parent      *CategoryHierarchy   `json:"parent,omitempty"`
	Children    []CategoryHierarchy  `json:"children,omitempty"`
	Breadcrumbs []CategoryBreadcrumb `json:"breadcrumbs,omitempty"`
}

// CategoryStandardMapping is a reviewed crosswalk code safe to expose to clients.
// Runtime category reads return verified mappings only.
type CategoryStandardMapping struct {
	StandardCode    string `json:"standard_code"`
	StandardVersion string `json:"standard_version"`
	ExternalCode    string `json:"external_code"`
	ExternalLabel   string `json:"external_label,omitempty"`
	MappingRelation string `json:"mapping_relation"`
	SourceURI       string `json:"source_uri,omitempty"`
}

// GetName returns the localized name for the requested language with fallback to English and Slug.
func (c CategoryHierarchy) GetName(lang string) string {
	if c.I18N != nil && c.I18N[lang] != "" {
		return c.I18N[lang]
	}
	switch lang {
	case "am":
		if c.NameAm != "" {
			return c.NameAm
		}
	case "om", "or":
		if c.NameOm != "" {
			return c.NameOm
		}
	case "ti":
		if c.NameTi != "" {
			return c.NameTi
		}
	}
	if c.I18N != nil && c.I18N["en"] != "" {
		return c.I18N["en"]
	}
	if c.NameEn != "" {
		return c.NameEn
	}
	return c.Slug
}

// CategoryBreadcrumb represents a single breadcrumb in the category path
type CategoryBreadcrumb struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Slug  string `json:"slug"`
	Level int    `json:"level"`
}

// CategoryWithStats includes product counts for analytics
type CategoryWithStats struct {
	CategoryHierarchy
	ProductCount  int `json:"product_count"`
	ApprovedCount int `json:"approved_count"`
	PendingCount  int `json:"pending_count"`
}

// CategoryTree represents a full category tree structure
type CategoryTree struct {
	ID                       int            `json:"id"`
	ParentID                 *int           `json:"parent_id,omitempty"`
	Name                     string         `json:"name"`
	NameEn                   string         `json:"name_en,omitempty"`
	NameAm                   string         `json:"name_am,omitempty"`
	NameOm                   string         `json:"name_om,omitempty"`
	NameTi                   string         `json:"name_ti,omitempty"`
	ClassificationSystemCode string         `json:"classification_system_code"`
	Slug                     string         `json:"slug"`
	Level                    int            `json:"level"`
	IsLeaf                   bool           `json:"is_leaf"`
	IsActive                 bool           `json:"is_active"`
	NeedsReview              bool           `json:"needs_review"`
	DisplayOrder             int            `json:"display_order"`
	Icon                     string         `json:"icon,omitempty"`
	ImageURL                 string         `json:"image_url,omitempty"`
	Count                    int            `json:"count"` // Product count
	Children                 []CategoryTree `json:"children,omitempty"`
}

// GetName returns the localized name for the requested language with fallback to NameEn.
func (c CategoryTree) GetName(lang string) string {
	switch lang {
	case "am":
		if c.NameAm != "" {
			return c.NameAm
		}
	case "om", "or":
		if c.NameOm != "" {
			return c.NameOm
		}
	case "ti":
		if c.NameTi != "" {
			return c.NameTi
		}
	}
	if c.NameEn != "" {
		return c.NameEn
	}
	return c.Name
}

// PopularCategory holds a category with its recent activity score.
type PopularCategory struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Slug          string `json:"slug"`
	NewListings   int    `json:"new_listings"`
	OrderCount    int    `json:"order_count"`
	ActivityScore int    `json:"activity_score"`
}

// CategorySearchResult represents a rich search result with full hierarchical breadcrumbs
type CategorySearchResult struct {
	ID                       int                  `json:"id"`
	ParentID                 *int                 `json:"parent_id,omitempty"`
	Name                     string               `json:"name"`
	NameEn                   string               `json:"name_en"`
	NameAm                   string               `json:"name_am,omitempty"`
	NameOm                   string               `json:"name_om,omitempty"`
	NameTi                   string               `json:"name_ti,omitempty"`
	ClassificationSystemCode string               `json:"classification_system_code"`
	Slug                     string               `json:"slug"`
	Level                    int                  `json:"level"`
	Path                     string               `json:"path"`
	Hierarchy                string               `json:"hierarchy"`
	Breadcrumbs              []CategoryBreadcrumb `json:"breadcrumbs"`
	IsLeaf                   bool                 `json:"is_leaf"`
	NeedsReview              bool                 `json:"needs_review"`
	Icon                     string               `json:"icon,omitempty"`
	Score                    float64              `json:"score,omitempty"`
}

// CategoryFilter for querying categories
type CategoryFilter struct {
	ParentID     *int
	Level        *int
	IsActive     *bool
	IsLeaf       *bool
	NeedsReview  *bool
	SystemCode   string
	SearchTerm   string
	IncludeStats bool
	Lang         string
	Page         int
	Limit        int
}

// CategoryIntentCandidate represents a candidate branch in multi-source category disambiguation (e.g., 'drill')
type CategoryIntentCandidate struct {
	ID                       int                  `json:"id"`
	Name                     string               `json:"name"`
	NameEn                   string               `json:"name_en"`
	NameAm                   string               `json:"name_am,omitempty"`
	NameOm                   string               `json:"name_om,omitempty"`
	NameTi                   string               `json:"name_ti,omitempty"`
	ClassificationSystemCode string               `json:"classification_system_code"`
	NeedsReview              bool                 `json:"needs_review"`
	Slug                     string               `json:"slug"`
	Level                    int                  `json:"level"`
	Path                     string               `json:"path"`
	Hierarchy                string               `json:"hierarchy"`
	Breadcrumbs              []CategoryBreadcrumb `json:"breadcrumbs"`
	Score                    float64              `json:"score"`
	MatchSource              string               `json:"match_source"`
}

// CategoryChildChip represents an immediate 1-tap subcategory chip for category browsing
type CategoryChildChip struct {
	ID           int    `json:"id"`
	ParentID     *int   `json:"parent_id,omitempty"`
	Name         string `json:"name"`
	NameEn       string `json:"name_en"`
	NameAm       string `json:"name_am,omitempty"`
	Slug         string `json:"slug"`
	Level        int    `json:"level"`
	IsLeaf       bool   `json:"is_leaf"`
	Icon         string `json:"icon,omitempty"`
	ProductCount int    `json:"product_count,omitempty"`
}

// CategoryIntentResponse provides complete discovery data for search bars, navigation ribbons, and filters
type CategoryIntentResponse struct {
	HasIntent           bool                      `json:"has_intent"`
	IsAmbiguous         bool                      `json:"is_ambiguous"` // True if term spans multiple branches (e.g., 'drill')
	Query               string                    `json:"query"`
	InputRole           string                    `json:"input_role,omitempty"`
	IsBrandOnly         bool                      `json:"is_brand_only,omitempty"`
	DetectedBrand       string                    `json:"detected_brand,omitempty"`
	DetectedModel       string                    `json:"detected_model,omitempty"`
	DetectedCondition   string                    `json:"detected_condition,omitempty"`
	PrefilledAttributes map[string]interface{}    `json:"prefilled_attributes,omitempty"`
	ClassificationHint  string                    `json:"classification_hint,omitempty"`
	ClarificationPrompt string                    `json:"clarification_prompt,omitempty"`
	Category            *CategoryHierarchy        `json:"category,omitempty"`     // Authoritative primary category
	Breadcrumbs         []CategoryBreadcrumb      `json:"breadcrumbs,omitempty"`  // e.g. Electronics › Phones
	Children            []CategoryChildChip       `json:"children,omitempty"`     // Valid child subcategories (never unrelated siblings)
	Alternatives        []CategoryIntentCandidate `json:"alternatives,omitempty"` // Other branches if ambiguous
	QuickFilters        IntentQuickFilters        `json:"quick_filters"`
	CanonicalEntity     *CanonicalEntity          `json:"canonical_entity,omitempty"`     // Master semantic canonical entity
	SuggestedCorrection string                    `json:"suggested_correction,omitempty"` // Typo correction (e.g., "phne" -> "Smartphone")
	ConfidenceTier      string                    `json:"confidence_tier,omitempty"`      // HIGH, MEDIUM, LOW
	DiscoveryPaths      []EntityDiscoveryPath     `json:"discovery_paths,omitempty"`      // Knowledge graph cross-discovery paths
}

// IntentQuickFilters contains contextual discovery facets
type IntentQuickFilters struct {
	Modes       []string `json:"modes"`        // ["buy", "rent"]
	Locations   []string `json:"locations"`    // ["Addis Ababa", "Bole", "Hawassa", "Adama"]
	PopularTags []string `json:"popular_tags"` // High-frequency search queries in this category
}
