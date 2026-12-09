package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type categoryMemoryCache struct {
	sync.RWMutex
	roots       map[string][]models.CategoryHierarchy
	trees       map[string][]models.CategoryTree
	byID        map[int]*models.CategoryHierarchy
	bySlug      map[string]*models.CategoryHierarchy
	children    map[int][]models.CategoryHierarchy
	lastUpdated time.Time
}

var globalCategoryCache = &categoryMemoryCache{
	roots:    make(map[string][]models.CategoryHierarchy),
	trees:    make(map[string][]models.CategoryTree),
	byID:     make(map[int]*models.CategoryHierarchy),
	bySlug:   make(map[string]*models.CategoryHierarchy),
	children: make(map[int][]models.CategoryHierarchy),
}

type CategoryHierarchyRepo struct {
	db *pgxpool.Pool
}

func NewCategoryHierarchyRepo(db *pgxpool.Pool) *CategoryHierarchyRepo {
	return &CategoryHierarchyRepo{db: db}
}

// InvalidateCache clears the in-memory cache on write operations
func (r *CategoryHierarchyRepo) InvalidateCache() {
	globalCategoryCache.Lock()
	globalCategoryCache.roots = make(map[string][]models.CategoryHierarchy)
	globalCategoryCache.trees = make(map[string][]models.CategoryTree)
	globalCategoryCache.byID = make(map[int]*models.CategoryHierarchy)
	globalCategoryCache.bySlug = make(map[string]*models.CategoryHierarchy)
	globalCategoryCache.children = make(map[int][]models.CategoryHierarchy)
	globalCategoryCache.lastUpdated = time.Time{}
	globalCategoryCache.Unlock()
}

// GetByID retrieves a category with its breadcrumb path
func (r *CategoryHierarchyRepo) GetByID(ctx context.Context, id int, lang string) (*models.CategoryHierarchy, error) {
	query := `
		SELECT id, parent_id,
		       COALESCE(name_en, ''), COALESCE(name_am, ''), COALESCE(name_om, ''), COALESCE(name_ti, ''),
		       COALESCE(slug, ''), COALESCE(description, ''),
		       level, COALESCE(path, ''), display_order,
		       COALESCE(icon, ''), COALESCE(image_url, ''), is_active, is_leaf,
		       COALESCE(meta_title, ''), COALESCE(meta_description, ''),
		       created_at, updated_at, COALESCE(i18n, '{}'::jsonb),
		       COALESCE(classification_system_code, ''), COALESCE(needs_review, false), COALESCE(review_reasons, '{}'::text[]),
		       COALESCE((
		           SELECT jsonb_agg(jsonb_build_object(
		               'standard_code', m.standard_code,
		               'standard_version', m.standard_version,
		               'external_code', m.external_code,
		               'external_label', m.external_label,
		               'mapping_relation', m.mapping_relation,
		               'source_uri', m.source_uri
		           ) ORDER BY m.standard_code, m.standard_version, m.external_code)
		           FROM category_classification_mappings m
		           WHERE m.category_id = category_hierarchy.id AND m.mapping_status = 'verified'
		       ), '[]'::jsonb)
		FROM category_hierarchy
		WHERE id = $1`

	var cat models.CategoryHierarchy
	var i18nBytes, externalMappingsBytes []byte
	err := r.db.QueryRow(ctx, query, id).Scan(
		&cat.ID, &cat.ParentID, &cat.NameEn, &cat.NameAm, &cat.NameOm, &cat.NameTi,
		&cat.Slug, &cat.Description, &cat.Level, &cat.Path, &cat.DisplayOrder,
		&cat.Icon, &cat.ImageURL, &cat.IsActive, &cat.IsLeaf, &cat.MetaTitle,
		&cat.MetaDescription, &cat.CreatedAt, &cat.UpdatedAt, &i18nBytes,
		&cat.ClassificationSystemCode, &cat.NeedsReview, &cat.ReviewReasons, &externalMappingsBytes,
	)
	if err != nil {
		return nil, err
	}
	if len(i18nBytes) > 0 {
		_ = json.Unmarshal(i18nBytes, &cat.I18N)
	}
	if len(externalMappingsBytes) > 0 {
		_ = json.Unmarshal(externalMappingsBytes, &cat.ExternalClassifications)
	}

	breadcrumbs, err := r.GetBreadcrumbs(ctx, id, lang)
	if err == nil {
		cat.Breadcrumbs = breadcrumbs
	}

	return &cat, nil
}

// GetBySlug retrieves a category by its slug
func (r *CategoryHierarchyRepo) GetBySlug(ctx context.Context, slug string, lang string) (*models.CategoryHierarchy, error) {
	query := `
		SELECT id, parent_id,
		       COALESCE(name_en, ''), COALESCE(name_am, ''), COALESCE(name_om, ''), COALESCE(name_ti, ''),
		       COALESCE(slug, ''), COALESCE(description, ''),
		       level, COALESCE(path, ''), display_order,
		       COALESCE(icon, ''), COALESCE(image_url, ''), is_active, is_leaf,
		       COALESCE(meta_title, ''), COALESCE(meta_description, ''),
		       created_at, updated_at, COALESCE(i18n, '{}'::jsonb),
		       COALESCE(classification_system_code, ''), COALESCE(needs_review, false), COALESCE(review_reasons, '{}'::text[]),
		       COALESCE((
		           SELECT jsonb_agg(jsonb_build_object(
		               'standard_code', m.standard_code,
		               'standard_version', m.standard_version,
		               'external_code', m.external_code,
		               'external_label', m.external_label,
		               'mapping_relation', m.mapping_relation,
		               'source_uri', m.source_uri
		           ) ORDER BY m.standard_code, m.standard_version, m.external_code)
		           FROM category_classification_mappings m
		           WHERE m.category_id = category_hierarchy.id AND m.mapping_status = 'verified'
		       ), '[]'::jsonb)
		FROM category_hierarchy
		WHERE slug = $1`

	var cat models.CategoryHierarchy
	var i18nBytes, externalMappingsBytes []byte
	err := r.db.QueryRow(ctx, query, slug).Scan(
		&cat.ID, &cat.ParentID, &cat.NameEn, &cat.NameAm, &cat.NameOm, &cat.NameTi,
		&cat.Slug, &cat.Description, &cat.Level, &cat.Path, &cat.DisplayOrder,
		&cat.Icon, &cat.ImageURL, &cat.IsActive, &cat.IsLeaf, &cat.MetaTitle,
		&cat.MetaDescription, &cat.CreatedAt, &cat.UpdatedAt, &i18nBytes,
		&cat.ClassificationSystemCode, &cat.NeedsReview, &cat.ReviewReasons, &externalMappingsBytes,
	)
	if err != nil {
		return nil, err
	}
	if len(i18nBytes) > 0 {
		_ = json.Unmarshal(i18nBytes, &cat.I18N)
	}
	if len(externalMappingsBytes) > 0 {
		_ = json.Unmarshal(externalMappingsBytes, &cat.ExternalClassifications)
	}

	breadcrumbs, err := r.GetBreadcrumbs(ctx, cat.ID, lang)
	if err == nil {
		cat.Breadcrumbs = breadcrumbs
	}

	return &cat, nil
}

