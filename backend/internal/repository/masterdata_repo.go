package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

type MasterDataRepository interface {
	GetExistingLocationsMap(ctx context.Context) (map[int]*models.MasterLocationNode, error)
	GetExistingCategoriesMap(ctx context.Context) (map[int]*models.MasterCategoryNode, error)
	GetLocationsForExport(ctx context.Context, regionCode string) ([]models.MasterLocationNode, error)
	GetCategoriesForExport(ctx context.Context, systemCode, rootSlug string) ([]models.MasterCategoryNode, error)
	UpsertLocationBatch(ctx context.Context, nodes []models.MasterLocationNode, adminID int) error
	UpsertCategoryBatch(ctx context.Context, nodes []models.MasterCategoryNode, adminID int) error
	GetMasterDataStatus(ctx context.Context) (*models.MasterDataStatus, error)
	LogMasterDataAudit(ctx context.Context, adminID int, action string, catID *int, oldVal, newVal interface{}, reason, ip string) error
}

type MasterDataRepo struct {
	db *pgxpool.Pool
}

func NewMasterDataRepo(db *pgxpool.Pool) *MasterDataRepo {
	return &MasterDataRepo{db: db}
}

func (r *MasterDataRepo) GetExistingLocationsMap(ctx context.Context) (map[int]*models.MasterLocationNode, error) {
	query := `
		SELECT 
			id, parent_id, location_type, name_en, COALESCE(name_am,''), COALESCE(name_om,''), COALESCE(name_ti,''),
			slug, COALESCE(admin_code,''), level, COALESCE(path,''), display_order, is_active, is_leaf, is_deprecated,
			replaced_by_id, latitude, longitude, min_lat, max_lat, min_lng, max_lng,
			COALESCE(aliases, '{}'), COALESCE(source, 'authoritative'), COALESCE(verification_status, 'verified')
		FROM location_hierarchy
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query locations: %w", err)
	}
	defer rows.Close()

	result := make(map[int]*models.MasterLocationNode)
	for rows.Next() {
		var n models.MasterLocationNode
		var (
			parentID, replacedByID                   *int
			lat, lng, minLat, maxLat, minLng, maxLng *float64
			aliases                                  []string
		)
		err := rows.Scan(
			&n.ID, &parentID, &n.Type, &n.Names.En, &n.Names.Am, &n.Names.Om, &n.Names.Ti,
			&n.Slug, &n.Code, &n.Level, &n.Path, &n.DisplayOrder, &n.IsActive, &n.IsLeaf, &n.IsDeprecated,
			&replacedByID, &lat, &lng, &minLat, &maxLat, &minLng, &maxLng,
			&aliases, &n.Source, &n.VerificationStatus,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan location: %w", err)
		}
		n.ParentID = parentID
		n.ReplacedByID = replacedByID
		n.Aliases = aliases
		if lat != nil || lng != nil || minLat != nil {
			n.Coordinates = &models.LocationCoordinates{
				Latitude:  lat,
				Longitude: lng,
			}
			if minLat != nil || maxLat != nil {
				n.Coordinates.BBox = &models.BBox{
					MinLat: minLat,
					MaxLat: maxLat,
					MinLng: minLng,
					MaxLng: maxLng,
				}
			}
		}
		result[n.ID] = &n
	}
	return result, nil
}

func (r *MasterDataRepo) GetExistingCategoriesMap(ctx context.Context) (map[int]*models.MasterCategoryNode, error) {
	query := `
		SELECT 
			id, parent_id, classification_system_code, name_en, COALESCE(name_am,''), COALESCE(name_om,''), COALESCE(name_ti,''),
			slug, description, level, COALESCE(path,''), display_order, icon, image_url,
			is_active, is_leaf, is_archived, needs_review, COALESCE(review_reasons, '{}'::text[]), meta_title, meta_description
		FROM category_hierarchy
	`
	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query categories: %w", err)
	}
	defer rows.Close()

	result := make(map[int]*models.MasterCategoryNode)
	for rows.Next() {
		var c models.MasterCategoryNode
		var parentID *int
		var desc, icon, img, metaT, metaD *string
		err := rows.Scan(
			&c.ID, &parentID, &c.ClassificationSystemCode, &c.Names.En, &c.Names.Am, &c.Names.Om, &c.Names.Ti,
			&c.Slug, &desc, &c.Level, &c.Path, &c.DisplayOrder, &icon, &img,
			&c.IsActive, &c.IsLeaf, &c.IsArchived, &c.NeedsReview, &c.ReviewReasons, &metaT, &metaD,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		c.ParentID = parentID
		c.Description = desc
		c.Icon = icon
		c.ImageURL = img
		c.MetaTitle = metaT
		c.MetaDescription = metaD
		c.Aliases = []string{}
		c.Redirects = []string{}
		result[c.ID] = &c
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read categories: %w", err)
	}
	rows.Close()

	if len(result) == 0 {
		return result, nil
	}
	categoryIDs := make([]int, 0, len(result))
	for id := range result {
		categoryIDs = append(categoryIDs, id)
	}
	aliasRows, err := r.db.Query(ctx, `
		SELECT category_id, alias, COALESCE(language, 'und')
		FROM category_aliases
		WHERE category_id = ANY($1)
		ORDER BY category_id, language, alias
	`, categoryIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to query category aliases: %w", err)
	}
	for aliasRows.Next() {
		var categoryID int
		var alias, language string
		if err := aliasRows.Scan(&categoryID, &alias, &language); err != nil {
			aliasRows.Close()
			return nil, fmt.Errorf("failed to scan category alias: %w", err)
		}
		if category := result[categoryID]; category != nil {
			if language == "or" {
				language = "om"
			}
			if language == "und" {
				category := result[categoryID]
				if category != nil {
					category.Aliases = append(category.Aliases, alias)
				}
				continue
			}
			if language == "en" || language == "am" || language == "om" || language == "ti" {
				if category.LocalizedAliases == nil {
					category.LocalizedAliases = make(map[string][]string)
				}
				category.LocalizedAliases[language] = append(category.LocalizedAliases[language], alias)
			}
		}
	}
	if err := aliasRows.Err(); err != nil {
		aliasRows.Close()
		return nil, fmt.Errorf("failed to read category aliases: %w", err)
	}
	aliasRows.Close()

	mappingRows, err := r.db.Query(ctx, `
		SELECT category_id, standard_code, standard_version, external_code,
		       COALESCE(external_label, ''), mapping_relation, mapping_status,
		       COALESCE(source_uri, ''), COALESCE(notes, '')
		FROM category_classification_mappings
		WHERE category_id = ANY($1)
		ORDER BY category_id, standard_code, standard_version, external_code
	`, categoryIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to query external category mappings: %w", err)
	}
	for mappingRows.Next() {
		var categoryID int
		var mapping models.ExternalClassificationMapping
		if err := mappingRows.Scan(
			&categoryID, &mapping.StandardCode, &mapping.StandardVersion, &mapping.ExternalCode,
			&mapping.ExternalLabel, &mapping.MappingRelation, &mapping.MappingStatus,
			&mapping.SourceURI, &mapping.Notes,
		); err != nil {
			mappingRows.Close()
			return nil, fmt.Errorf("failed to scan external category mapping: %w", err)
		}
		if category := result[categoryID]; category != nil {
			category.ExternalClassifications = append(category.ExternalClassifications, mapping)
		}
	}
	if err := mappingRows.Err(); err != nil {
		mappingRows.Close()
		return nil, fmt.Errorf("failed to read external category mappings: %w", err)
	}
	mappingRows.Close()
	return result, nil
}

func (r *MasterDataRepo) GetLocationsForExport(ctx context.Context, regionCode string) ([]models.MasterLocationNode, error) {
	locs, err := r.GetExistingLocationsMap(ctx)
	if err != nil {
		return nil, err
	}

	var list []models.MasterLocationNode
	for _, l := range locs {
		if regionCode == "" || l.Code == regionCode || (l.ParentCode != nil && *l.ParentCode == regionCode) {
			list = append(list, *l)
		}
	}
	return list, nil
}

func (r *MasterDataRepo) GetCategoriesForExport(ctx context.Context, systemCode, rootSlug string) ([]models.MasterCategoryNode, error) {
	cats, err := r.GetExistingCategoriesMap(ctx)
	if err != nil {
		return nil, err
	}

	var list []models.MasterCategoryNode
	for _, c := range cats {
		if systemCode != "" && c.ClassificationSystemCode != systemCode {
			continue
		}
		list = append(list, *c)
	}
	return list, nil
}

func (r *MasterDataRepo) UpsertLocationBatch(ctx context.Context, nodes []models.MasterLocationNode, adminID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Sort locations by Level ASC to guarantee parent locations are inserted before children
	sort.SliceStable(nodes, func(i, j int) bool {
		return nodes[i].Level < nodes[j].Level
	})

	upsertSQL := `
		INSERT INTO location_hierarchy (
			id, parent_id, location_type, name_en, name_am, name_om, name_ti,
			slug, admin_code, level, display_order, is_active, is_leaf, is_deprecated,
			replaced_by_id, latitude, longitude, min_lat, max_lat, min_lng, max_lng,
			aliases, source, verification_status, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21,
			$22, $23, $24, NOW()
		)
		ON CONFLICT (id) DO UPDATE SET
			parent_id = EXCLUDED.parent_id,
			location_type = EXCLUDED.location_type,
			name_en = EXCLUDED.name_en,
			name_am = EXCLUDED.name_am,
			name_om = EXCLUDED.name_om,
			name_ti = EXCLUDED.name_ti,
			slug = EXCLUDED.slug,
			admin_code = EXCLUDED.admin_code,
			level = EXCLUDED.level,
			display_order = EXCLUDED.display_order,
			is_active = EXCLUDED.is_active,
			is_leaf = EXCLUDED.is_leaf,
			is_deprecated = EXCLUDED.is_deprecated,
			replaced_by_id = EXCLUDED.replaced_by_id,
			latitude = EXCLUDED.latitude,
			longitude = EXCLUDED.longitude,
			min_lat = EXCLUDED.min_lat,
			max_lat = EXCLUDED.max_lat,
			min_lng = EXCLUDED.min_lng,
			max_lng = EXCLUDED.max_lng,
			aliases = EXCLUDED.aliases,
			source = EXCLUDED.source,
			verification_status = EXCLUDED.verification_status,
			updated_at = NOW();
	`

	batchSize := 200
	for i := 0; i < len(nodes); i += batchSize {
		end := i + batchSize
		if end > len(nodes) {
			end = len(nodes)
		}
		chunk := nodes[i:end]

		batch := &pgx.Batch{}
		for _, n := range chunk {
			var lat, lng, minLat, maxLat, minLng, maxLng *float64
			if n.Coordinates != nil {
				lat = n.Coordinates.Latitude
				lng = n.Coordinates.Longitude
				if n.Coordinates.BBox != nil {
					minLat = n.Coordinates.BBox.MinLat
					maxLat = n.Coordinates.BBox.MaxLat
					minLng = n.Coordinates.BBox.MinLng
					maxLng = n.Coordinates.BBox.MaxLng
				}
			}

			batch.Queue(upsertSQL,
				n.ID, n.ParentID, n.Type, n.Names.En, n.Names.Am, n.Names.Om, n.Names.Ti,
				n.Slug, n.Code, n.Level, n.DisplayOrder, n.IsActive, n.IsLeaf, n.IsDeprecated,
				n.ReplacedByID, lat, lng, minLat, maxLat, minLng, maxLng,
				n.Aliases, n.Source, n.VerificationStatus,
			)
		}

		br := tx.SendBatch(ctx, batch)
		for j := 0; j < len(chunk); j++ {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return fmt.Errorf("failed to upsert location chunk %d-%d: %w", i, end, err)
			}
		}
		if err := br.Close(); err != nil {
			return fmt.Errorf("failed closing location batch %d-%d: %w", i, end, err)
		}
	}

	return tx.Commit(ctx)
}

func (r *MasterDataRepo) UpsertCategoryBatch(ctx context.Context, nodes []models.MasterCategoryNode, adminID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// Sort categories by Level ASC to guarantee parent categories are inserted before children
	sort.SliceStable(nodes, func(i, j int) bool {
		return nodes[i].Level < nodes[j].Level
	})

	upsertSQL := `
		INSERT INTO category_hierarchy (
			id, parent_id, classification_system_code, name_en, name_am, name_om, name_ti,
			slug, description, level, path, display_order, icon, image_url,
			is_active, is_leaf, is_archived, needs_review, review_reasons, meta_title, meta_description, i18n, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7,
			$8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21, $22, NOW()
		)
		ON CONFLICT (id) DO UPDATE SET
			parent_id = EXCLUDED.parent_id,
			classification_system_code = EXCLUDED.classification_system_code,
			name_en = EXCLUDED.name_en,
			name_am = EXCLUDED.name_am,
			name_om = EXCLUDED.name_om,
			name_ti = EXCLUDED.name_ti,
			slug = EXCLUDED.slug,
			description = EXCLUDED.description,
			level = EXCLUDED.level,
			path = EXCLUDED.path,
			display_order = EXCLUDED.display_order,
			icon = EXCLUDED.icon,
			image_url = EXCLUDED.image_url,
			is_active = EXCLUDED.is_active,
			is_leaf = EXCLUDED.is_leaf,
			is_archived = EXCLUDED.is_archived,
			needs_review = EXCLUDED.needs_review,
			review_reasons = EXCLUDED.review_reasons,
			meta_title = EXCLUDED.meta_title,
			meta_description = EXCLUDED.meta_description,
			i18n = EXCLUDED.i18n,
			updated_at = NOW();
	`

	batchSize := 500
	for i := 0; i < len(nodes); i += batchSize {
		end := i + batchSize
		if end > len(nodes) {
			end = len(nodes)
		}
		chunk := nodes[i:end]

		batch := &pgx.Batch{}
		for _, c := range chunk {
			reviewReasons := c.ReviewReasons
			if reviewReasons == nil {
				reviewReasons = []string{}
			}
			i18nBytes, _ := json.Marshal(map[string]string{
				"en": c.Names.En,
				"am": c.Names.Am,
				"om": c.Names.Om,
				"ti": c.Names.Ti,
			})

			batch.Queue(upsertSQL,
				c.ID, c.ParentID, c.ClassificationSystemCode, c.Names.En, c.Names.Am, c.Names.Om, c.Names.Ti,
				c.Slug, c.Description, c.Level, c.Path, c.DisplayOrder, c.Icon, c.ImageURL,
				c.IsActive, c.IsLeaf, c.IsArchived, c.NeedsReview, reviewReasons,
				c.MetaTitle, c.MetaDescription, string(i18nBytes),
			)
		}

		br := tx.SendBatch(ctx, batch)
		for j := 0; j < len(chunk); j++ {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return fmt.Errorf("failed to upsert category chunk %d-%d: %w", i, end, err)
			}
		}
		if err := br.Close(); err != nil {
			return fmt.Errorf("failed closing category batch %d-%d: %w", i, end, err)
		}
	}

	// Synchronize category search aliases
	aliasBatch := &pgx.Batch{}
	aliasCount := 0
	aliasUpsertSQL := `
		INSERT INTO category_aliases (category_id, alias, language)
		VALUES ($1, $2, $3)
		ON CONFLICT (category_id, alias, language) DO NOTHING;
	`
	queueAlias := func(categoryID int, alias, language string) {
		alias = strings.TrimSpace(alias)
		language = strings.ToLower(strings.TrimSpace(language))
		if language == "or" {
			language = "om"
		}
		if alias == "" || (language != "en" && language != "am" && language != "om" && language != "ti" && language != "und") {
			return
		}
		aliasBatch.Queue(aliasUpsertSQL, categoryID, alias, language)
		aliasCount++
	}
	for _, c := range nodes {
		for _, a := range c.Aliases {
			if !strings.EqualFold(strings.TrimSpace(a), c.Names.En) {
				queueAlias(c.ID, a, "und")
			}
		}
		for language, aliases := range c.LocalizedAliases {
			for _, alias := range aliases {
				queueAlias(c.ID, alias, language)
			}
		}
		if aliasCount >= 500 {
			br := tx.SendBatch(ctx, aliasBatch)
			for k := 0; k < aliasBatch.Len(); k++ {
				if _, err := br.Exec(); err != nil {
					br.Close()
					return fmt.Errorf("failed to upsert category alias: %w", err)
				}
			}
			if err := br.Close(); err != nil {
				return fmt.Errorf("failed closing alias batch: %w", err)
			}
			aliasBatch = &pgx.Batch{}
			aliasCount = 0
		}
	}
	if aliasBatch.Len() > 0 {
		br := tx.SendBatch(ctx, aliasBatch)
		for k := 0; k < aliasBatch.Len(); k++ {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return fmt.Errorf("failed to upsert final category aliases: %w", err)
			}
		}
		if err := br.Close(); err != nil {
			return fmt.Errorf("failed closing final alias batch: %w", err)
		}
	}

	mappingBatch := &pgx.Batch{}
	mappingCount := 0
	mappingUpsertSQL := `
		INSERT INTO category_classification_mappings (
			category_id, standard_code, standard_version, external_code, external_label,
			mapping_relation, mapping_status, source_uri, notes, updated_at
		) VALUES ($1, $2, $3, $4, NULLIF($5, ''), $6, $7, NULLIF($8, ''), NULLIF($9, ''), NOW())
		ON CONFLICT (category_id, standard_code, standard_version, external_code) DO UPDATE SET
			external_label = CASE
				WHEN category_classification_mappings.mapping_status = 'verified'
				 AND EXCLUDED.mapping_status IN ('draft', 'review')
				THEN category_classification_mappings.external_label
				ELSE EXCLUDED.external_label
			END,
			mapping_relation = CASE
				WHEN category_classification_mappings.mapping_status = 'verified'
				 AND EXCLUDED.mapping_status IN ('draft', 'review')
				THEN category_classification_mappings.mapping_relation
				ELSE EXCLUDED.mapping_relation
			END,
			mapping_status = CASE
				WHEN category_classification_mappings.mapping_status = 'verified'
				 AND EXCLUDED.mapping_status IN ('draft', 'review')
				THEN category_classification_mappings.mapping_status
				ELSE EXCLUDED.mapping_status
			END,
			verified_at = CASE
				WHEN category_classification_mappings.mapping_status = 'verified'
				 AND EXCLUDED.mapping_status IN ('draft', 'review')
				THEN category_classification_mappings.verified_at
				WHEN EXCLUDED.mapping_status = 'verified'
				THEN COALESCE(category_classification_mappings.verified_at, NOW())
				ELSE NULL
			END,
			source_uri = CASE
				WHEN category_classification_mappings.mapping_status = 'verified'
				 AND EXCLUDED.mapping_status IN ('draft', 'review')
				THEN category_classification_mappings.source_uri
				ELSE EXCLUDED.source_uri
			END,
			notes = CASE
				WHEN category_classification_mappings.mapping_status = 'verified'
				 AND EXCLUDED.mapping_status IN ('draft', 'review')
				THEN category_classification_mappings.notes
				ELSE EXCLUDED.notes
			END,
			updated_at = NOW();
	`
	for _, c := range nodes {
		for _, mapping := range c.ExternalClassifications {
			relation := strings.ToLower(strings.TrimSpace(mapping.MappingRelation))
			if relation == "" {
				relation = "related"
			}
			status := strings.ToLower(strings.TrimSpace(mapping.MappingStatus))
			if status == "" {
				status = "draft"
			}
			mappingBatch.Queue(mappingUpsertSQL,
				c.ID, strings.TrimSpace(mapping.StandardCode), strings.TrimSpace(mapping.StandardVersion),
				strings.TrimSpace(mapping.ExternalCode), strings.TrimSpace(mapping.ExternalLabel), relation, status,
				strings.TrimSpace(mapping.SourceURI), strings.TrimSpace(mapping.Notes),
			)
			mappingCount++
			if mappingCount >= 500 {
				br := tx.SendBatch(ctx, mappingBatch)
				for k := 0; k < mappingBatch.Len(); k++ {
					if _, err := br.Exec(); err != nil {
						br.Close()
						return fmt.Errorf("failed to upsert external category mapping: %w", err)
					}
				}
				if err := br.Close(); err != nil {
					return fmt.Errorf("failed closing external mapping batch: %w", err)
				}
				mappingBatch = &pgx.Batch{}
				mappingCount = 0
			}
		}
	}
	if mappingBatch.Len() > 0 {
		br := tx.SendBatch(ctx, mappingBatch)
		for k := 0; k < mappingBatch.Len(); k++ {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return fmt.Errorf("failed to upsert final external category mapping: %w", err)
			}
		}
		if err := br.Close(); err != nil {
			return fmt.Errorf("failed closing final external mapping batch: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (r *MasterDataRepo) GetMasterDataStatus(ctx context.Context) (*models.MasterDataStatus, error) {
	status := &models.MasterDataStatus{
		SupportedLangs: []string{"en", "am", "om", "ti"},
		LastImportAt:   time.Now(),
	}

	var locCount, activeLocs int
	err := r.db.QueryRow(ctx, `SELECT count(*), count(CASE WHEN is_active THEN 1 END) FROM location_hierarchy;`).Scan(&locCount, &activeLocs)
	if err != nil {
		return nil, err
	}
	status.LocationsCount = locCount
	status.ActiveLocations = activeLocs

	var catCount, activeCats int
	err = r.db.QueryRow(ctx, `SELECT count(*), count(CASE WHEN is_active THEN 1 END) FROM category_hierarchy WHERE is_archived = false;`).Scan(&catCount, &activeCats)
	if err != nil {
		return nil, err
	}
	status.CategoriesCount = catCount
	status.ActiveCats = activeCats

	return status, nil
}

func (r *MasterDataRepo) LogMasterDataAudit(ctx context.Context, adminID int, action string, catID *int, oldVal, newVal interface{}, reason, ip string) error {
	var actorID *int
	if adminID > 0 {
		actorID = &adminID
	}
	var entID *int64
	if catID != nil {
		v := int64(*catID)
		entID = &v
	}
	return (BaseRepo{db: r.db}).WriteAudit(ctx, AuditEvent{
		Domain:      "taxonomy",
		Action:      action,
		ActorUserID: actorID,
		EntityType:  "category_hierarchy",
		EntityID:    entID,
		IPAddress:   ip,
		Details: map[string]interface{}{
			"old_values": oldVal,
			"new_values": newVal,
			"reason":     reason,
		},
	})
}
