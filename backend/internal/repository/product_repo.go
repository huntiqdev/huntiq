package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/pkg/dto"
	apperrors "github.com/your-org/used-tools-marketplace/pkg/errors"
	"github.com/your-org/used-tools-marketplace/pkg/search"
)

type ProductRepo struct{ db *pgxpool.Pool }

func NewProductRepo(db *pgxpool.Pool) *ProductRepo { return &ProductRepo{db} }

func nullStr(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func nullStrPtr(s *string) interface{} {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

func addWhere(b *strings.Builder, args []interface{}, col string, val interface{}) ([]interface{}, int) {
	idx := len(args) + 1
	b.WriteString(col)
	b.WriteString(fmt.Sprintf("$%d", idx)) //nolint:gosec // G201: Building static SQL fragment with computed $N parameter placeholder
	return append(args, val), idx
}

const sqlProductSelectCols = `
	SELECT p.id, p.seller_id, p.location_id, p.title, COALESCE(p.price, 0),
	       COALESCE(p.description,''), p.category_id,
	       COALESCE(p.subcategory,''), COALESCE(p.item,''), p.condition,
	       p.status, p.availability_status, p.created_at, p.updated_at,
	       p.expires_at,
	       c.id, c.name, c.slug,
	       l.id, COALESCE(NULLIF(l.region, ''), city.name_en), l.zone, l.subcity, l.woreda,
	       (CASE WHEN COALESCE(u.show_membership_badge, TRUE)
	                   AND (u.membership_expires_at IS NULL OR u.membership_expires_at > NOW())
	             THEN COALESCE(NULLIF(u.membership_tier,''), u.tier::text,'normal') ELSE 'normal' END) AS seller_tier,
	       COALESCE(p.access_tier,'normal') AS required_buyer_tier,
	       COALESCE(p.listing_type::text,'sale') AS listing_type,
	       p.rental_price, p.rental_duration_value, p.rental_duration_unit,
	       p.deposit_amount, to_char(p.available_from, 'YYYY-MM-DD') AS available_from, to_char(p.available_until, 'YYYY-MM-DD') AS available_until,
	       COALESCE(p.is_currently_rented,FALSE) AS is_currently_rented,
	       p.category_hierarchy_id,
	       p.location_hierarchy_id,
	       p.custom_url,
	       p.social_links,
	       COALESCE(p.publisher_role, 'owner') AS publisher_role,
	       p.organization_id,
	       COALESCE(p.brokerage_disclosure_agreed, false) AS brokerage_disclosure_agreed,
	       p.latitude, p.longitude,
	       COALESCE(p.view_count, 0) AS view_count,
	       COALESCE(p.contact_count, 0) AS contact_count,
	       p.concept_id, p.placement_id, p.canonical_entity_id,
	       COALESCE(p.custom_model_name, ''),
	       COALESCE(p.attributes, '{}'::jsonb)
	FROM products p
	LEFT JOIN categories c ON c.id = p.category_id
	LEFT JOIN locations  l ON l.id = p.location_id
	LEFT JOIN LATERAL (
		SELECT h.name_en
		FROM get_location_ancestors(p.location_hierarchy_id) a
		JOIN location_hierarchy h ON h.id = a.id
		WHERE a.location_type = 'city'
		ORDER BY a.level DESC
		LIMIT 1
	) city ON TRUE
	LEFT JOIN users      u ON u.id = p.seller_id`

const sqlGetProductByID = `
	SELECT p.id, p.seller_id, p.location_id, p.title, COALESCE(p.price, 0),
	        COALESCE(p.description,''), p.category_id,
	        COALESCE(p.subcategory,''), COALESCE(p.item,''), p.condition,
	        p.status, p.availability_status, COALESCE(p.admin_notes,''), p.created_at, p.updated_at,
	        COALESCE(p.kebele,''), COALESCE(p.specific_area,''), p.latitude, p.longitude,
	        p.expires_at,
	        c.id, c.name, c.slug,
	        l.id, COALESCE(NULLIF(l.region, ''), city.name_en), l.zone, l.subcity, l.woreda,
	        (CASE WHEN COALESCE(u.show_membership_badge, TRUE)
	                    AND (u.membership_expires_at IS NULL OR u.membership_expires_at > NOW())
	              THEN COALESCE(NULLIF(u.membership_tier,''), u.tier::text,'normal') ELSE 'normal' END) AS seller_tier,
	        COALESCE(p.access_tier,'normal') AS required_buyer_tier,
	        COALESCE(u.is_active, true) AS seller_active,
	        COALESCE(p.listing_type::text,'sale') AS listing_type,
	        p.rental_price, p.rental_duration_value, p.rental_duration_unit,
	        p.deposit_amount, to_char(p.available_from, 'YYYY-MM-DD') AS available_from, to_char(p.available_until, 'YYYY-MM-DD') AS available_until,
	        COALESCE(p.is_currently_rented,FALSE) AS is_currently_rented,
	        p.current_tenant_id, to_char(p.rented_until, 'YYYY-MM-DD') AS rented_until,
	        p.category_hierarchy_id,
	        p.location_hierarchy_id,
	        p.custom_url,
	        p.social_links,
	        COALESCE(p.publisher_role, 'owner') AS publisher_role,
	        p.organization_id,
	        COALESCE(p.brokerage_disclosure_agreed, false) AS brokerage_disclosure_agreed,
	        COALESCE(p.view_count, 0) AS view_count,
	        COALESCE(p.contact_count, 0) AS contact_count,
	        COALESCE(u.name, '') AS seller_name,
	        COALESCE(u.phone, '') AS seller_phone,
	        p.concept_id, p.placement_id, p.canonical_entity_id,
	        COALESCE(p.custom_model_name, ''),
	        COALESCE(p.attributes, '{}'::jsonb)
	 FROM products p
	 LEFT JOIN categories c ON c.id = p.category_id
	 LEFT JOIN locations  l ON l.id = p.location_id
	 LEFT JOIN LATERAL (
		 SELECT h.name_en
		 FROM get_location_ancestors(p.location_hierarchy_id) a
		 JOIN location_hierarchy h ON h.id = a.id
		 WHERE a.location_type = 'city'
		 ORDER BY a.level DESC
		 LIMIT 1
	 ) city ON TRUE
	 LEFT JOIN users      u ON u.id = p.seller_id
	 WHERE p.id = $1
	   AND (COALESCE(p.listing_type::text, 'sale') <> 'rent'
	        OR p.available_until IS NULL OR p.available_until >= CURRENT_DATE)`

const sqlCheckDuplicate = `
	SELECT EXISTS(
		SELECT 1 FROM products
		WHERE seller_id = $1
		  AND title = $2
		  AND COALESCE(price, 0) = $3
		  AND created_at > NOW() - INTERVAL '24 hours'
		  AND status != 'rejected'
	)`

const sqlCreateProduct = `
	INSERT INTO products (
		seller_id, location_id, title, price, description, category_id, subcategory, item, condition, status,
		listing_duration_days, startup_fee_percent, weekly_increment_percent, total_fee_percent, total_fee_amount,
		kebele, specific_area, latitude, longitude,
		listing_type, rental_price, rental_duration_value, rental_duration_unit, deposit_amount, available_from, available_until,
		category_hierarchy_id, location_hierarchy_id,
		custom_url, social_links,
		publisher_role, organization_id, brokerage_disclosure_agreed,
		concept_id, placement_id, canonical_entity_id, custom_model_name, attributes
	) VALUES (
		$1, $2, $3, $4, $5, $6, $7, $8, $9, 'pending',
		$10, $11, $12, $13, $14,
		$15, $16, $17, $18,
		$19, $20, $21, $22, $23, $24, $25,
		$26, $27,
		$28, COALESCE($29, '{}'::jsonb),
		COALESCE(NULLIF($30, ''), 'owner'), $31, COALESCE($32, false),
		$33, $34, $35, NULLIF($36, ''), COALESCE($37, '{}'::jsonb)
	) RETURNING id`

const sqlCreateProductImage = `
	INSERT INTO product_images (product_id, image_url, order_number) VALUES ($1, $2, $3)`

const sqlUpdateProduct = `
	UPDATE products
	 SET title=$1, price=$2, description=$3, category_id=COALESCE($4::int, category_id), subcategory=$5, item=$6,
	     condition=$7, location_id=COALESCE($8::int, location_id), kebele=$9, specific_area=$10,
	     latitude=$11, longitude=$12,
	     rental_price=$13, rental_duration_value=$14, rental_duration_unit=$15,
	     deposit_amount=$16, available_from=$17, available_until=$18,
	     category_hierarchy_id=COALESCE($19::int, category_hierarchy_id),
	     location_hierarchy_id=COALESCE($20::int, location_hierarchy_id),
	     startup_fee_percent=COALESCE($21, startup_fee_percent),
	     weekly_increment_percent=COALESCE($22, weekly_increment_percent),
	     total_fee_percent=COALESCE($23, total_fee_percent),
	     total_fee_amount=COALESCE($24, total_fee_amount),
	     fee_paid=$25,
	     custom_url=COALESCE($26, custom_url),
	     social_links=COALESCE($27, social_links),
	     concept_id=$30::int,
	     placement_id=$31::int,
	     canonical_entity_id=$32::int,
	     custom_model_name=COALESCE(NULLIF($33, ''), custom_model_name),
	     attributes=COALESCE($34, attributes),
	     status='pending', admin_notes='', updated_at=NOW()
	 WHERE id=$28 AND seller_id=$29 AND status IN ('pending','rejected')`

const sqlDeleteProductImages = `DELETE FROM product_images WHERE product_id=$1`

const sqlListBySeller = `
	SELECT p.id, p.seller_id, p.location_id, p.title, COALESCE(p.price, 0),
	        COALESCE(p.description,''), p.category_id,
	        COALESCE(p.subcategory,''), COALESCE(p.item,''), p.condition,
	        p.status, p.availability_status, COALESCE(p.admin_notes,''), p.created_at, p.updated_at,
	        COALESCE(p.listing_type::text,'sale') AS listing_type,
	        p.rental_price, p.rental_duration_value, p.rental_duration_unit,
	        p.deposit_amount, to_char(p.available_from, 'YYYY-MM-DD') AS available_from, to_char(p.available_until, 'YYYY-MM-DD') AS available_until,
	        COALESCE(p.is_currently_rented,FALSE) AS is_currently_rented,
	        p.listing_duration_days, p.total_fee_percent, p.total_fee_amount,
	        COALESCE(p.fee_paid,FALSE) AS fee_paid,
	        COALESCE(p.fee_payment_pending,FALSE) AS fee_payment_pending,
	        p.expires_at,
	        p.category_hierarchy_id, p.concept_id, p.placement_id, p.canonical_entity_id,
	        COALESCE(p.custom_model_name, ''),
	        COALESCE(p.attributes, '{}'::jsonb)
	 FROM products p WHERE p.seller_id = $1 ORDER BY p.created_at DESC`

const sqlListImagesBatch = `
	SELECT DISTINCT ON (product_id) id, product_id, image_url, order_number, created_at
	 FROM product_images WHERE product_id = ANY($1::int[])
	 ORDER BY product_id, order_number ASC`

const sqlGetProductByIDAndSeller = `
	SELECT id, seller_id, location_id, title, COALESCE(price, 0),
	        COALESCE(description,''), category_id,
	        COALESCE(subcategory,''), COALESCE(item,''), condition,
	        status, availability_status, COALESCE(admin_notes,''), created_at, updated_at,
	        COALESCE(listing_type::text,'sale') AS listing_type,
	        rental_price, rental_duration_value, rental_duration_unit,
	        deposit_amount, to_char(available_from, 'YYYY-MM-DD') AS available_from, to_char(available_until, 'YYYY-MM-DD') AS available_until,
	        COALESCE(is_currently_rented,FALSE) AS is_currently_rented,
	        listing_duration_days, total_fee_percent, total_fee_amount,
	        COALESCE(fee_paid,FALSE), COALESCE(fee_payment_pending,FALSE),
	        custom_url, social_links,
	        category_hierarchy_id, concept_id, placement_id, canonical_entity_id,
	        COALESCE(custom_model_name, ''),
	        COALESCE(attributes, '{}'::jsonb)
	 FROM products WHERE id=$1 AND seller_id=$2`

const sqlGetProductImages = `
	SELECT id, product_id, image_url, order_number, created_at
	 FROM product_images WHERE product_id = $1 ORDER BY order_number`

const sqlPopularCategories = `
	WITH listing_counts AS (
		SELECT COALESCE(category_id, category_hierarchy_id) AS cat_id, COUNT(*) AS new_listings
		FROM products
		WHERE created_at >= NOW() - make_interval(days => $1)
		  AND (category_id IS NOT NULL OR category_hierarchy_id IS NOT NULL)
		GROUP BY 1
	),
	order_counts AS (
		SELECT COALESCE(p.category_id, p.category_hierarchy_id) AS cat_id, COUNT(o.id) AS order_count
		FROM order_requests o
		JOIN products p ON p.id = o.product_id
		WHERE o.created_at >= NOW() - make_interval(days => $1)
		  AND (p.category_id IS NOT NULL OR p.category_hierarchy_id IS NOT NULL)
		GROUP BY 1
	)
	SELECT
		c.id, c.name, c.slug,
		COALESCE(l.new_listings, 0)  AS new_listings,
		COALESCE(o.order_count, 0)   AS order_count,
		COALESCE(l.new_listings, 0) + COALESCE(o.order_count, 0) * 2 AS activity_score
	FROM categories c
	LEFT JOIN listing_counts l ON l.cat_id = c.id
	LEFT JOIN order_counts   o ON o.cat_id = c.id
	WHERE COALESCE(c.is_active, true) = true
	  AND (COALESCE(l.new_listings, 0) + COALESCE(o.order_count, 0)) > 0
	ORDER BY activity_score DESC
	LIMIT $2`

func (r *ProductRepo) buildApprovedWhere(ctx context.Context, f dto.ProductFilter) (string, []interface{}) {
	args := []interface{}{"approved"}
	var wb strings.Builder
	wb.WriteString("p.status = $1 AND p.availability_status = 'available' AND (p.expires_at IS NULL OR p.expires_at > NOW()) AND (COALESCE(p.listing_type::text, 'sale') <> 'rent' OR p.available_until IS NULL OR p.available_until >= CURRENT_DATE) AND u.is_active = true")

	// Unified category filter with database-driven recursive descendant matching.
	// When canonical_entity_id is set on a product, it also appears in any category
	// that has an ACTIVE entity_relationships row pointing at that category
	// (or any of its descendants). This is what makes a drill filed under "Tools"
	// automatically visible when a user browses "Construction" or "Industrial".
	targetCatID := f.CategoryHierarchyID
	if targetCatID == nil {
		targetCatID = f.CategoryID
	}
	if targetCatID != nil {
		idx := len(args) + 1
		if f.IncludeDescendants {
			wb.WriteString(fmt.Sprintf(`
 AND (
   -- Direct match: product lives inside this category subtree
   p.category_hierarchy_id IN (SELECT id FROM get_category_descendants($%d))
   OR p.category_id IN (SELECT id FROM get_category_descendants($%d))
   OR (p.category_hierarchy_id IS NULL AND p.category_id = $%d)
   -- Cross-category match: product's canonical entity is discoverable through
   -- this category subtree via entity_relationships
   OR (p.canonical_entity_id IS NOT NULL AND p.canonical_entity_id IN (
     SELECT er.source_entity_id
     FROM entity_relationships er
     WHERE er.status = 'ACTIVE'
       AND er.target_category_id IN (SELECT id FROM get_category_descendants($%d))
   ))
 )`, idx, idx, idx, idx))
		} else {
			wb.WriteString(fmt.Sprintf(`
 AND (
   p.category_hierarchy_id = $%d OR p.category_id = $%d
   OR (p.canonical_entity_id IS NOT NULL AND p.canonical_entity_id IN (
     SELECT er.source_entity_id
     FROM entity_relationships er
     WHERE er.status = 'ACTIVE' AND er.target_category_id = $%d
   ))
 )`, idx, idx, idx))
		}
		args = append(args, *targetCatID)
	}

	if f.MinPrice != nil {
		idx := len(args) + 1
		wb.WriteString(fmt.Sprintf(" AND (CASE WHEN p.listing_type = 'rent' THEN COALESCE(p.rental_price, p.price) ELSE p.price END) >= $%d", idx))
		args = append(args, *f.MinPrice)
	}
	if f.MaxPrice != nil {
		idx := len(args) + 1
		wb.WriteString(fmt.Sprintf(" AND (CASE WHEN p.listing_type = 'rent' THEN COALESCE(p.rental_price, p.price) ELSE p.price END) <= $%d", idx))
		args = append(args, *f.MaxPrice)
	}
	if f.Lat != nil && f.Lng != nil && f.MaxDistanceKM != nil && *f.MaxDistanceKM > 0 {
		idxLat := len(args) + 1
		idxLng := len(args) + 2
		idxDist := len(args) + 3
		wb.WriteString(fmt.Sprintf(` AND p.latitude IS NOT NULL AND p.longitude IS NOT NULL AND (
			6371 * acos(least(1.0, greatest(-1.0, cos(radians($%d)) * cos(radians(p.latitude)) * cos(radians(p.longitude) - radians($%d)) + sin(radians($%d)) * sin(radians(p.latitude)))))
		) <= $%d`, idxLat, idxLng, idxLat, idxDist))
		args = append(args, *f.Lat, *f.Lng, *f.MaxDistanceKM)
	}
	if f.LocationHierarchyID != nil {
		idx := len(args) + 1
		wb.WriteString(fmt.Sprintf(` AND p.location_hierarchy_id IN (SELECT id FROM get_location_descendants($%d))`, idx))
		args = append(args, *f.LocationHierarchyID)
	} else if f.LocationID != nil {
		args, _ = addWhere(&wb, args, " AND p.location_id = ", *f.LocationID)
	}
	if f.Kebele != nil && *f.Kebele != "" {
		args, _ = addWhere(&wb, args, " AND p.kebele ILIKE ", likeWrap(*f.Kebele))
	}
	if f.Woreda != nil && *f.Woreda != "" {
		args, _ = addWhere(&wb, args, " AND l.woreda ILIKE ", likeWrap(*f.Woreda))
	} else if f.Subcity != nil && *f.Subcity != "" {
		idx := len(args) + 1
		wb.WriteString(fmt.Sprintf(` AND (l.subcity ILIKE $%d OR p.location_hierarchy_id IN (SELECT id FROM location_hierarchy WHERE name_en ILIKE $%d))`, idx, idx))
		args = append(args, likeWrap(*f.Subcity))
	} else if f.Zone != nil && *f.Zone != "" {
		args, _ = addWhere(&wb, args, " AND l.zone ILIKE ", likeWrap(*f.Zone))
	} else if f.Region != nil && *f.Region != "" {
		idx := len(args) + 1
		wb.WriteString(fmt.Sprintf(` AND (
			l.region ILIKE $%d
			OR p.location_hierarchy_id IN (
				SELECT d.id FROM location_hierarchy r
				CROSS JOIN LATERAL get_location_descendants(r.id) d
				WHERE r.name_en ILIKE $%d
			)
		)`, idx, idx))
		args = append(args, likeWrap(*f.Region))
	}

	// Enhanced search with brand detection, conversational cleaning, and multilingual synonym expansion
	if f.Search != nil && *f.Search != "" {
		searchTerm := *f.Search
		cleanTerm := search.CleanConversationalSearchTerm(searchTerm)
		if cleanTerm == "" {
			cleanTerm = strings.TrimSpace(searchTerm)
		}

		synTsQuery := search.BuildSynonymTsQuery(cleanTerm)

		// Check for brand mentions using clean term
		brandQuery := `SELECT brand_name FROM extract_brands($1) LIMIT 1`
		var detectedBrand *string
		_ = r.db.QueryRow(ctx, brandQuery, cleanTerm).Scan(&detectedBrand)

		idxTerm := len(args) + 1
		args = append(args, cleanTerm)

		brandClause := ""
		if detectedBrand != nil && *detectedBrand != "" {
			idxBrand := len(args) + 1
			args = append(args, *detectedBrand)
			brandClause = fmt.Sprintf(" OR p.attributes->>'brand' ILIKE '%%' || $%d || '%%' OR p.title ILIKE '%%' || $%d || '%%'", idxBrand, idxBrand)
		}

		if synTsQuery != "" {
			idxSyn := len(args) + 1
			args = append(args, synTsQuery)

			wb.WriteString(fmt.Sprintf(` AND (
				search_vector @@ websearch_to_tsquery('simple', $%d)
				OR search_vector @@ to_tsquery('simple', $%d)
				OR p.title ILIKE '%%' || $%d || '%%'
				OR p.attributes::text ILIKE '%%' || $%d || '%%'`+brandClause+`
				OR p.category_hierarchy_id IN (SELECT id FROM get_category_descendants_by_term($%d))
				OR (p.category_hierarchy_id IS NULL AND p.category_id IN (SELECT id FROM get_category_descendants_by_term($%d)))
				OR p.canonical_entity_id IN (SELECT ea.entity_id FROM entity_aliases ea WHERE ea.normalized_alias = $%d OR ea.alias_text ILIKE '%%' || $%d || '%%')
			)`, idxTerm, idxSyn, idxTerm, idxTerm, idxTerm, idxTerm, idxTerm, idxTerm))
		} else {
			wb.WriteString(fmt.Sprintf(` AND (
				search_vector @@ websearch_to_tsquery('simple', $%d)
				OR p.title ILIKE '%%' || $%d || '%%'
				OR p.attributes::text ILIKE '%%' || $%d || '%%'`+brandClause+`
				OR p.category_hierarchy_id IN (SELECT id FROM get_category_descendants_by_term($%d))
				OR (p.category_hierarchy_id IS NULL AND p.category_id IN (SELECT id FROM get_category_descendants_by_term($%d)))
				OR p.canonical_entity_id IN (SELECT ea.entity_id FROM entity_aliases ea WHERE ea.normalized_alias = $%d OR ea.alias_text ILIKE '%%' || $%d || '%%')
			)`, idxTerm, idxTerm, idxTerm, idxTerm, idxTerm, idxTerm, idxTerm))
		}
	}

	// Dynamic JSONB attribute facet filtering
	if len(f.Attributes) > 0 {
		for k, v := range f.Attributes {
			if k != "" && v != "" {
				cleanKey := strings.Map(func(r rune) rune {
					if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
						return r
					}
					return -1
				}, k)
				if cleanKey != "" {
					idxVal := len(args) + 1
					args = append(args, v)
					wb.WriteString(fmt.Sprintf(" AND p.attributes ->> '%s' = $%d", cleanKey, idxVal))
				}
			}
		}
	}

	if f.Condition != nil && *f.Condition != "" {
		if *f.Condition == "used" {
			args, _ = addWhere(&wb, args, " AND p.condition != ", "new")
		} else {
			args, _ = addWhere(&wb, args, " AND p.condition = ", *f.Condition)
		}
	}
	if f.Subcategory != nil && *f.Subcategory != "" {
		args, _ = addWhere(&wb, args, " AND p.subcategory = ", *f.Subcategory)
	}
	if f.Item != nil && *f.Item != "" {
		args, _ = addWhere(&wb, args, " AND p.item = ", *f.Item)
	}
	if f.ListingType != nil && *f.ListingType != "" {
		args, _ = addWhere(&wb, args, " AND p.listing_type = ", *f.ListingType)
	}
	if f.SellerTier != nil && *f.SellerTier != "" {
		st := strings.ToLower(strings.TrimSpace(*f.SellerTier))
		switch st {
		case "gold,premium", "premium,gold":
			wb.WriteString(" AND u.tier IN ('gold', 'premium')")
		case "gold", "premium", "normal":
			args, _ = addWhere(&wb, args, " AND u.tier = ", st)
		}
	}

	return wb.String(), args
}

// CountApproved returns the exact total count of matching approved products in the database.
func (r *ProductRepo) CountApproved(ctx context.Context, f dto.ProductFilter) (int, error) {
	whereClause, args := r.buildApprovedWhere(ctx, f)
	countQuery := `
		SELECT COUNT(*)
		FROM products p
		LEFT JOIN categories c ON c.id = p.category_id
		LEFT JOIN locations  l ON l.id = p.location_id
		LEFT JOIN users      u ON u.id = p.seller_id
		WHERE ` + whereClause
	var count int
	err := r.db.QueryRow(ctx, countQuery, args...).Scan(&count)
	return count, err
}

func (r *ProductRepo) ListApproved(ctx context.Context, f dto.ProductFilter) ([]models.Product, error) {
	whereClause, args := r.buildApprovedWhere(ctx, f)

	hasSearch := f.Search != nil && strings.TrimSpace(*f.Search) != ""
	sortBy := ""
	if f.SortBy != nil {
		sortBy = *f.SortBy
	}

	var orderClause string
	switch sortBy {
	case "views", "most_viewed":
		orderClause = "ORDER BY COALESCE(p.view_count, 0) DESC, (CASE WHEN p.seller_tier_snapshot = 'premium' OR u.tier = 'premium' THEN 3 WHEN p.seller_tier_snapshot = 'gold' OR u.tier = 'gold' THEN 2 ELSE 1 END) DESC, p.created_at DESC"
	case "price_asc":
		orderClause = "ORDER BY (CASE WHEN p.listing_type = 'rent' THEN COALESCE(p.rental_price, p.price) ELSE p.price END) ASC, p.created_at DESC"
	case "price_desc":
		orderClause = "ORDER BY (CASE WHEN p.listing_type = 'rent' THEN COALESCE(p.rental_price, p.price) ELSE p.price END) DESC, p.created_at DESC"
	case "newest":
		orderClause = "ORDER BY p.created_at DESC"
	case "nearest":
		if f.Lat != nil && f.Lng != nil {
			orderClause = fmt.Sprintf("ORDER BY (CASE WHEN p.latitude IS NOT NULL AND p.longitude IS NOT NULL THEN (6371 * acos(least(1.0, greatest(-1.0, cos(radians(%f)) * cos(radians(p.latitude)) * cos(radians(p.longitude) - radians(%f)) + sin(radians(%f)) * sin(radians(p.latitude)))))) ELSE 999999 END) ASC, (COALESCE(p.view_count, 0) * 2 + COALESCE(p.contact_count, 0) * 5) DESC, p.created_at DESC", *f.Lat, *f.Lng, *f.Lat)
		} else {
			orderClause = "ORDER BY (CASE WHEN p.seller_tier_snapshot = 'premium' OR u.tier = 'premium' THEN 3 WHEN p.seller_tier_snapshot = 'gold' OR u.tier = 'gold' THEN 2 ELSE 1 END) DESC, (COALESCE(p.view_count, 0) * 2 + COALESCE(p.contact_count, 0) * 5) DESC, p.created_at DESC"
		}
	default: // "", "trending", "popular"
		if hasSearch {
			idxOrder := len(args) + 1
			args = append(args, strings.TrimSpace(*f.Search))
			orderClause = fmt.Sprintf(
				"ORDER BY (CASE WHEN LOWER(p.title) = LOWER($%d) THEN 0 WHEN p.title ILIKE $%d || '%%' THEN 1 WHEN p.title ILIKE '%%' || $%d || '%%' THEN 2 ELSE 3 END) ASC, (CASE WHEN p.seller_tier_snapshot = 'premium' OR u.tier = 'premium' THEN 3 WHEN p.seller_tier_snapshot = 'gold' OR u.tier = 'gold' THEN 2 ELSE 1 END) DESC, (COALESCE(p.view_count, 0) * 2 + COALESCE(p.contact_count, 0) * 5) DESC, p.created_at DESC",
				idxOrder, idxOrder, idxOrder,
			)
		} else if sortBy == "" && f.Lat != nil && f.Lng != nil {
			// When GPS coordinates provided without explicit sort or search: rank nearest first, then trending engagement
			orderClause = fmt.Sprintf("ORDER BY (CASE WHEN p.latitude IS NOT NULL AND p.longitude IS NOT NULL THEN (6371 * acos(least(1.0, greatest(-1.0, cos(radians(%f)) * cos(radians(p.latitude)) * cos(radians(p.longitude) - radians(%f)) + sin(radians(%f)) * sin(radians(p.latitude)))))) ELSE 999999 END) ASC, (COALESCE(p.view_count, 0) * 2 + COALESCE(p.contact_count, 0) * 5) DESC, p.created_at DESC", *f.Lat, *f.Lng, *f.Lat)
		} else {
			orderClause = "ORDER BY (CASE WHEN p.seller_tier_snapshot = 'premium' OR u.tier = 'premium' THEN 3 WHEN p.seller_tier_snapshot = 'gold' OR u.tier = 'gold' THEN 2 ELSE 1 END) DESC, (COALESCE(p.view_count, 0) * 2 + COALESCE(p.contact_count, 0) * 5) DESC, p.created_at DESC"
		}
	}

	idx := len(args) + 1
	offset := (f.Page - 1) * f.Limit
	args = append(args, f.Limit, offset)

	query := sqlProductSelectCols + "\n\tWHERE " + whereClause +
		"\n\t" + orderClause +
		"\n\tLIMIT $" + fmt.Sprintf("%d", idx) + " OFFSET $" + fmt.Sprintf("%d", idx+1) //nolint:gosec // G201: Building static SQL with computed $N placeholders
	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var p models.Product
		var cat models.Category
		var catID *int
		var catName, catSlug *string
		var loc models.Location
		var locID *int
		var locRegion *string
		var sellerTier, requiredBuyerTier, listingType string
		var rentalDurationUnit *string
		var availableFrom, availableUntil *string
		var socialBytes, attrsBytes []byte

		if err := rows.Scan(
			&p.ID, &p.SellerID, &p.LocationID, &p.Title, &p.Price,
			&p.Description, &p.CategoryID, &p.Subcategory, &p.Item, &p.Condition,
			&p.Status, &p.AvailabilityStatus, &p.CreatedAt, &p.UpdatedAt,
			&p.ExpiresAt,
			&catID, &catName, &catSlug,
			&locID, &locRegion, &loc.Zone, &loc.Subcity, &loc.Woreda,
			&sellerTier, &requiredBuyerTier,
			&listingType, &p.RentalPrice, &p.RentalDurationValue, &rentalDurationUnit,
			&p.DepositAmount, &availableFrom, &availableUntil, &p.IsCurrentlyRented,
			&p.CategoryHierarchyID,
			&p.LocationHierarchyID,
			&p.CustomURL,
			&socialBytes,
			&p.PublisherRole,
			&p.OrganizationID,
			&p.BrokerageDisclosureAgreed,
			&p.Latitude, &p.Longitude,
			&p.ViewCount, &p.ContactCount,
			&p.ConceptID, &p.PlacementID, &p.CanonicalEntityID, &p.CustomModelName, &attrsBytes,
		); err != nil {
			return nil, err
		}
		if len(socialBytes) > 0 {
			_ = json.Unmarshal(socialBytes, &p.SocialLinks)
		}
		if len(attrsBytes) > 0 {
			_ = json.Unmarshal(attrsBytes, &p.AttributesJSON)
		}
		p.SellerTier = sellerTier
		p.RequiredBuyerTier = requiredBuyerTier
		p.ListingType = listingType
		p.RentalDurationUnit = rentalDurationUnit
		p.AvailableFrom = availableFrom
		p.AvailableUntil = availableUntil
		if catID != nil && catName != nil && catSlug != nil {
			cat.ID = *catID
			cat.Name = *catName
			cat.Slug = *catSlug
			p.Category = &cat
		}
		if locID != nil || locRegion != nil {
			if locID != nil {
				loc.ID = *locID
			}
			if locRegion != nil {
				loc.Region = *locRegion
			}
			p.Location = &loc
		}
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(products) == 0 {
		return products, nil
	}

	idIndex := make(map[int]int, len(products))
	productIDs := make([]int, len(products))
	for i, p := range products {
		productIDs[i] = p.ID
		idIndex[p.ID] = i
	}
	imgRows, err := r.db.Query(ctx, sqlListImagesBatch, productIDs)
	if err != nil {
		return products, nil
	}
	defer imgRows.Close()
	for imgRows.Next() {
		var img models.ProductImage
		if err := imgRows.Scan(&img.ID, &img.ProductID, &img.ImageURL, &img.OrderNumber, &img.CreatedAt); err == nil {
			if i, ok := idIndex[img.ProductID]; ok {
				products[i].Images = []models.ProductImage{img}
			}
		}
	}
	return products, nil
}

func (r *ProductRepo) GetByID(ctx context.Context, id int) (*models.Product, error) {
	var p models.Product
	var cat models.Category
	var catID *int
	var catName, catSlug *string
	var loc models.Location
	var locID *int
	var locRegion *string
	var sellerTier, requiredBuyerTier, listingType string
	var rentalDurationUnit *string
	var availableFrom, availableUntil *string
	var socialBytes, attrsBytes []byte

	err := r.db.QueryRow(ctx, sqlGetProductByID, id).Scan(
		&p.ID, &p.SellerID, &p.LocationID, &p.Title, &p.Price,
		&p.Description, &p.CategoryID, &p.Subcategory, &p.Item, &p.Condition,
		&p.Status, &p.AvailabilityStatus, &p.AdminNotes, &p.CreatedAt, &p.UpdatedAt,
		&p.Kebele, &p.SpecificArea, &p.Latitude, &p.Longitude,
		&p.ExpiresAt,
		&catID, &catName, &catSlug,
		&locID, &locRegion, &loc.Zone, &loc.Subcity, &loc.Woreda,
		&sellerTier, &requiredBuyerTier, &p.SellerActive,
		&listingType, &p.RentalPrice, &p.RentalDurationValue, &rentalDurationUnit,
		&p.DepositAmount, &availableFrom, &availableUntil, &p.IsCurrentlyRented,
		&p.CurrentTenantID, &p.RentedUntil,
		&p.CategoryHierarchyID,
		&p.LocationHierarchyID,
		&p.CustomURL,
		&socialBytes,
		&p.PublisherRole,
		&p.OrganizationID,
		&p.BrokerageDisclosureAgreed,
		&p.ViewCount,
		&p.ContactCount,
		&p.SellerName,
		&p.SellerPhone,
		&p.ConceptID, &p.PlacementID, &p.CanonicalEntityID, &p.CustomModelName, &attrsBytes,
	)
	if err != nil {
		return nil, err
	}
	if len(socialBytes) > 0 {
		_ = json.Unmarshal(socialBytes, &p.SocialLinks)
	}
	if len(attrsBytes) > 0 {
		_ = json.Unmarshal(attrsBytes, &p.AttributesJSON)
	}
	p.SellerTier = sellerTier
	p.RequiredBuyerTier = requiredBuyerTier
	p.ListingType = listingType
	p.RentalDurationUnit = rentalDurationUnit
	p.AvailableFrom = availableFrom
	p.AvailableUntil = availableUntil
	if catID != nil {
		cat.ID = *catID
		cat.Name = *catName
		cat.Slug = *catSlug
		p.Category = &cat
	}
	if locID != nil || locRegion != nil {
		if locID != nil {
			loc.ID = *locID
		}
		if locRegion != nil {
			loc.Region = *locRegion
		}
		p.Location = &loc
	}

	imgRows, err := r.db.Query(ctx, sqlGetProductImages, id)
	if err != nil {
		return nil, err
	}
	defer imgRows.Close()
	for imgRows.Next() {
		var img models.ProductImage
		if err := imgRows.Scan(&img.ID, &img.ProductID, &img.ImageURL, &img.OrderNumber, &img.CreatedAt); err != nil {
			return nil, err
		}
		p.Images = append(p.Images, img)
	}
	return &p, imgRows.Err()
}

func (r *ProductRepo) CheckDuplicate(ctx context.Context, sellerID int, title string, price float64) (bool, error) {
	var exists bool
	err := r.db.QueryRow(ctx, sqlCheckDuplicate, sellerID, title, price).Scan(&exists)
	return exists, err
}

func (r *ProductRepo) Create(ctx context.Context, p *models.Product, imageURLs []string) (int, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Atomic upload-payment enforcement across all user tiers (normal, gold, premium):
	// Once a listing has been deleted, future uploads require an unconsumed paid upload credit.
	var reuploadRequired bool
	var paidCredits int
	err = tx.QueryRow(ctx, `
		SELECT COALESCE(reupload_payment_required, false), COALESCE(paid_upload_credits, 0)
		FROM users
		WHERE id = $1
		FOR UPDATE
	`, p.SellerID).Scan(&reuploadRequired, &paidCredits)
	if err != nil {
		return 0, fmt.Errorf("seller account not found: %w", err)
	}
	if reuploadRequired && paidCredits <= 0 {
		return 0, apperrors.PayReuploadPaymentRequired()
	}

	consumedCredit := false
	if paidCredits > 0 {
		_, err = tx.Exec(ctx, `
			UPDATE users
			SET paid_upload_credits = GREATEST(paid_upload_credits - 1, 0),
			    updated_at = NOW()
			WHERE id = $1
		`, p.SellerID)
		if err != nil {
			return 0, err
		}
		consumedCredit = true
	}

	catHierarchyID := p.CategoryHierarchyID
	if catHierarchyID == nil {
		catHierarchyID = p.CategoryID
	}
	conceptID := p.ConceptID
	if conceptID == nil {
		conceptID = catHierarchyID
	}
	placementID := p.PlacementID
	if placementID == nil {
		placementID = catHierarchyID
	}
	socialJSON := []byte("{}")
	if len(p.SocialLinks) > 0 {
		b, err := json.Marshal(p.SocialLinks)
		if err == nil {
			socialJSON = b
		}
	}
	attrsJSON := []byte("{}")
	if len(p.AttributesJSON) > 0 {
		b, err := json.Marshal(p.AttributesJSON)
		if err == nil {
			attrsJSON = b
		}
	}
	var priceParam interface{} = p.Price
	if p.ListingType == "announce" && p.Price <= 0 {
		priceParam = nil
	}
	var id int
	pubRole := p.PublisherRole
	if pubRole == "" {
		pubRole = "owner"
	}
	err = tx.QueryRow(ctx, sqlCreateProduct,
		p.SellerID, p.LocationID, p.Title, priceParam, p.Description,
		p.CategoryID, p.Subcategory, p.Item, p.Condition,
		p.ListingDurationDays, p.StartupFeePercent, p.WeeklyIncrementPercent, p.TotalFeePercent, p.TotalFeeAmount,
		nullStr(p.Kebele), nullStr(p.SpecificArea), p.Latitude, p.Longitude,
		p.ListingType, p.RentalPrice, p.RentalDurationValue, nullStrPtr(p.RentalDurationUnit), p.DepositAmount, nullStrPtr(p.AvailableFrom), nullStrPtr(p.AvailableUntil),
		catHierarchyID, p.LocationHierarchyID,
		nullStrPtr(p.CustomURL), socialJSON,
		pubRole, p.OrganizationID, p.BrokerageDisclosureAgreed,
		conceptID, placementID, p.CanonicalEntityID, p.CustomModelName, attrsJSON,
	).Scan(&id)
	if err != nil {
		return 0, err
	}
	if consumedCredit {
		if _, err = tx.Exec(ctx, `UPDATE products SET fee_paid = true, fee_paid_at = NOW(), updated_at = NOW() WHERE id = $1`, id); err != nil {
			return 0, err
		}
		p.FeePaid = true
	}
	for i, url := range imageURLs {
		if _, err = tx.Exec(ctx, sqlCreateProductImage, id, url, i+1); err != nil {
			return 0, err
		}
	}
	return id, tx.Commit(ctx)
}

// GetUploadEligibility reports whether a seller may publish right now or must pay first after a prior deletion.
func (r *ProductRepo) GetUploadEligibility(ctx context.Context, sellerID int) (*models.UploadEligibility, error) {
	el := &models.UploadEligibility{
		CanUpload:    true,
		Tier:         "normal",
		UploadFeeETB: 50.0,
	}
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(deleted_listings_count, 0),
		       COALESCE(reupload_payment_required, false),
		       COALESCE(paid_upload_credits, 0),
			       CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::text, 'normal') END
		FROM users
		WHERE id = $1
	`, sellerID).Scan(&el.DeletedListingsCount, &el.ReuploadPaymentRequired, &el.PaidUploadCredits, &el.Tier)
	if err != nil {
		return nil, fmt.Errorf("seller account not found: %w", err)
	}

	var feeStr string
	if err := r.db.QueryRow(ctx, `SELECT value FROM platform_settings WHERE key = 'listing_fee_etb'`).Scan(&feeStr); err == nil {
		var f float64
		if _, scanErr := fmt.Sscanf(feeStr, "%f", &f); scanErr == nil && f > 0 {
			el.UploadFeeETB = f
		}
	}

	if el.ReuploadPaymentRequired && el.PaidUploadCredits <= 0 {
		el.CanUpload = false
		el.PaymentRequired = true
		el.Message = fmt.Sprintf(
			"Upload payment of ETB %.0f required: you have %d prior deleted listing(s) and 0 active upload credits.",
			el.UploadFeeETB, el.DeletedListingsCount,
		)
	}
	return el, nil
}

// deleteProductAndLockReupload deletes a listing anytime (any status, any tier) while recording
// an immutable audit snapshot and marking the seller as requiring payment before uploading again.
func deleteProductAndLockReupload(
	ctx context.Context,
	db *pgxpool.Pool,
	productID int,
	actorUserID *int,
	actorRole string,
	expectedSellerID *int,
	scope *models.AdminScope,
) error {
	if scope != nil && (scope.AdminID <= 0 || actorUserID == nil || *actorUserID != scope.AdminID) {
		return errors.New("authenticated administrator identity does not match the geographic scope")
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if scope != nil {
		var authorizedAdminID int
		if err := tx.QueryRow(ctx, `
			SELECT id FROM users
			WHERE id=$1 AND role='admin' AND is_active=true
			  AND scope_revoked_at IS NULL
			  AND (scope_valid_until IS NULL OR scope_valid_until > NOW())
			FOR SHARE`, scope.AdminID).Scan(&authorizedAdminID); err != nil {
			return fmt.Errorf("administrator geographic assignment is no longer active: %w", err)
		}
	}

	var sellerID int
	var title, listingType, sellerTier string
	var feePaid bool
	where := `p.id=$1`
	args := []interface{}{productID}
	if expectedSellerID != nil {
		where += ` AND p.seller_id=$2`
		args = append(args, *expectedSellerID)
	}
	if scope != nil {
		predicate, scopeArgs := productScopePredicate(*scope, "p", len(args)+1)
		where += ` AND ` + predicate
		args = append(args, scopeArgs...)
	}
	query := `SELECT p.seller_id, COALESCE(p.title, ''), COALESCE(p.listing_type::text, 'sale'),
		COALESCE(p.fee_paid, false),
		CASE WHEN (u.membership_expires_at IS NOT NULL AND u.membership_expires_at <= NOW()) OR (u.tier_expires_at IS NOT NULL AND u.tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(u.tier::text, 'normal') END
		FROM products p JOIN users u ON u.id=p.seller_id
		WHERE ` + where + ` FOR UPDATE OF p`
	err = tx.QueryRow(ctx, query, args...).Scan(&sellerID, &title, &listingType, &feePaid, &sellerTier)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("product not found")
		}
		return err
	}

	if actorRole != "admin" {
		actorRole = "seller"
	}

	if err = WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "listing_deletion",
		Action:       "LISTING_DELETED",
		ActorUserID:  actorUserID,
		TargetUserID: &sellerID,
		EntityType:   "product",
		EntityID:     func() *int64 { v := int64(productID); return &v }(),
		Details: map[string]interface{}{
			"product_title":         title,
			"listing_type":          listingType,
			"seller_tier_at_delete": sellerTier,
			"was_fee_paid":          feePaid,
			"deleted_by_role":       actorRole,
		},
	}); err != nil {
		return fmt.Errorf("record deletion event: %w", err)
	}

	tag, err := tx.Exec(ctx, `DELETE FROM products WHERE id = $1`, productID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("product not found")
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET deleted_listings_count = deleted_listings_count + 1,
		    reupload_payment_required = true,
		    updated_at = NOW()
		WHERE id = $1
	`, sellerID)
	if err != nil {
		return fmt.Errorf("enforce reupload payment lock: %w", err)
	}

	return tx.Commit(ctx)
}

