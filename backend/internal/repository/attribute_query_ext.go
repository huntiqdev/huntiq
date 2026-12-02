package repository

import (
	"context"
	"encoding/json"

	"github.com/your-org/used-tools-marketplace/internal/models"
)

// GetAttributesBySlugs loads localized attribute definitions ordered specifically by the caller's slug list.
func (r *AttributeRepo) GetAttributesBySlugs(ctx context.Context, slugs []string) ([]models.ApplicableAttribute, error) {
	if len(slugs) == 0 {
		return nil, nil
	}
	const q = `
		SELECT id,
		       name_en,
		       COALESCE(name_am, ''),
		       COALESCE(name_om, ''),
		       COALESCE(name_ti, ''),
		       slug,
		       data_type,
		       COALESCE(validation_rules, '{}'::jsonb),
		       COALESCE(unit, ''),
		       is_filterable,
		       is_searchable
		FROM attribute_definitions
		WHERE slug = ANY($1::text[])`

	rows, err := r.db.Query(ctx, q, slugs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	bySlug := make(map[string]models.ApplicableAttribute, len(slugs))
	for rows.Next() {
		var a models.ApplicableAttribute
		var rulesBytes []byte
		if err := rows.Scan(
			&a.AttributeID,
			&a.NameEn,
			&a.NameAm,
			&a.NameOm,
			&a.NameTi,
			&a.Slug,
			&a.DataType,
			&rulesBytes,
			&a.Unit,
			&a.IsFilterable,
			&a.IsSearchable,
		); err != nil {
			return nil, err
		}
		if len(rulesBytes) > 0 {
			_ = json.Unmarshal(rulesBytes, &a.ValidationRules)
		}
		bySlug[a.Slug] = a
	}

	out := make([]models.ApplicableAttribute, 0, len(slugs))
	for idx, slug := range slugs {
		if item, ok := bySlug[slug]; ok {
			item.DisplayOrder = idx + 1
			out = append(out, item)
		}
	}
	return out, rows.Err()
}
