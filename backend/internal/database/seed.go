package database

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/your-org/used-tools-marketplace/internal/models"
	"github.com/your-org/used-tools-marketplace/internal/repository"
	"github.com/your-org/used-tools-marketplace/internal/service"
)

const (
	expectedMasterCategoryCount = 20528
	expectedMasterLocationCount = 400
)

// LocateLoccatDataDir finds the location & category master data directory.
func LocateLoccatDataDir(custom string) string {
	if custom != "" {
		if info, err := os.Stat(custom); err == nil && info.IsDir() {
			return custom
		}
	}
	candidates := []string{
		"internal/database/loccatdata",
		"backend/internal/database/loccatdata",
		"../internal/database/loccatdata",
		"../../internal/database/loccatdata",
		"loccatdata",
	}
	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return "internal/database/loccatdata"
}

// CheckSeedStatus checks how many categories and locations currently exist in PostgreSQL.
func CheckSeedStatus(ctx context.Context, pool *pgxpool.Pool) (categoriesCount int, locationsCount int, isSeeded bool, err error) {
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM category_hierarchy`).Scan(&categoriesCount); err != nil {
		return 0, 0, false, fmt.Errorf("count category_hierarchy rows: %w", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM location_hierarchy`).Scan(&locationsCount); err != nil {
		return 0, 0, false, fmt.Errorf("count location_hierarchy rows: %w", err)
	}
	// These counts match the authoritative category manifest and location minimum.
	isSeeded = categoriesCount >= expectedMasterCategoryCount && locationsCount >= expectedMasterLocationCount
	return categoriesCount, locationsCount, isSeeded, nil
}

func loadAllLocations(baseDir string) ([]models.MasterLocationNode, error) {
	// New nested format: a single ET.json file containing the entire tree.
	// Falls back to the old multi-file walk if ET.json does not exist.
	nestedFile := filepath.Join(baseDir, "locations", "countries", "ET.json")
	if data, err := os.ReadFile(nestedFile); err == nil {
		return flattenLocationTree(data)
	}

	// Legacy fallback: walk the old multi-file directory structure
	locDir := filepath.Join(baseDir, "locations", "countries", "ET")
	var allNodes []models.MasterLocationNode
	seenIDs := make(map[int]bool)

	err := filepath.Walk(locDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || filepath.Ext(path) != ".json" {
			return nil
		}
		fname := filepath.Base(path)
		if fname == "manifest.json" || fname == "schema.json" || strings.HasSuffix(fname, "_backup.json") || strings.HasSuffix(fname, ".bak") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var list []models.MasterLocationNode
		if err := json.Unmarshal(data, &list); err == nil && len(list) > 0 {
			for _, item := range list {
				if item.ID > 0 && !seenIDs[item.ID] {
					seenIDs[item.ID] = true
					allNodes = append(allNodes, item)
				}
			}
			return nil
		}
		var single models.MasterLocationNode
		if err := json.Unmarshal(data, &single); err == nil && single.ID > 0 {
			if !seenIDs[single.ID] {
				seenIDs[single.ID] = true
				allNodes = append(allNodes, single)
			}
		}
		return nil
	})
	return allNodes, err
}

// nestedLocationNode is used for JSON unmarshalling of the new nested ET.json format.
// It carries Children and compact field names (geo instead of coordinates, order instead of display_order).
type nestedLocationNode struct {
	ID       int                      `json:"id"`
	Code     string                   `json:"code"`
	Slug     string                   `json:"slug"`
	Names    models.FourLanguageNames `json:"names"`
	Type     string                   `json:"type"`
	Order    int                      `json:"order,omitempty"`
	Geo      *nestedGeo               `json:"geo,omitempty"`
	Aliases  []string                 `json:"aliases,omitempty"`
	Children []nestedLocationNode     `json:"children,omitempty"`
}

type nestedGeo struct {
	Lat  float64   `json:"lat"`
	Lng  float64   `json:"lng"`
	BBox []float64 `json:"bbox,omitempty"` // [min_lat, max_lat, min_lng, max_lng]
}