func (r *ProductRepo) Update(ctx context.Context, p *models.Product, imageURLs []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var socialJSON interface{}
	if len(p.SocialLinks) > 0 {
		b, err := json.Marshal(p.SocialLinks)
		if err == nil {
			socialJSON = b
		}
	}
	var attrsJSON interface{}
	if len(p.AttributesJSON) > 0 {
		b, err := json.Marshal(p.AttributesJSON)
		if err == nil {
			attrsJSON = b
		}
	}
	var priceParam interface{} = p.Price
	if p.ListingType == "announce" && p.Price <= 0 {
		priceParam = nil
	}

	tag, err := tx.Exec(ctx, sqlUpdateProduct,
		p.Title, priceParam, p.Description, p.CategoryID, p.Subcategory, p.Item,
		p.Condition, p.LocationID, nullStr(p.Kebele), nullStr(p.SpecificArea),
		p.Latitude, p.Longitude,
		p.RentalPrice, p.RentalDurationValue, nullStrPtr(p.RentalDurationUnit),
		p.DepositAmount, nullStrPtr(p.AvailableFrom), nullStrPtr(p.AvailableUntil),
		p.CategoryHierarchyID,
		p.LocationHierarchyID,
		p.StartupFeePercent, p.WeeklyIncrementPercent, p.TotalFeePercent, p.TotalFeeAmount, p.FeePaid,
		nullStrPtr(p.CustomURL), socialJSON,
		p.ID, p.SellerID,
		p.ConceptID, p.PlacementID, p.CanonicalEntityID, p.CustomModelName, attrsJSON,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("product not found or cannot be edited in its current state")
	}
	if len(imageURLs) > 0 {
		if _, err = tx.Exec(ctx, sqlDeleteProductImages, p.ID); err != nil {
			return err
		}
		for i, url := range imageURLs {
			if _, err = tx.Exec(ctx, sqlCreateProductImage, p.ID, url, i+1); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

func (r *ProductRepo) ListBySeller(ctx context.Context, sellerID int) ([]models.Product, error) {
	rows, err := r.db.Query(ctx, sqlListBySeller, sellerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var products []models.Product
	for rows.Next() {
		var p models.Product
		var listingType string
		var rentalDurationUnit *string
		var availableFrom, availableUntil *string
		var attrsBytes []byte
		if err := rows.Scan(
			&p.ID, &p.SellerID, &p.LocationID, &p.Title, &p.Price,
			&p.Description, &p.CategoryID, &p.Subcategory, &p.Item, &p.Condition,
			&p.Status, &p.AvailabilityStatus, &p.AdminNotes, &p.CreatedAt, &p.UpdatedAt,
			&listingType, &p.RentalPrice, &p.RentalDurationValue, &rentalDurationUnit,
			&p.DepositAmount, &availableFrom, &availableUntil, &p.IsCurrentlyRented,
			&p.ListingDurationDays, &p.TotalFeePercent, &p.TotalFeeAmount,
			&p.FeePaid, &p.FeePaymentPending, &p.ExpiresAt,
			&p.CategoryHierarchyID, &p.ConceptID, &p.PlacementID, &p.CanonicalEntityID,
			&p.CustomModelName, &attrsBytes,
		); err != nil {
			return nil, err
		}
		if len(attrsBytes) > 0 {
			_ = json.Unmarshal(attrsBytes, &p.AttributesJSON)
		}
		p.ListingType = listingType
		p.RentalDurationUnit = rentalDurationUnit
		p.AvailableFrom = availableFrom
		p.AvailableUntil = availableUntil
		products = append(products, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(products) == 0 {
		return products, nil
	}
	idIndex := make(map[int]int, len(products))
	productIDs := make([]int, len(products))
	for i, p := range products {
		productIDs[i] = p.ID
		idIndex[p.ID] = i
	}
	imgRows, err := r.db.Query(ctx, sqlListImagesBatch, productIDs)
	if err == nil {
		defer imgRows.Close()
		for imgRows.Next() {
			var img models.ProductImage
			if err := imgRows.Scan(&img.ID, &img.ProductID, &img.ImageURL, &img.OrderNumber, &img.CreatedAt); err == nil {
				if i, ok := idIndex[img.ProductID]; ok {
					products[i].Images = []models.ProductImage{img}
				}
			}
		}
	}
	return products, nil
}

func (r *ProductRepo) GetByIDAndSeller(ctx context.Context, id, sellerID int) (*models.Product, error) {
	var p models.Product
	var listingType string
	var rentalDurationUnit *string
	var availableFrom, availableUntil *string
	var socialBytes, attrsBytes []byte
	err := r.db.QueryRow(ctx, sqlGetProductByIDAndSeller, id, sellerID).Scan(
		&p.ID, &p.SellerID, &p.LocationID, &p.Title, &p.Price,
		&p.Description, &p.CategoryID, &p.Subcategory, &p.Item, &p.Condition,
		&p.Status, &p.AvailabilityStatus, &p.AdminNotes, &p.CreatedAt, &p.UpdatedAt,
		&listingType, &p.RentalPrice, &p.RentalDurationValue, &rentalDurationUnit,
		&p.DepositAmount, &availableFrom, &availableUntil, &p.IsCurrentlyRented,
		&p.ListingDurationDays, &p.TotalFeePercent, &p.TotalFeeAmount,
		&p.FeePaid, &p.FeePaymentPending,
		&p.CustomURL, &socialBytes,
		&p.CategoryHierarchyID, &p.ConceptID, &p.PlacementID, &p.CanonicalEntityID,
		&p.CustomModelName, &attrsBytes,
	)
	if err != nil {
		return nil, err
	}
	if len(socialBytes) > 0 {
		_ = json.Unmarshal(socialBytes, &p.SocialLinks)
	}
	if len(attrsBytes) > 0 {
		_ = json.Unmarshal(attrsBytes, &p.AttributesJSON)
	}
	p.ListingType = listingType
	p.RentalDurationUnit = rentalDurationUnit
	p.AvailableFrom = availableFrom
	p.AvailableUntil = availableUntil
	imgRows, err := r.db.Query(ctx, sqlGetProductImages, id)
	if err == nil {
		defer imgRows.Close()
		for imgRows.Next() {
			var img models.ProductImage
			if err := imgRows.Scan(&img.ID, &img.ProductID, &img.ImageURL, &img.OrderNumber, &img.CreatedAt); err == nil {
				p.Images = append(p.Images, img)
			}
		}
	}
	return &p, nil
}

func (r *ProductRepo) SetAvailabilityStatus(ctx context.Context, id, sellerID int, status string) error {
	tag, err := r.db.Exec(ctx, `UPDATE products SET availability_status=$1, updated_at=NOW()
		WHERE id=$2 AND seller_id=$3 AND status='approved'`, status, id, sellerID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return errors.New("approved listing not found")
	}
	return nil
}

func (r *ProductRepo) PopularCategories(ctx context.Context, days, limit int) ([]models.PopularCategory, error) {
	rows, err := r.db.Query(ctx, sqlPopularCategories, days, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.PopularCategory
	for rows.Next() {
		var p models.PopularCategory
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.NewListings, &p.OrderCount, &p.ActivityScore); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// CountActiveBySeller returns the number of active/pending listings currently owned by sellerID.
func (r *ProductRepo) CountActiveBySeller(ctx context.Context, sellerID int) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `
		SELECT COUNT(*) FROM products
		WHERE seller_id = $1 AND status IN ('approved', 'pending')
	`, sellerID).Scan(&count)
	return count, err
}