// GetRoots returns all active root-level categories sorted alphabetically by display language
func (r *CategoryHierarchyRepo) GetRoots(ctx context.Context, lang string, systemCodes ...string) ([]models.CategoryHierarchy, error) {
	if lang == "" {
		lang = "en"
	}
	systemCode := ""
	if len(systemCodes) > 0 {
		systemCode = strings.TrimSpace(systemCodes[0])
	}
	cacheKey := lang + ":" + systemCode

	globalCategoryCache.RLock()
	if cached, ok := globalCategoryCache.roots[cacheKey]; ok && time.Since(globalCategoryCache.lastUpdated) < 15*time.Minute {
		globalCategoryCache.RUnlock()
		return cached, nil
	}
	globalCategoryCache.RUnlock()

	query := `
		SELECT id, parent_id,
		       COALESCE(name_en, ''), COALESCE(name_am, ''), COALESCE(name_om, ''), COALESCE(name_ti, ''),
		       COALESCE(slug, ''), COALESCE(description, ''),
		       level, COALESCE(path, ''), display_order,
		       COALESCE(icon, ''), COALESCE(image_url, ''), is_active, is_leaf,
		       COALESCE(meta_title, ''), COALESCE(meta_description, ''),
		       COALESCE(classification_system_code, ''), COALESCE(needs_review, false), COALESCE(review_reasons, '{}'::text[]),
		       created_at, updated_at
		FROM category_hierarchy
		WHERE parent_id IS NULL AND is_active = true AND is_archived = false
		  AND needs_review = false AND ($1 = '' OR classification_system_code = $1)
		ORDER BY display_order ASC, id ASC`

	rows, err := r.db.Query(ctx, query, systemCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.CategoryHierarchy
	for rows.Next() {
		var cat models.CategoryHierarchy
		err := rows.Scan(
			&cat.ID, &cat.ParentID, &cat.NameEn, &cat.NameAm, &cat.NameOm, &cat.NameTi,
			&cat.Slug, &cat.Description, &cat.Level, &cat.Path, &cat.DisplayOrder,
			&cat.Icon, &cat.ImageURL, &cat.IsActive, &cat.IsLeaf, &cat.MetaTitle,
			&cat.MetaDescription, &cat.ClassificationSystemCode, &cat.NeedsReview, &cat.ReviewReasons,
			&cat.CreatedAt, &cat.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Priority by display_order ASC first (commercial popularity), then deterministic alphabetical by active display name, with ID tie-breaker
	sort.Slice(categories, func(i, j int) bool {
		if categories[i].DisplayOrder != categories[j].DisplayOrder {
			return categories[i].DisplayOrder < categories[j].DisplayOrder
		}
		nameI := strings.ToLower(strings.TrimSpace(categories[i].GetName(lang)))
		nameJ := strings.ToLower(strings.TrimSpace(categories[j].GetName(lang)))
		if nameI != nameJ {
			return nameI < nameJ
		}
		return categories[i].ID < categories[j].ID
	})

	globalCategoryCache.Lock()
	globalCategoryCache.roots[cacheKey] = categories
	globalCategoryCache.lastUpdated = time.Now()
	globalCategoryCache.Unlock()

	return categories, nil
}

// ListCategories retrieves categories with optional filtering
func (r *CategoryHierarchyRepo) ListCategories(ctx context.Context, f models.CategoryFilter) ([]models.CategoryHierarchy, error) {
	var conditions []string
	args := []interface{}{}
	argIdx := 1

	if f.ParentID != nil {
		conditions = append(conditions, fmt.Sprintf("parent_id = $%d", argIdx))
		args = append(args, *f.ParentID)
		argIdx++
	}
	if f.Level != nil {
		conditions = append(conditions, fmt.Sprintf("level = $%d", argIdx))
		args = append(args, *f.Level)
		argIdx++
	}
	if f.IsActive != nil {
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", argIdx))
		args = append(args, *f.IsActive)
		argIdx++
	}
	if f.IsLeaf != nil {
		conditions = append(conditions, fmt.Sprintf("is_leaf = $%d", argIdx))
		args = append(args, *f.IsLeaf)
		argIdx++
	}
	if f.NeedsReview != nil {
		conditions = append(conditions, fmt.Sprintf("needs_review = $%d", argIdx))
		args = append(args, *f.NeedsReview)
		argIdx++
		if !*f.NeedsReview {
			conditions = append(conditions, `NOT EXISTS (
				SELECT 1 FROM category_hierarchy review_ancestor
				WHERE review_ancestor.needs_review = true AND category_hierarchy.path LIKE review_ancestor.path || '%'
			)`)
		}
	}
	if f.SystemCode != "" {
		conditions = append(conditions, fmt.Sprintf("classification_system_code = $%d", argIdx))
		args = append(args, strings.TrimSpace(f.SystemCode))
		argIdx++
	}
	if f.SearchTerm != "" {
		conditions = append(conditions, fmt.Sprintf("(name_en ILIKE $%d OR name_am ILIKE $%d OR name_om ILIKE $%d OR name_ti ILIKE $%d OR slug ILIKE $%d)", argIdx, argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+f.SearchTerm+"%")
		argIdx++
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	limit := f.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	page := f.Page
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	orderClause := "ORDER BY display_order ASC, name_en ASC, id ASC"
	if f.Lang != "" {
		langIdx := argIdx
		args = append(args, f.Lang)
		argIdx++
		orderClause = fmt.Sprintf(`ORDER BY 
			LOWER(TRIM(
				CASE $%d
					WHEN 'am' THEN COALESCE(NULLIF(name_am, ''), name_en)
					WHEN 'om' THEN COALESCE(NULLIF(name_om, ''), name_en)
					WHEN 'or' THEN COALESCE(NULLIF(name_om, ''), name_en)
					WHEN 'ti' THEN COALESCE(NULLIF(name_ti, ''), name_en)
					ELSE name_en
				END
			)) ASC, id ASC`, langIdx)
	}

	query := fmt.Sprintf(`
		SELECT id, parent_id,
		       COALESCE(name_en, ''), COALESCE(name_am, ''), COALESCE(name_om, ''), COALESCE(name_ti, ''),
		       COALESCE(slug, ''), COALESCE(description, ''),
		       level, COALESCE(path, ''), display_order,
		       COALESCE(icon, ''), COALESCE(image_url, ''), is_active, is_leaf,
		       COALESCE(meta_title, ''), COALESCE(meta_description, ''),
		       COALESCE(classification_system_code, ''), COALESCE(needs_review, false), COALESCE(review_reasons, '{}'::text[]),
		       created_at, updated_at
		FROM category_hierarchy
		%s
		%s
		LIMIT $%d OFFSET $%d
	`, whereClause, orderClause, argIdx, argIdx+1)

	args = append(args, limit, offset)

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []models.CategoryHierarchy
	for rows.Next() {
		var cat models.CategoryHierarchy
		err := rows.Scan(
			&cat.ID, &cat.ParentID, &cat.NameEn, &cat.NameAm, &cat.NameOm, &cat.NameTi,
			&cat.Slug, &cat.Description, &cat.Level, &cat.Path, &cat.DisplayOrder,
			&cat.Icon, &cat.ImageURL, &cat.IsActive, &cat.IsLeaf, &cat.MetaTitle,
			&cat.MetaDescription, &cat.ClassificationSystemCode, &cat.NeedsReview, &cat.ReviewReasons,
			&cat.CreatedAt, &cat.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}

	return categories, rows.Err()
}

// GetCategoryTree builds a hierarchical tree with deterministic alphabetical sibling ordering
func (r *CategoryHierarchyRepo) GetCategoryTree(ctx context.Context, lang string, systemCodes ...string) ([]models.CategoryTree, error) {
	return r.GetCategoryTreeWithDepth(ctx, lang, 4, systemCodes...)
}

// GetCategoryTreeWithDepth builds a hierarchical tree up to maxDepth (level < maxDepth).
// If maxDepth <= 0, builds without level restriction.
func (r *CategoryHierarchyRepo) GetCategoryTreeWithDepth(ctx context.Context, lang string, maxDepth int, systemCodes ...string) ([]models.CategoryTree, error) {
	if lang == "" {
		lang = "en"
	}
	systemCode := ""
	if len(systemCodes) > 0 {
		systemCode = strings.TrimSpace(systemCodes[0])
	}

	cacheKey := fmt.Sprintf("%s:%d:%s", lang, maxDepth, systemCode)
	globalCategoryCache.RLock()
	if cached, ok := globalCategoryCache.trees[cacheKey]; ok && time.Since(globalCategoryCache.lastUpdated) < 15*time.Minute {
		globalCategoryCache.RUnlock()
		return cached, nil
	}
	globalCategoryCache.RUnlock()

	query := `
		SELECT c.id, c.parent_id,
		       COALESCE(c.name_en,'') AS name_en,
		       COALESCE(c.name_am,'') AS name_am,
		       COALESCE(c.name_om,'') AS name_om,
		       COALESCE(c.name_ti,'') AS name_ti,
		       COALESCE(c.slug,'') AS slug,
		       c.level, c.is_leaf, c.is_active, c.display_order,
		       COALESCE(c.icon, '') AS icon,
		       COALESCE(c.image_url, '') AS image_url,
	       COALESCE(c.classification_system_code, '') AS classification_system_code,
	       COALESCE(c.needs_review, false) AS needs_review,
		       COALESCE(s.product_count, 0) AS product_count
		FROM category_hierarchy c
		LEFT JOIN (
			SELECT category_hierarchy_id, count(*) AS product_count
			FROM products
			WHERE status = 'approved' AND category_hierarchy_id IS NOT NULL
			GROUP BY category_hierarchy_id
		) s ON s.category_hierarchy_id = c.id
		WHERE c.is_active = true AND c.is_archived = false AND c.needs_review = false
		  AND ($1 <= 0 OR c.level < $1)
		  AND ($2 = '' OR c.classification_system_code = $2)
		  AND NOT EXISTS (
		      SELECT 1 FROM category_hierarchy review_ancestor
		      WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
		  )
		ORDER BY c.level ASC, c.id ASC`

	rows, err := r.db.Query(ctx, query, maxDepth, systemCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	type flatCat struct {
		ID                       int
		ParentID                 *int
		NameEn                   string
		NameAm                   string
		NameOm                   string
		NameTi                   string
		Slug                     string
		Level                    int
		IsLeaf                   bool
		IsActive                 bool
		DisplayOrder             int
		Icon                     string
		ImageURL                 string
		ClassificationSystemCode string
		NeedsReview              bool
		ProductCount             int
	}

	getName := func(fc flatCat, l string) string {
		switch l {
		case "am":
			if fc.NameAm != "" {
				return fc.NameAm
			}
		case "om", "or":
			if fc.NameOm != "" {
				return fc.NameOm
			}
		case "ti":
			if fc.NameTi != "" {
				return fc.NameTi
			}
		}
		if fc.NameEn != "" {
			return fc.NameEn
		}
		return fc.Slug
	}

	var flat []flatCat
	for rows.Next() {
		var fc flatCat
		err := rows.Scan(&fc.ID, &fc.ParentID, &fc.NameEn, &fc.NameAm, &fc.NameOm, &fc.NameTi,
			&fc.Slug, &fc.Level, &fc.IsLeaf, &fc.IsActive, &fc.DisplayOrder, &fc.Icon, &fc.ImageURL,
			&fc.ClassificationSystemCode, &fc.NeedsReview, &fc.ProductCount)
		if err != nil {
			return nil, err
		}
		flat = append(flat, fc)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	// Sibling sorter: priority by DisplayOrder first (commercial popularity), then deterministic alphabetical by active display name, with ID tie-breaker
	sortSiblings := func(nodes []*models.CategoryTree) {
		sort.Slice(nodes, func(i, j int) bool {
			if nodes[i].DisplayOrder != nodes[j].DisplayOrder {
				return nodes[i].DisplayOrder < nodes[j].DisplayOrder
			}
			nameI := strings.ToLower(strings.TrimSpace(nodes[i].Name))
			nameJ := strings.ToLower(strings.TrimSpace(nodes[j].Name))
			if nameI != nameJ {
				return nameI < nameJ
			}
			return nodes[i].ID < nodes[j].ID
		})
	}

	allNodes := make(map[int]*models.CategoryTree, len(flat))
	childrenByParent := make(map[int][]*models.CategoryTree)
	var rootList []*models.CategoryTree

	for _, fc := range flat {
		displayName := getName(fc, lang)

		node := &models.CategoryTree{
			ID:                       fc.ID,
			ParentID:                 fc.ParentID,
			Name:                     displayName,
			NameEn:                   fc.NameEn,
			NameAm:                   fc.NameAm,
			NameOm:                   fc.NameOm,
			NameTi:                   fc.NameTi,
			Slug:                     fc.Slug,
			Level:                    fc.Level,
			IsLeaf:                   fc.IsLeaf,
			IsActive:                 fc.IsActive,
			DisplayOrder:             fc.DisplayOrder,
			Icon:                     fc.Icon,
			ImageURL:                 fc.ImageURL,
			ClassificationSystemCode: fc.ClassificationSystemCode,
			NeedsReview:              fc.NeedsReview,
			Count:                    fc.ProductCount,
			Children:                 []models.CategoryTree{},
		}
		allNodes[fc.ID] = node
	}

	for _, fc := range flat {
		node := allNodes[fc.ID]
		if node == nil {
			continue
		}
		if fc.Level == 0 && (fc.ParentID == nil || *fc.ParentID == 0) {
			rootList = append(rootList, node)
		} else if fc.ParentID != nil && *fc.ParentID > 0 {
			pid := *fc.ParentID
			if _, parentExists := allNodes[pid]; parentExists {
				childrenByParent[pid] = append(childrenByParent[pid], node)
			}
		}
	}

	// Recursively construct tree so each parent maintains its own sorted slice of children at any depth
	var buildTreeRecursive func(parent *models.CategoryTree) models.CategoryTree
	buildTreeRecursive = func(parent *models.CategoryTree) models.CategoryTree {
		res := *parent
		children := childrenByParent[parent.ID]
		if len(children) > 0 {
			sortSiblings(children)
			res.Children = make([]models.CategoryTree, len(children))
			for idx, child := range children {
				res.Children[idx] = buildTreeRecursive(child)
			}
		} else {
			res.Children = []models.CategoryTree{}
		}
		return res
	}

	sortSiblings(rootList)
	roots := make([]models.CategoryTree, len(rootList))
	for i, root := range rootList {
		roots[i] = buildTreeRecursive(root)
	}

	globalCategoryCache.Lock()
	if globalCategoryCache.trees == nil {
		globalCategoryCache.trees = make(map[string][]models.CategoryTree)
	}
	globalCategoryCache.trees[cacheKey] = roots
	globalCategoryCache.lastUpdated = time.Now()
	globalCategoryCache.Unlock()

	return roots, nil
}

// GetBreadcrumbs returns the full path from root to target category
func (r *CategoryHierarchyRepo) GetBreadcrumbs(ctx context.Context, categoryID int, lang string) ([]models.CategoryBreadcrumb, error) {
	nameCol := "a.name_en"
	switch lang {
	case "am":
		nameCol = "COALESCE(NULLIF(ch.name_am, ''), a.name_en)"
	case "om", "or":
		nameCol = "COALESCE(NULLIF(ch.name_om, ''), a.name_en)"
	case "ti":
		nameCol = "COALESCE(NULLIF(ch.name_ti, ''), a.name_en)"
	}

	query := fmt.Sprintf(`
		SELECT a.id, %s AS name, a.slug, a.level
		FROM get_category_ancestors($1) a
		JOIN category_hierarchy ch ON ch.id = a.id
		ORDER BY a.level ASC
	`, nameCol)

	rows, err := r.db.Query(ctx, query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	breadcrumbs := []models.CategoryBreadcrumb{}
	for rows.Next() {
		var bc models.CategoryBreadcrumb
		err := rows.Scan(&bc.ID, &bc.Name, &bc.Slug, &bc.Level)
		if err != nil {
			return nil, err
		}
		breadcrumbs = append(breadcrumbs, bc)
	}

	return breadcrumbs, rows.Err()
}

// GetAncestors returns all parent category IDs
func (r *CategoryHierarchyRepo) GetAncestors(ctx context.Context, categoryID int) ([]int, error) {
	query := `SELECT ARRAY(SELECT id FROM get_category_ancestors($1))`
	var ancestorIDs []int
	err := r.db.QueryRow(ctx, query, categoryID).Scan(&ancestorIDs)
	return ancestorIDs, err
}

// GetRootAncestor returns the level 0 root ancestor ID and slug for a given category ID
func (r *CategoryHierarchyRepo) GetRootAncestor(ctx context.Context, categoryID int) (int, string, error) {
	query := `SELECT id, slug FROM get_category_ancestors($1) WHERE level = 0 LIMIT 1`
	var id int
	var slug string
	err := r.db.QueryRow(ctx, query, categoryID).Scan(&id, &slug)
	return id, slug, err
}

// GetDescendants returns all child category IDs (recursive)
func (r *CategoryHierarchyRepo) GetDescendants(ctx context.Context, categoryID int) ([]int, error) {
	query := `SELECT ARRAY(SELECT id FROM get_category_descendants($1))`
	var descendantIDs []int
	err := r.db.QueryRow(ctx, query, categoryID).Scan(&descendantIDs)
	return descendantIDs, err
}

// CheckSlugExists checks if a slug is already taken by another category
func (r *CategoryHierarchyRepo) CheckSlugExists(ctx context.Context, slug string, excludeID int) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM category_hierarchy WHERE slug = $1 AND id != $2)`
	var exists bool
	err := r.db.QueryRow(ctx, query, slug, excludeID).Scan(&exists)
	return exists, err
}

// ValidateCategory checks if a category exists and whether it is active
func (r *CategoryHierarchyRepo) ValidateCategory(ctx context.Context, categoryID int) (exists bool, isActive bool, err error) {
	query := `SELECT (is_active = true AND is_archived = false) FROM category_hierarchy WHERE id = $1`
	err = r.db.QueryRow(ctx, query, categoryID).Scan(&isActive)
	if err != nil {
		if strings.Contains(err.Error(), "no rows") {
			return false, false, nil
		}
		return false, false, err
	}
	return true, isActive, nil
}

type ListingCategoryEligibility struct {
	ClassificationSystemCode string
	IsActive                 bool
	IsArchived               bool
	IsLeaf                   bool
	NeedsReview              bool
}

// ValidateListingCategory returns the current editorial and attachment policy for a category.
// A category is only eligible for a new or reclassified listing when it is active, attachable,
// and has passed the taxonomy review queue.
func (r *CategoryHierarchyRepo) ValidateListingCategory(ctx context.Context, categoryID int) (*ListingCategoryEligibility, error) {
	var result ListingCategoryEligibility
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(c.classification_system_code, ''), c.is_active, c.is_archived, c.is_leaf,
		       COALESCE(c.needs_review, false) OR EXISTS (
		           SELECT 1 FROM category_hierarchy review_ancestor
		           WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
		       )
		FROM category_hierarchy c WHERE c.id = $1
	`, categoryID).Scan(
		&result.ClassificationSystemCode, &result.IsActive, &result.IsArchived, &result.IsLeaf, &result.NeedsReview,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// IsDescendantOf checks if childID is a descendant of ancestorID
func (r *CategoryHierarchyRepo) IsDescendantOf(ctx context.Context, childID int, ancestorID int) (bool, error) {
	if childID == ancestorID {
		return true, nil
	}
	query := `SELECT EXISTS (
		SELECT 1 FROM get_category_descendants($1) WHERE id = $2
	)`
	var isDesc bool
	err := r.db.QueryRow(ctx, query, ancestorID, childID).Scan(&isDesc)
	return isDesc, err
}

// CreateCategory inserts a new category
func (r *CategoryHierarchyRepo) CreateCategory(ctx context.Context, cat *models.CategoryHierarchy) (int, error) {
	query := `
		INSERT INTO category_hierarchy (
			parent_id, classification_system_code, name_en, name_am, name_om, name_ti, slug, description,
			display_order, icon, image_url, is_leaf, is_active, needs_review, review_reasons, meta_title, meta_description
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
		RETURNING id`
	reviewReasons := cat.ReviewReasons
	if reviewReasons == nil {
		reviewReasons = []string{}
	}

	var id int
	err := r.db.QueryRow(ctx, query,
		cat.ParentID, cat.ClassificationSystemCode, cat.NameEn, cat.NameAm, cat.NameOm, cat.NameTi, cat.Slug,
		cat.Description, cat.DisplayOrder, cat.Icon, cat.ImageURL, cat.IsLeaf,
		cat.IsActive, cat.NeedsReview, reviewReasons, cat.MetaTitle, cat.MetaDescription,
	).Scan(&id)

	if err == nil {
		r.InvalidateCache()
	}
	return id, err
}

// UpdateCategory modifies an existing category
func (r *CategoryHierarchyRepo) UpdateCategory(ctx context.Context, cat *models.CategoryHierarchy) error {
	query := `
		UPDATE category_hierarchy
		SET parent_id = $2, classification_system_code = $3, name_en = $4, name_am = $5, name_om = $6, name_ti = $7,
		    slug = $8, description = $9, display_order = $10, icon = $11,
		    image_url = $12, is_leaf = $13, meta_title = $14, meta_description = $15,
		    is_active = $16, needs_review = $17, review_reasons = $18, updated_at = NOW()
		WHERE id = $1`
	reviewReasons := cat.ReviewReasons
	if reviewReasons == nil {
		reviewReasons = []string{}
	}

	tag, err := r.db.Exec(ctx, query,
		cat.ID, cat.ParentID, cat.ClassificationSystemCode, cat.NameEn, cat.NameAm, cat.NameOm, cat.NameTi,
		cat.Slug, cat.Description, cat.DisplayOrder, cat.Icon,
		cat.ImageURL, cat.IsLeaf, cat.MetaTitle, cat.MetaDescription, cat.IsActive, cat.NeedsReview, reviewReasons,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("category not found")
	}
	r.InvalidateCache()
	return nil
}

// ReorderCategory updates the display order of a category
func (r *CategoryHierarchyRepo) ReorderCategory(ctx context.Context, id int, displayOrder int) error {
	query := `UPDATE category_hierarchy SET display_order = $2, updated_at = NOW() WHERE id = $1`
	tag, err := r.db.Exec(ctx, query, id, displayOrder)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("category not found")
	}
	r.InvalidateCache()
	return nil
}

// SetCategoryStatus toggles active status of a category
func (r *CategoryHierarchyRepo) SetCategoryStatus(ctx context.Context, id int, isActive bool) error {
	query := `UPDATE category_hierarchy SET is_active = $2, updated_at = NOW() WHERE id = $1`
	tag, err := r.db.Exec(ctx, query, id, isActive)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("category not found")
	}
	r.InvalidateCache()
	return nil
}

// DeleteCategory removes a category (only if no children or products; otherwise suggests deactivation)
func (r *CategoryHierarchyRepo) DeleteCategory(ctx context.Context, id int) error {
	var childCount int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM category_hierarchy WHERE parent_id = $1`, id).Scan(&childCount)
	if err != nil {
		return err
	}
	if childCount > 0 {
		return fmt.Errorf("cannot delete category with %d active child subcategories; deactivate it instead", childCount)
	}

	var productCount int
	err = r.db.QueryRow(ctx, `SELECT COUNT(*) FROM products WHERE category_hierarchy_id = $1`, id).Scan(&productCount)
	if err != nil {
		return err
	}
	if productCount > 0 {
		return fmt.Errorf("cannot delete category referenced by %d products; deactivate it instead to preserve listing integrity", productCount)
	}

	tag, err := r.db.Exec(ctx, `DELETE FROM category_hierarchy WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("category not found")
	}
	r.InvalidateCache()
	return nil
}

// GetCategoryStats retrieves stats for a category
func (r *CategoryHierarchyRepo) GetCategoryStats(ctx context.Context, categoryID int) (*models.CategoryWithStats, error) {
	query := `
		SELECT 
			c.id, c.parent_id,
			COALESCE(c.name_en, ''), COALESCE(c.name_am, ''), COALESCE(c.name_om, ''), COALESCE(c.name_ti, ''),
			COALESCE(c.slug, ''), COALESCE(c.description, ''),
			c.level, COALESCE(c.path, ''), c.display_order,
			COALESCE(c.icon, ''), COALESCE(c.image_url, ''), c.is_active, c.is_leaf,
			COALESCE(c.meta_title, ''), COALESCE(meta_description, ''),
			c.created_at, c.updated_at,
			COALESCE(s.product_count, 0) AS product_count,
			COALESCE(s.approved_count, 0) AS approved_count,
			COALESCE(s.pending_count, 0) AS pending_count
		FROM category_hierarchy c
		LEFT JOIN category_stats s ON s.category_id = c.id
		WHERE c.id = $1`

	var cat models.CategoryWithStats
	err := r.db.QueryRow(ctx, query, categoryID).Scan(
		&cat.ID, &cat.ParentID, &cat.NameEn, &cat.NameAm, &cat.NameOm, &cat.NameTi,
		&cat.Slug, &cat.Description, &cat.Level, &cat.Path, &cat.DisplayOrder,
		&cat.Icon, &cat.ImageURL, &cat.IsActive, &cat.IsLeaf, &cat.MetaTitle,
		&cat.MetaDescription, &cat.CreatedAt, &cat.UpdatedAt,
		&cat.ProductCount, &cat.ApprovedCount, &cat.PendingCount,
	)

	return &cat, err
}

// ResolveCategoryByAlias queries the database stored procedure resolve_category_by_alias(term) with SQL fallback
func (r *CategoryHierarchyRepo) ResolveCategoryByAlias(ctx context.Context, term string) (*int, error) {
	clean := strings.TrimSpace(term)
	if clean == "" {
		return nil, nil
	}
	var catID *int
	err := r.db.QueryRow(ctx, `SELECT public.resolve_category_by_alias($1)`, clean).Scan(&catID)
	if err == nil && catID != nil && *catID > 0 {
		var eligible bool
		eligibilityErr := r.db.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM category_hierarchy c
				WHERE c.id = $1 AND c.is_active = true AND c.is_archived = false
				  AND c.is_leaf = true AND c.needs_review = false
				  AND NOT EXISTS (
				      SELECT 1 FROM category_hierarchy review_ancestor
				      WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
				  )
			)
		`, *catID).Scan(&eligible)
		if eligibilityErr == nil && eligible {
			return catID, nil
		}
		catID = nil
	}
	// Direct SQL fallback if procedure returns null or encountered error
	err = r.db.QueryRow(ctx, `
		SELECT MIN(a.category_id)
		FROM category_aliases a
		JOIN category_hierarchy c ON c.id = a.category_id
		WHERE c.is_active = true AND c.is_archived = false AND c.is_leaf = true
		  AND c.needs_review = false
		  AND NOT EXISTS (
		      SELECT 1 FROM category_hierarchy review_ancestor
		      WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
		  )
		  AND LOWER(TRIM(a.alias)) = LOWER(TRIM($1))
		HAVING COUNT(DISTINCT a.category_id) = 1
	`, clean).Scan(&catID)
	if err == nil && catID != nil && *catID > 0 {
		return catID, nil
	}
	err = r.db.QueryRow(ctx, `
		SELECT MIN(c.id) FROM category_hierarchy c
		WHERE c.is_active = true AND c.is_archived = false AND c.is_leaf = true
		  AND c.needs_review = false
		  AND NOT EXISTS (
		      SELECT 1 FROM category_hierarchy review_ancestor
		      WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
		  )
		  AND (LOWER(slug) = LOWER(TRIM($1))
		       OR LOWER(c.name_en) = LOWER(TRIM($1))
		       OR LOWER(COALESCE(c.name_am, '')) = LOWER(TRIM($1))
		       OR LOWER(COALESCE(c.name_om, '')) = LOWER(TRIM($1))
		       OR LOWER(COALESCE(c.name_ti, '')) = LOWER(TRIM($1)))
		HAVING COUNT(DISTINCT c.id) = 1
	`, clean).Scan(&catID)
	if err == nil && catID != nil && *catID > 0 {
		return catID, nil
	}
	return nil, nil
}

// GetChildrenChips retrieves direct child categories as interactive 1-tap navigation chips
func (r *CategoryHierarchyRepo) GetChildrenChips(ctx context.Context, categoryID int, lang string, systemCodes ...string) ([]models.CategoryChildChip, error) {
	systemCode := ""
	if len(systemCodes) > 0 {
		systemCode = strings.TrimSpace(systemCodes[0])
	}
	query := `
		SELECT c.id, c.parent_id,
		       COALESCE(c.name_en, ''), COALESCE(c.name_am, ''), COALESCE(c.name_om, ''), COALESCE(c.name_ti, ''),
		       COALESCE(c.slug, ''), c.level, c.is_leaf, COALESCE(c.icon, ''),
		       COALESCE(cnt.product_count, 0)::int
		FROM category_hierarchy c
		LEFT JOIN (
			SELECT category_hierarchy_id, COUNT(*) as product_count
			FROM products
			WHERE status = 'approved'
			GROUP BY category_hierarchy_id
		) cnt ON c.id = cnt.category_hierarchy_id
		WHERE c.parent_id = $1 AND c.is_active = true AND c.is_archived = false
		  AND c.needs_review = false
		  AND ($2 = '' OR c.classification_system_code = $2)
		  AND NOT EXISTS (
		      SELECT 1 FROM category_hierarchy review_ancestor
		      WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
		  )
		ORDER BY c.display_order ASC, c.name_en ASC
		LIMIT 30
	`
	rows, err := r.db.Query(ctx, query, categoryID, systemCode)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chips []models.CategoryChildChip
	for rows.Next() {
		var chip models.CategoryChildChip
		var nameEn, nameAm, nameOm, nameTi string
		var prodCount int
		if err := rows.Scan(
			&chip.ID, &chip.ParentID,
			&nameEn, &nameAm, &nameOm, &nameTi,
			&chip.Slug, &chip.Level, &chip.IsLeaf, &chip.Icon,
			&prodCount,
		); err != nil {
			continue
		}
		chip.ProductCount = prodCount
		chip.NameEn = nameEn
		chip.NameAm = nameAm
		switch lang {
		case "am":
			chip.Name = nameAm
		case "om", "or":
			chip.Name = nameOm
		case "ti":
			chip.Name = nameTi
		default:
			chip.Name = nameEn
		}
		if chip.Name == "" {
			chip.Name = nameEn
		}
		chips = append(chips, chip)
	}
	return chips, nil
}

// GetSiblingChips retrieves sibling categories when a leaf category is queried
func (r *CategoryHierarchyRepo) GetSiblingChips(ctx context.Context, parentID, excludeID int, lang string) ([]models.CategoryChildChip, error) {
	query := `
		SELECT c.id, c.parent_id,
		       COALESCE(c.name_en, ''), COALESCE(c.name_am, ''), COALESCE(c.name_om, ''), COALESCE(c.name_ti, ''),
		       COALESCE(c.slug, ''), c.level, c.is_leaf, COALESCE(c.icon, ''),
		       COALESCE(cnt.product_count, 0)::int
		FROM category_hierarchy c
		LEFT JOIN (
			SELECT category_hierarchy_id, COUNT(*) as product_count
			FROM products
			WHERE status = 'approved'
			GROUP BY category_hierarchy_id
		) cnt ON c.id = cnt.category_hierarchy_id
		WHERE c.parent_id = $1 AND c.id != $2 AND c.is_active = true AND c.is_archived = false
		ORDER BY c.display_order ASC, c.name_en ASC
		LIMIT 30
	`
	rows, err := r.db.Query(ctx, query, parentID, excludeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var chips []models.CategoryChildChip
	for rows.Next() {
		var chip models.CategoryChildChip
		var nameEn, nameAm, nameOm, nameTi string
		var prodCount int
		if err := rows.Scan(
			&chip.ID, &chip.ParentID,
			&nameEn, &nameAm, &nameOm, &nameTi,
			&chip.Slug, &chip.Level, &chip.IsLeaf, &chip.Icon,
			&prodCount,
		); err != nil {
			continue
		}
		chip.ProductCount = prodCount
		chip.NameEn = nameEn
		chip.NameAm = nameAm
		switch lang {
		case "am":
			chip.Name = nameAm
		case "om", "or":
			chip.Name = nameOm
		case "ti":
			chip.Name = nameTi
		default:
			chip.Name = nameEn
		}
		if chip.Name == "" {
			chip.Name = nameEn
		}
		chips = append(chips, chip)
	}
	return chips, nil
}

func normalizeCategoryLanguage(lang string) string {
	switch strings.ToLower(strings.TrimSpace(lang)) {
	case "am":
		return "am"
	case "om", "or":
		return "om"
	case "ti":
		return "ti"
	default:
		return "en"
	}
}

// ResolveCategoryIntent analyzes any search keyword and returns authoritative category,
// its hierarchy breadcrumbs, 1-tap subcategories, and disambiguation alternatives.
func (r *CategoryHierarchyRepo) ResolveCategoryIntent(ctx context.Context, term string, lang string, systemCodes ...string) (*models.CategoryIntentResponse, error) {
	clean := strings.TrimSpace(term)
	systemCode := ""
	if len(systemCodes) > 0 {
		systemCode = strings.TrimSpace(systemCodes[0])
	}
	lang = normalizeCategoryLanguage(lang)
	defaultQuickFilters := models.IntentQuickFilters{
		Modes:       []string{"buy", "rent"},
		Locations:   []string{"Addis Ababa", "Bole", "Hawassa", "Adama", "Bahir Dar"},
		PopularTags: []string{"Electronics", "Vehicles", "Property", "Services", "Tools"},
	}

	if clean == "" {
		return &models.CategoryIntentResponse{
			HasIntent:    false,
			Query:        term,
			QuickFilters: defaultQuickFilters,
		}, nil
	}

	if lang == "" {
		lang = "en"
	}

	// 1. First probe Universal Entity Intelligence Engine for master canonical entity & typo resolution
	var matchedEntity *models.CanonicalEntity
	var suggestedCorrection string
	var confidenceTier string
	var discoveryPaths []models.EntityDiscoveryPath

	var topMatchScore float64
	var topMatchMethod string
	entRepo := NewEntityRepo(r.db)
	entityResults, errEnt := entRepo.ResolveCanonicalEntity(ctx, clean, lang, 5)
	if errEnt == nil && len(entityResults) > 0 {
		topMatch := entityResults[0]
		topMatchScore = topMatch.Score
		topMatchMethod = topMatch.MatchMethod
		if topMatch.Score >= 65.0 {
			suggestedCorrection = topMatch.SuggestedCorrection
			confidenceTier = topMatch.ConfidenceTier
			fullEnt, errFull := entRepo.GetEntityByID(ctx, topMatch.EntityID)
			if errFull == nil && fullEnt != nil {
				matchedEntity = fullEnt
				discoveryPaths = fullEnt.DiscoveryPaths
			}
		}
	}

	type rawCandidate struct {
		categoryID  int
		nameEn      string
		nameAm      string
		nameOm      string
		nameTi      string
		systemCode  string
		needsReview bool
		slug        string
		level       int
		path        string
		score       float64
		matchSource string
	}

	var candidates []rawCandidate
	rows, err := r.db.Query(ctx, `
		SELECT out_category_id, out_name_en, out_name_am, out_name_om, out_name_ti,
		       out_system_code, out_needs_review, out_slug, out_level, out_path, out_score, out_match_source
		FROM public.resolve_category_intent_multisource($1, 8, $2, $3)
	`, clean, systemCode, lang)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var rc rawCandidate
			if err := rows.Scan(&rc.categoryID, &rc.nameEn, &rc.nameAm, &rc.nameOm, &rc.nameTi,
				&rc.systemCode, &rc.needsReview, &rc.slug, &rc.level, &rc.path, &rc.score, &rc.matchSource); err == nil {
				candidates = append(candidates, rc)
			}
		}
	}

	var primaryID int
	// Only exact canonical entity and exact category-name matches can become primary.
	// Aliases and fuzzy results remain suggestions for the seller to confirm.
	if matchedEntity != nil && matchedEntity.PrimaryCategoryID != nil && *matchedEntity.PrimaryCategoryID > 0 &&
		(topMatchMethod == "EXACT_CANONICAL" || topMatchMethod == "EXACT_ALIAS" || confidenceTier == "HIGH") && topMatchScore >= 90.0 {
		primaryID = *matchedEntity.PrimaryCategoryID
		confidenceTier = "HIGH"
	} else if len(candidates) > 0 && candidates[0].score >= 90.0 && candidates[0].matchSource == "exact_category_name" {
		// Two exact labels in different branches are still ambiguous even when
		// one branch sorts first by depth or ID. Ask the seller to choose instead.
		ambiguousExact := false
		for _, candidate := range candidates[1:] {
			if candidate.categoryID != candidates[0].categoryID &&
				candidate.matchSource == "exact_category_name" && candidate.score >= 75.0 {
				ambiguousExact = true
				break
			}
		}
		if !ambiguousExact {
			primaryID = candidates[0].categoryID
			confidenceTier = "HIGH"
		} else {
			confidenceTier = "LOW"
		}
	} else if len(candidates) > 0 && confidenceTier == "" {
		confidenceTier = "LOW"
	}

	var primaryCat *models.CategoryHierarchy
	if primaryID > 0 {
		candidate, getErr := r.GetByID(ctx, primaryID, lang)
		if getErr != nil || candidate == nil || !candidate.IsActive || !candidate.IsLeaf || candidate.NeedsReview ||
			(systemCode != "" && candidate.ClassificationSystemCode != systemCode) {
			primaryID = 0
			confidenceTier = "LOW"
		} else {
			primaryCat = candidate
		}
	}

	toIntentCandidate := func(cand rawCandidate) models.CategoryIntentCandidate {
		bcs, _ := r.GetBreadcrumbs(ctx, cand.categoryID, lang)
		var hierParts []string
		for _, b := range bcs {
			hierParts = append(hierParts, b.Name)
		}
		candName := cand.nameEn
		switch lang {
		case "am":
			if cand.nameAm != "" {
				candName = cand.nameAm
			}
		case "om", "or":
			if cand.nameOm != "" {
				candName = cand.nameOm
			}
		case "ti":
			if cand.nameTi != "" {
				candName = cand.nameTi
			}
		}
		return models.CategoryIntentCandidate{
			ID: cand.categoryID, Name: candName, NameEn: cand.nameEn, NameAm: cand.nameAm,
			NameOm: cand.nameOm, NameTi: cand.nameTi,
			ClassificationSystemCode: cand.systemCode, NeedsReview: cand.needsReview,
			Slug: cand.slug, Level: cand.level,
			Path: cand.path, Hierarchy: strings.Join(hierParts, " › "), Breadcrumbs: bcs,
			Score: cand.score, MatchSource: cand.matchSource,
		}
	}

	if primaryID <= 0 {
		alternatives := make([]models.CategoryIntentCandidate, 0, len(candidates))
		seenRoots := make(map[string]bool)
		for _, cand := range candidates {
			alternatives = append(alternatives, toIntentCandidate(cand))
			if cand.score >= 60 {
				seenRoots[extractRootFromPath(cand.path)] = true
			}
		}
		confidence := confidenceTier
		if confidence == "" && len(candidates) > 0 {
			confidence = "LOW"
		}
		return &models.CategoryIntentResponse{
			HasIntent:           len(alternatives) > 0 || matchedEntity != nil,
			IsAmbiguous:         len(seenRoots) > 1,
			Query:               clean,
			Alternatives:        alternatives,
			QuickFilters:        defaultQuickFilters,
			CanonicalEntity:     matchedEntity,
			SuggestedCorrection: suggestedCorrection,
			ConfidenceTier:      confidence,
			DiscoveryPaths:      discoveryPaths,
		}, nil
	}

	chips, _ := r.GetChildrenChips(ctx, primaryID, lang, systemCode)

	isAmbiguous := false
	var alternatives []models.CategoryIntentCandidate
	primaryRoot := extractRootFromPath(primaryCat.Path)
	for _, cand := range candidates {
		if cand.categoryID == primaryID {
			continue
		}
		candRoot := extractRootFromPath(cand.path)
		if candRoot != "" && candRoot != primaryRoot && cand.score >= 60.0 {
			isAmbiguous = true
		}
		alternatives = append(alternatives, toIntentCandidate(cand))
	}

	var popularTags []string
	for _, ch := range chips {
		if len(popularTags) < 6 {
			popularTags = append(popularTags, ch.Name)
		}
	}
	if len(popularTags) == 0 {
		popularTags = []string{primaryCat.NameEn}
	}

	return &models.CategoryIntentResponse{
		HasIntent:    true,
		IsAmbiguous:  isAmbiguous,
		Query:        clean,
		Category:     primaryCat,
		Breadcrumbs:  primaryCat.Breadcrumbs,
		Children:     chips,
		Alternatives: alternatives,
		QuickFilters: models.IntentQuickFilters{
			Modes:       []string{"buy", "rent"},
			Locations:   []string{"Addis Ababa", "Bole", "Hawassa", "Adama", "Bahir Dar"},
			PopularTags: popularTags,
		},
		CanonicalEntity:     matchedEntity,
		SuggestedCorrection: suggestedCorrection,
		ConfidenceTier:      confidenceTier,
		DiscoveryPaths:      discoveryPaths,
	}, nil
}

func extractRootFromPath(path string) string {
	trimmed := strings.Trim(path, "/")
	parts := strings.Split(trimmed, "/")
	if len(parts) > 0 {
		return parts[0]
	}
	return ""
}

// ResolveLegacyCategoryID resolves the legacy category ID dynamically from PostgreSQL.
// It checks the category_hierarchy table (via the categories compatibility view) by ID
// then slug. If nothing matches it returns 0 (uncategorised) rather than silently
// assigning the first available row or the "other" bucket — the caller decides how to
// handle an unresolvable category.
func (r *CategoryHierarchyRepo) ResolveLegacyCategoryID(ctx context.Context, rootSlug string, rootID int) int {
	if rootID > 0 {
		var existsID int
		err := r.db.QueryRow(ctx, `SELECT id FROM categories WHERE id = $1 LIMIT 1`, rootID).Scan(&existsID)
		if err == nil && existsID > 0 {
			return existsID
		}
	}
	if rootSlug != "" {
		var legacyID int
		// Try exact slug match in category_hierarchy
		err := r.db.QueryRow(ctx, `SELECT id FROM categories WHERE slug = $1 LIMIT 1`, rootSlug).Scan(&legacyID)
		if err == nil && legacyID > 0 {
			return legacyID
		}
		// Try first path-segment prefix (e.g. "electronics-mobile" → "electronics")
		prefix := strings.Split(rootSlug, "-")[0]
		if prefix != rootSlug {
			err = r.db.QueryRow(ctx, `SELECT id FROM categories WHERE slug = $1 LIMIT 1`, prefix).Scan(&legacyID)
			if err == nil && legacyID > 0 {
				return legacyID
			}
		}
	}
	// Return 0 so callers can treat this as "uncategorised" rather than silently
	// mis-assigning to the "other" bucket or the lowest-id row in the table.
	return 0
}

// SearchCategories performs an ultra-fast, index-accelerated hierarchical search across all active branches
// returning full ancestor breadcrumbs (e.g. "Food & Beverage › Alcoholic Beverages › Beer Products").
func (r *CategoryHierarchyRepo) SearchCategories(ctx context.Context, term string, lang string, limit int, systemCodes ...string) ([]models.CategorySearchResult, error) {
	return r.searchCategories(ctx, term, lang, limit, false, systemCodes...)
}

// SearchLeafCategories returns only categories that can be selected for listings.
func (r *CategoryHierarchyRepo) SearchLeafCategories(ctx context.Context, term string, lang string, limit int, systemCodes ...string) ([]models.CategorySearchResult, error) {
	return r.searchCategories(ctx, term, lang, limit, true, systemCodes...)
}

func (r *CategoryHierarchyRepo) searchCategories(ctx context.Context, term string, lang string, limit int, leafOnly bool, systemCodes ...string) ([]models.CategorySearchResult, error) {
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	cleanTerm := strings.TrimSpace(term)
	if cleanTerm == "" {
		return []models.CategorySearchResult{}, nil
	}

	likePattern := "%" + cleanTerm + "%"
	lang = normalizeCategoryLanguage(lang)
	systemCode := ""
	if len(systemCodes) > 0 {
		systemCode = strings.TrimSpace(systemCodes[0])
	}
	query := `
		WITH matched AS (
			SELECT c.id, c.parent_id,
			       COALESCE(c.name_en, '') as name_en, COALESCE(c.name_am, '') as name_am, 
			       COALESCE(c.name_om, '') as name_om, COALESCE(c.name_ti, '') as name_ti,
			       COALESCE(c.slug, '') as slug, c.level, COALESCE(c.path, '') as path, c.is_leaf, 
			       COALESCE(c.icon, '') as icon, c.display_order,
			       COALESCE(c.classification_system_code, '') as classification_system_code,
			       COALESCE(c.needs_review, false) as needs_review,
			       COALESCE(c.i18n, '{}'::jsonb) as i18n,
			       CASE 
			           WHEN LOWER(c.name_en) = LOWER($1) OR LOWER(c.name_am) = LOWER($1) OR LOWER(c.name_om) = LOWER($1) OR LOWER(c.name_ti) = LOWER($1) THEN 100.0
			           WHEN c.name_en ILIKE $1 || '%' OR c.name_am ILIKE $1 || '%' OR c.name_om ILIKE $1 || '%' OR c.name_ti ILIKE $1 || '%' THEN 80.0
			           WHEN c.name_en ILIKE '%' || $1 || '%' OR c.name_am ILIKE '%' || $1 || '%' OR c.name_om ILIKE '%' || $1 || '%' OR c.name_ti ILIKE '%' || $1 || '%' THEN 60.0
			           ELSE 40.0
			       END as score
			FROM category_hierarchy c
			WHERE c.is_active = true AND c.is_archived = false AND c.needs_review = false
			  AND (NOT $6 OR c.is_leaf = true)
			  AND ($4 = '' OR c.classification_system_code = $4)
			  AND NOT EXISTS (
			      SELECT 1 FROM category_hierarchy review_ancestor
			      WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
			  )
			  AND (
			      c.name_en ILIKE $2
			   OR c.name_am ILIKE $2
			   OR c.name_om ILIKE $2
			   OR c.name_ti ILIKE $2
			   OR c.slug ILIKE $2
			   OR c.i18n::text ILIKE $2
			  )
			UNION
			SELECT c.id, c.parent_id,
			       COALESCE(c.name_en, '') as name_en, COALESCE(c.name_am, '') as name_am, 
			       COALESCE(c.name_om, '') as name_om, COALESCE(c.name_ti, '') as name_ti,
			       COALESCE(c.slug, '') as slug, c.level, COALESCE(c.path, '') as path, c.is_leaf, 
			       COALESCE(c.icon, '') as icon, c.display_order,
			       COALESCE(c.classification_system_code, '') as classification_system_code,
			       COALESCE(c.needs_review, false) as needs_review,
			       COALESCE(c.i18n, '{}'::jsonb) as i18n,
			       CASE 
			           WHEN LOWER(a.alias) = LOWER($1) THEN 90.0
			           WHEN a.alias ILIKE $1 || '%' THEN 75.0
			           ELSE 55.0
			       END as score
			FROM category_aliases a
			JOIN category_hierarchy c ON a.category_id = c.id
			WHERE c.is_active = true AND c.is_archived = false AND c.needs_review = false
			  AND (NOT $6 OR c.is_leaf = true)
			  AND ($4 = '' OR c.classification_system_code = $4)
			  AND NOT EXISTS (
			      SELECT 1 FROM category_hierarchy review_ancestor
			      WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%'
			  )
			  AND a.alias ILIKE $2
			  AND COALESCE(NULLIF(a.language, ''), 'und') IN ($5, 'und')
		)
		SELECT id, parent_id, name_en, name_am, name_om, name_ti, slug, level, path, is_leaf, icon,
		       classification_system_code, needs_review, score, i18n
		FROM matched
		ORDER BY score DESC, level ASC, display_order ASC, id ASC
		LIMIT $3
	`

	rows, err := r.db.Query(ctx, query, cleanTerm, likePattern, limit, systemCode, lang, leafOnly)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []models.CategorySearchResult
	for rows.Next() {
		var res models.CategorySearchResult
		var nameEn, nameAm, nameOm, nameTi string
		var systemCode string
		var i18nBytes []byte
		if err := rows.Scan(
			&res.ID, &res.ParentID,
			&nameEn, &nameAm, &nameOm, &nameTi,
			&res.Slug, &res.Level, &res.Path, &res.IsLeaf, &res.Icon,
			&systemCode, &res.NeedsReview,
			&res.Score, &i18nBytes,
		); err != nil {
			continue
		}
		res.NameEn = nameEn
		res.NameAm = nameAm
		res.NameOm = nameOm
		res.NameTi = nameTi
		res.ClassificationSystemCode = systemCode

		var i18nMap map[string]string
		if len(i18nBytes) > 0 {
			_ = json.Unmarshal(i18nBytes, &i18nMap)
		}
		if i18nMap != nil {
			if val, ok := i18nMap[lang]; ok && val != "" {
				res.Name = val
			}
		}

		if res.Name == "" {
			switch lang {
			case "am":
				res.Name = nameAm
			case "om", "or":
				res.Name = nameOm
			case "ti":
				res.Name = nameTi
			default:
				res.Name = nameEn
			}
		}
		if res.Name == "" {
			res.Name = nameEn
		}

		results = append(results, res)
	}

	// For all matched categories, fetch their full ancestor breadcrumbs
	for i := range results {
		bcs, err := r.GetBreadcrumbs(ctx, results[i].ID, lang)
		if err == nil && len(bcs) > 0 {
			results[i].Breadcrumbs = bcs
			names := make([]string, len(bcs))
			for j, b := range bcs {
				names[j] = b.Name
			}
			results[i].Hierarchy = strings.Join(names, " › ")
		} else {
			results[i].Hierarchy = results[i].Name
			results[i].Breadcrumbs = []models.CategoryBreadcrumb{
				{ID: results[i].ID, Name: results[i].Name, Slug: results[i].Slug, Level: results[i].Level},
			}
		}
	}

	return results, nil
}

// GetRelatedCategories returns cross-category discovery relationships for a given category ID
func (r *CategoryHierarchyRepo) GetRelatedCategories(ctx context.Context, categoryID int, lang string) ([]models.CategoryHierarchy, error) {
	query := `
		SELECT c.id, c.parent_id,
		       COALESCE(c.name_en, ''), COALESCE(c.name_am, ''), COALESCE(c.name_om, ''), COALESCE(c.name_ti, ''),
		       COALESCE(c.slug, ''), COALESCE(c.description, ''), c.level, COALESCE(c.path, ''), c.display_order,
		       COALESCE(c.icon, ''), COALESCE(c.image_url, ''), c.is_active, c.is_leaf,
		       COALESCE(c.meta_title, ''), COALESCE(c.meta_description, ''),
		       c.created_at, c.updated_at, COALESCE(c.i18n, '{}'::jsonb)
		FROM category_hierarchy c
		WHERE c.id IN (
			SELECT target_concept_id FROM classification_relationships WHERE source_concept_id = $1 AND status = 'ACTIVE'
			UNION
			SELECT source_concept_id FROM classification_relationships WHERE target_concept_id = $1 AND status = 'ACTIVE'
		)
		  AND c.is_active = true AND c.is_archived = false
		ORDER BY c.display_order ASC, c.name_en ASC
	`
	rows, err := r.db.Query(ctx, query, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := []models.CategoryHierarchy{}
	for rows.Next() {
		var cat models.CategoryHierarchy
		var i18nBytes []byte
		err := rows.Scan(
			&cat.ID, &cat.ParentID, &cat.NameEn, &cat.NameAm, &cat.NameOm, &cat.NameTi,
			&cat.Slug, &cat.Description, &cat.Level, &cat.Path, &cat.DisplayOrder,
			&cat.Icon, &cat.ImageURL, &cat.IsActive, &cat.IsLeaf, &cat.MetaTitle,
			&cat.MetaDescription, &cat.CreatedAt, &cat.UpdatedAt, &i18nBytes,
		)
		if err != nil {
			return nil, err
		}
		if len(i18nBytes) > 0 {
			_ = json.Unmarshal(i18nBytes, &cat.I18N)
		}
		categories = append(categories, cat)
	}

	for i := range categories {
		bcs, err := r.GetBreadcrumbs(ctx, categories[i].ID, lang)
		if err == nil && len(bcs) > 0 {
			categories[i].Breadcrumbs = bcs
		}
	}

	return categories, nil
}

// BrowseCatalog provides server-paginated alphabetical & multilingual browsing across ALL 20,500+ categories
func (r *CategoryHierarchyRepo) BrowseCatalog(ctx context.Context, f models.CatalogFilter) (*models.CatalogPageResponse, error) {
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit <= 0 || f.Limit > 100 {
		f.Limit = 30
	}
	if f.Lang == "" {
		f.Lang = "en"
	}

	nameExpr := "COALESCE(c.name_en, '')"
	switch f.Lang {
	case "am":
		nameExpr = "COALESCE(NULLIF(c.name_am, ''), c.name_en, '')"
	case "om", "or":
		nameExpr = "COALESCE(NULLIF(c.name_om, ''), c.name_en, '')"
	case "ti":
		nameExpr = "COALESCE(NULLIF(c.name_ti, ''), c.name_en, '')"
	}

	whereParts := []string{
		"c.is_active = true", "c.is_archived = false", "c.needs_review = false",
		"NOT EXISTS (SELECT 1 FROM category_hierarchy review_ancestor WHERE review_ancestor.needs_review = true AND c.path LIKE review_ancestor.path || '%')",
	}
	args := []interface{}{}
	idx := 1

	if f.RootID > 0 {
		whereParts = append(whereParts, fmt.Sprintf("c.path LIKE '/%d/%%'", f.RootID))
	}
	if f.SystemCode != "" {
		whereParts = append(whereParts, fmt.Sprintf("c.classification_system_code = $%d", idx))
		args = append(args, strings.TrimSpace(f.SystemCode))
		idx++
	}
	if f.LeafOnly {
		whereParts = append(whereParts, "c.is_leaf = true")
	}
	if f.Letter != "" {
		letterClean := strings.TrimSpace(f.Letter)
		whereParts = append(whereParts, fmt.Sprintf("(%s ILIKE $%d OR c.name_en ILIKE $%d)", nameExpr, idx, idx))
		args = append(args, letterClean+"%")
		idx++
	}
	if qClean := strings.TrimSpace(f.Query); qClean != "" {
		whereParts = append(whereParts, fmt.Sprintf(`(
			c.name_en ILIKE $%d OR COALESCE(c.name_am,'') ILIKE $%d OR COALESCE(c.name_om,'') ILIKE $%d OR COALESCE(c.name_ti,'') ILIKE $%d OR c.slug ILIKE $%d
			OR EXISTS (SELECT 1 FROM category_aliases a WHERE a.category_id = c.id AND a.alias ILIKE $%d)
		)`, idx, idx, idx, idx, idx, idx))
		args = append(args, "%"+qClean+"%")
		idx++
	}

	whereSQL := strings.Join(whereParts, " AND ")

	var total int
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM category_hierarchy c WHERE %s", whereSQL)
	if err := r.db.QueryRow(ctx, countSQL, args...).Scan(&total); err != nil {
		return nil, err
	}

	offset := (f.Page - 1) * f.Limit
	dataSQL := fmt.Sprintf(`
		SELECT c.id, c.parent_id,
		       COALESCE(c.name_en,''), COALESCE(c.name_am,''), COALESCE(c.name_om,''), COALESCE(c.name_ti,''),
		       COALESCE(c.slug,''), c.level, COALESCE(c.path,''), c.is_leaf, COALESCE(c.icon,''),
		       %s AS localized_name
		FROM category_hierarchy c
		WHERE %s
		ORDER BY LOWER(TRIM(%s)) ASC, c.level ASC, c.id ASC
		LIMIT $%d OFFSET $%d
	`, nameExpr, whereSQL, nameExpr, idx, idx+1)

	queryArgs := append(args, f.Limit, offset)
	rows, err := r.db.Query(ctx, dataSQL, queryArgs...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]models.CategorySearchResult, 0, f.Limit)
	for rows.Next() {
		var item models.CategorySearchResult
		if err := rows.Scan(
			&item.ID, &item.ParentID,
			&item.NameEn, &item.NameAm, &item.NameOm, &item.NameTi,
			&item.Slug, &item.Level, &item.Path, &item.IsLeaf, &item.Icon,
			&item.Name,
		); err != nil {
			continue
		}
		items = append(items, item)
	}

	for i := range items {
		if bcs, err := r.GetBreadcrumbs(ctx, items[i].ID, f.Lang); err == nil && len(bcs) > 0 {
			items[i].Breadcrumbs = bcs
			names := make([]string, len(bcs))
			for j, b := range bcs {
				names[j] = b.Name
			}
			items[i].Hierarchy = strings.Join(names, " › ")
		} else {
			items[i].Hierarchy = items[i].Name
		}
	}

	totalPages := (total + f.Limit - 1) / f.Limit
	if totalPages < 1 {
		totalPages = 1
	}

	return &models.CatalogPageResponse{
		Items:      items,
		Total:      total,
		Page:       f.Page,
		Limit:      f.Limit,
		TotalPages: totalPages,
		Letter:     f.Letter,
	}, nil
}

// CategoryAliasRecord represents a row from category_aliases
type CategoryAliasRecord struct {
	ID         int       `json:"id"`
	CategoryID int       `json:"category_id"`
	Alias      string    `json:"alias"`
	Language   string    `json:"language"`
	CreatedAt  time.Time `json:"created_at"`
}

func (r *CategoryHierarchyRepo) ListAliases(ctx context.Context, categoryID int) ([]CategoryAliasRecord, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, category_id, alias, COALESCE(language, 'en'), created_at
		FROM category_aliases
		WHERE category_id = $1
		ORDER BY language ASC, alias ASC
	`, categoryID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CategoryAliasRecord{}
	for rows.Next() {
		var a CategoryAliasRecord
		if err := rows.Scan(&a.ID, &a.CategoryID, &a.Alias, &a.Language, &a.CreatedAt); err == nil {
			out = append(out, a)
		}
	}
	return out, rows.Err()
}

func (r *CategoryHierarchyRepo) AddAlias(ctx context.Context, categoryID int, alias, lang string) (*CategoryAliasRecord, error) {
	clean := strings.TrimSpace(alias)
	if clean == "" {
		return nil, fmt.Errorf("alias text is required")
	}
	if lang == "" {
		lang = "en"
	}
	var rec CategoryAliasRecord
	err := r.db.QueryRow(ctx, `
		INSERT INTO category_aliases (category_id, alias, language)
		VALUES ($1, $2, $3)
		RETURNING id, category_id, alias, language, created_at
	`, categoryID, clean, lang).Scan(&rec.ID, &rec.CategoryID, &rec.Alias, &rec.Language, &rec.CreatedAt)
	if err != nil {
		return nil, err
	}
	// Mirror to classification_aliases for universal sync
	_, _ = r.db.Exec(ctx, `
		INSERT INTO classification_aliases (concept_id, alias, language)
		VALUES ($1, $2, $3)
		ON CONFLICT DO NOTHING
	`, categoryID, clean, lang)
	return &rec, nil
}

func (r *CategoryHierarchyRepo) DeleteAlias(ctx context.Context, categoryID, aliasID int) error {
	var aliasText string
	_ = r.db.QueryRow(ctx, `SELECT alias FROM category_aliases WHERE id = $1 AND category_id = $2`, aliasID, categoryID).Scan(&aliasText)
	res, err := r.db.Exec(ctx, `DELETE FROM category_aliases WHERE id = $1 AND category_id = $2`, aliasID, categoryID)
	if err != nil {
		return err
	}
	if res.RowsAffected() == 0 {
		return fmt.Errorf("alias not found")
	}
	if aliasText != "" {
		_, _ = r.db.Exec(ctx, `DELETE FROM classification_aliases WHERE concept_id = $1 AND alias = $2`, categoryID, aliasText)
	}
	return nil
}