// flattenLocationTree reads the nested ET.json tree and returns a flat []MasterLocationNode,
// injecting parent_id, path, level, and all default fields that are omitted in the compact format.
func flattenLocationTree(data []byte) ([]models.MasterLocationNode, error) {
	var root nestedLocationNode
	if err := json.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("parse location tree: %w", err)
	}
	var result []models.MasterLocationNode
	var walk func(n nestedLocationNode, parentID *int, parentCode *string, parentPath string, level int)
	walk = func(n nestedLocationNode, parentID *int, parentCode *string, parentPath string, level int) {
		node := models.MasterLocationNode{
			ID:                 n.ID,
			Code:               n.Code,
			Slug:               n.Slug,
			Names:              n.Names,
			Type:               n.Type,
			ParentID:           parentID,
			ParentCode:         parentCode,
			Level:              level,
			Path:               parentPath + fmt.Sprintf("%d/", n.ID),
			DisplayOrder:       n.Order,
			IsActive:           true,
			IsLeaf:             len(n.Children) == 0, // derived from tree structure
			IsDeprecated:       false,
			Aliases:            n.Aliases,
			Source:             "authoritative",
			VerificationStatus: "verified",
		}
		if n.Geo != nil {
			lat, lng := n.Geo.Lat, n.Geo.Lng
			node.Coordinates = &models.LocationCoordinates{
				Latitude:  &lat,
				Longitude: &lng,
			}
			if len(n.Geo.BBox) == 4 {
				minLat, maxLat, minLng, maxLng := n.Geo.BBox[0], n.Geo.BBox[1], n.Geo.BBox[2], n.Geo.BBox[3]
				node.Coordinates.BBox = &models.BBox{
					MinLat: &minLat,
					MaxLat: &maxLat,
					MinLng: &minLng,
					MaxLng: &maxLng,
				}
			}
		}
		if node.Aliases == nil {
			node.Aliases = []string{}
		}
		result = append(result, node)
		code := n.Code
		path := node.Path
		for _, child := range n.Children {
			walk(child, &node.ID, &code, path, level+1)
		}
	}
	walk(root, nil, nil, "/", 0)
	return result, nil
}

func getClassificationSystemDirs(baseDir string) ([]string, error) {
	sysBase := filepath.Join(baseDir, "categories", "classification-systems")
	entries, err := os.ReadDir(sysBase)
	if err != nil {
		return nil, err
	}
	var systems []string
	for _, e := range entries {
		if e.IsDir() {
			systems = append(systems, e.Name())
		}
	}
	if len(systems) == 0 {
		// Fallback: support both old SYS_* names and new full-word folder names
		return []string{
			"production", "service", "employment", "gig", "health", "tender", "property",
			"SYS_PROD", "SYS_SRV", "SYS_EMP", "SYS_GIG", "SYS_MED", "SYS_OPP", "SYS_PRM",
		}, nil
	}
	return systems, nil
}

func getSystemFamilyFiles(baseDir, sys string) ([]string, error) {
	famDir := filepath.Join(baseDir, "categories", "classification-systems", sys, "families")
	entries, err := os.ReadDir(famDir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if filepath.Ext(e.Name()) == ".json" && !strings.HasSuffix(e.Name(), "_backup.json") && !strings.HasSuffix(e.Name(), ".bak") {
			files = append(files, filepath.Join(famDir, e.Name()))
		}
	}
	return files, nil
}

// VerifyOrSeed verifies if the database has master data seeded. If missing, it auto-seeds and recovers from errors.
func VerifyOrSeed(ctx context.Context, pool *pgxpool.Pool, customDataDir string) error {
	catCount, locCount, isSeeded, err := CheckSeedStatus(ctx, pool)
	if err != nil {
		return fmt.Errorf("check master data seed status: %w", err)
	}
	if isSeeded {
		log.Printf("[HUNTIQ DB] ✓ Master data verified: %d categories, %d locations properly seeded.", catCount, locCount)
		return nil
	}

	dataDir := LocateLoccatDataDir(customDataDir)
	log.Printf("[HUNTIQ DB] ⚙ Master data missing or incomplete (%d categories, %d locations). Auto-seeding from %s...", catCount, locCount, dataDir)

	repo := repository.NewMasterDataRepo(pool)
	svc := service.NewMasterDataService(repo)

	// 1. Seed Locations if missing
	if locCount < expectedMasterLocationCount {
		locNodes, err := loadAllLocations(dataDir)
		if err != nil {
			return fmt.Errorf("load locations from %s: %w", dataDir, err)
		}
		req := models.MasterDataImportRequest{
			DatasetType:     "locations",
			Version:         "1.0.0",
			DryRun:          false,
			LocationRecords: locNodes,
		}
		for attempt := 1; attempt <= 3; attempt++ {
			res, err := svc.ImportLocations(ctx, req, 1, "127.0.0.1")
			if err == nil {
				log.Printf("[HUNTIQ DB]   ✓ Locations seeded: %d created, %d updated", res.Created, res.Updated)
				break
			}
			log.Printf("[HUNTIQ DB] Warning: location import attempt %d failed: %v", attempt, err)
			time.Sleep(time.Duration(attempt) * 500 * time.Millisecond)
		}
	}

	// 2. Seed Categories if missing
	if catCount < expectedMasterCategoryCount {
		systems, err := getClassificationSystemDirs(dataDir)
		if err != nil {
			return fmt.Errorf("list classification systems in %s: %w", dataDir, err)
		}
		var allCategories []models.MasterCategoryNode
		seenIDs := make(map[int]string)

		for _, sys := range systems {
			files, err := getSystemFamilyFiles(dataDir, sys)
			if err != nil {
				return fmt.Errorf("list category families for %s: %w", sys, err)
			}
			for _, fPath := range files {
				content, err := os.ReadFile(fPath)
				if err != nil {
					return fmt.Errorf("read category family %s: %w", fPath, err)
				}
				// Support both formats:
				// 1. Legacy flat array:  {"categories": [flat MasterCategoryNode list]}
				// 2. Nested tree (new):  {"classification_system":"SYS_X","categories":[{..., "children":[...]}]}
				//
				// The nested format omits parent_id, path, level, and classification_system_code
				// from each node — the loader derives them from tree position and the file header.
				nodes, err := flattenCategoryDoc(content, sys)
				if err != nil {
					return fmt.Errorf("load category family %s: %w", fPath, err)
				}
				for _, c := range nodes {
					if c.ID <= 0 {
						return fmt.Errorf("invalid category ID in %s (slug %q)", fPath, c.Slug)
					}
					if previousFile, exists := seenIDs[c.ID]; exists {
						return fmt.Errorf("duplicate category ID %d in %s and %s", c.ID, previousFile, fPath)
					}
					seenIDs[c.ID] = fPath
					allCategories = append(allCategories, c)
				}
			}
		}

		if len(allCategories) > 0 {
			// Sort globally by level ASC to guarantee parents exist before children
			sort.SliceStable(allCategories, func(i, j int) bool {
				return allCategories[i].Level < allCategories[j].Level
			})

			log.Printf("[HUNTIQ DB] Seeding %d canonical categories across all classification systems...", len(allCategories))
			req := models.MasterDataImportRequest{
				DatasetType:     "categories",
				Version:         "2.0.0",
				DryRun:          false,
				CategoryRecords: allCategories,
			}
			res, err := svc.ImportCategories(ctx, req, 1, "127.0.0.1")
			if err != nil {
				log.Printf("[HUNTIQ DB] Warning: category import error: %v", err)
			} else {
				log.Printf("[HUNTIQ DB]   ✓ Categories seeded: %d created, %d updated, %d errors", res.Created, res.Updated, res.Errors)
			}
		}
	}

	// Final verification
	catFinal, locFinal, isSeeded, err := CheckSeedStatus(ctx, pool)
	if err != nil {
		return fmt.Errorf("verify master data seed status: %w", err)
	}
	if !isSeeded {
		return fmt.Errorf("master data seed incomplete: %d/%d categories and %d/%d locations", catFinal, expectedMasterCategoryCount, locFinal, expectedMasterLocationCount)
	}
	log.Printf("[HUNTIQ DB] ✓ Master data seed verification complete: %d categories, %d locations active.", catFinal, locFinal)
	return nil
}

// AutoMigrateAndSeed is the unified startup routine that validates migrations, applies pending ones, and verifies seeds.
func AutoMigrateAndSeed(ctx context.Context, pool *pgxpool.Pool) error {
	if err := RunMigrations(ctx, pool, ""); err != nil {
		return fmt.Errorf("auto-migration error: %w", err)
	}
	if err := VerifyOrSeed(ctx, pool, ""); err != nil {
		return fmt.Errorf("auto-seed error: %w", err)
	}
	if err := SeedAdmins(ctx, pool); err != nil {
		return fmt.Errorf("seed-admins error: %w", err)
	}
	return nil
}

// ─── Nested-tree category loader ──────────────────────────────────────────────
//
// flattenCategoryDoc reads a family JSON file that uses the nested tree format
// (Option D) and returns a flat []MasterCategoryNode with all inherited fields
// populated: classification_system_code, parent_id, path, and level.
//
// It also accepts the legacy flat-array format for backward compatibility,
// filling in any missing inherited fields from the file header.
//
// File format expected:
//
//	{
//	  "classification_system": "SYS_SRV",   <- inherited by every node
//	  "categories": [                        <- root nodes only
//	    { "id":3161, "slug":"tourism", "names":{...}, "is_leaf":false,
//	      "children": [
//	        { "id":3162, "slug":"eco-adventure-tourism", "names":{...},
//	          "children": [ {"id":3163,...} ]
//	        }
//	      ]
//	    }
//	  ]
//	}

// nestedNode is used for JSON unmarshalling of the nested tree format.
// It carries Children which the flat MasterCategoryNode does not have.
type nestedNode struct {
	models.MasterCategoryNode
	IsActive *bool        `json:"is_active"`
	Children []nestedNode `json:"children,omitempty"`
}

func flattenCategoryDoc(data []byte, fallbackSysCode string) ([]models.MasterCategoryNode, error) {
	var doc struct {
		ClassificationSystem string       `json:"classification_system"`
		Categories           []nestedNode `json:"categories"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	if len(doc.Categories) == 0 {
		return nil, fmt.Errorf("no categories found")
	}

	sysCode := doc.ClassificationSystem
	if sysCode == "" {
		sysCode = fallbackSysCode
	}

	var result []models.MasterCategoryNode
	var walk func(nodes []nestedNode, parentID *int, parentPath string, level int)
	walk = func(nodes []nestedNode, parentID *int, parentPath string, level int) {
		for _, n := range nodes {
			c := n.MasterCategoryNode
			// Inject inherited fields — these are NOT stored in the JSON file
			c.ClassificationSystemCode = sysCode
			c.ParentID = parentID
			c.Level = level
			path := parentPath + fmt.Sprintf("%d/", c.ID)
			c.Path = path
			// is_leaf: not stored in JSON — derived from whether this node has active children
			c.IsLeaf = len(n.Children) == 0
			// is_archived implies is_active=false. Otherwise default to active only
			// when the source did not explicitly provide is_active.
			if c.IsArchived {
				c.IsActive = false
			} else if n.IsActive != nil {
				c.IsActive = *n.IsActive
			} else {
				c.IsActive = true
			}
			if len(c.ReviewReasons) > 0 {
				c.NeedsReview = true
			}
			result = append(result, c)
			if len(n.Children) > 0 {
				walk(n.Children, &c.ID, path, level+1)
			}
		}
	}
	walk(doc.Categories, nil, "/", 0)
	return result, nil
}
