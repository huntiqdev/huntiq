package repository_test

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	databasepkg "github.com/your-org/used-tools-marketplace/internal/database"
	"github.com/your-org/used-tools-marketplace/internal/models"
	repositorypkg "github.com/your-org/used-tools-marketplace/internal/repository"
)

func TestCreateAdminProvisioningRollsBackOnPermissionWriteFailure(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	phone := testPhone()
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE phone=$1 AND role='admin'`, phone) })
	installPermissionFailureTrigger(t, pool, "INSERT")

	repo := repositorypkg.NewAdminRepo(pool)
	_, err := repo.CreateAdmin(ctx, "Failure Test", phone, testEmail(), "hash", models.RoleOperationsAdmin,
		"national", "ALL", nil, models.DefaultAdminPermissions, nil, nil)
	if err == nil {
		t.Fatal("CreateAdmin() succeeded despite a forced permission write failure")
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE phone=$1 AND role='admin'`, phone).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("partially provisioned admin rows = %d, want 0", count)
	}
}

func TestAdminRoleAndPermissionProvisioningRollsBackTogether(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	ownerID := insertTestAdmin(t, pool, models.RolePlatformOwner)
	adminID := insertTestAdmin(t, pool, models.RoleOperationsAdmin)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=ANY($1::int[])`, []int{ownerID, adminID}) })
	installPermissionFailureTrigger(t, pool, "INSERT OR UPDATE")

	err := repositorypkg.NewAdminRepo(pool).UpdateAdminRole(ctx, adminID, "security_admin", []string{"logs"}, ownerID)
	if err == nil {
		t.Fatal("UpdateAdminRole() succeeded despite a forced permission write failure")
	}
	var role string
	if err := pool.QueryRow(ctx, `SELECT admin_role::text FROM users WHERE id=$1`, adminID).Scan(&role); err != nil {
		t.Fatal(err)
	}
	if role != models.RoleOperationsAdmin {
		t.Fatalf("admin role after rollback = %q, want %q", role, models.RoleOperationsAdmin)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE domain='admin' AND action='ADMIN_ROLE_UPDATED' AND target_user_id=$1`, adminID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 0 {
		t.Fatalf("role audit rows after rollback = %d, want 0", auditCount)
	}
}

func TestSetAdminPermissionsRollsBackPermissionRowsAndAudit(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	ownerID := insertTestAdmin(t, pool, models.RolePlatformOwner)
	adminID := insertTestAdmin(t, pool, models.RoleOperationsAdmin)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=ANY($1::int[])`, []int{ownerID, adminID}) })
	installPermissionFailureTrigger(t, pool, "INSERT OR UPDATE")
	err := repositorypkg.NewAdminRepo(pool).SetAdminPermissions(ctx, adminID, ownerID, []string{"products"})
	if err == nil {
		t.Fatal("SetAdminPermissions() succeeded despite a forced permission write failure")
	}
	var permissionCount, auditCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM admin_permissions WHERE admin_id=$1`, adminID).Scan(&permissionCount); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs WHERE domain='admin' AND action='ADMIN_PERMISSIONS_UPDATED' AND target_user_id=$1`, adminID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if permissionCount != 0 || auditCount != 0 {
		t.Fatalf("permission rows=%d and permission audit rows=%d after rollback; want both zero", permissionCount, auditCount)
	}
}

func TestAdminPermissionIdentityRejectsOrphanAdminIDs(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	_, err := pool.Exec(ctx, `INSERT INTO admin_permissions (admin_id, permission, enabled) VALUES (-2147483647, 'products', true)`)
	if err == nil {
		t.Fatal("admin_permissions accepted an identity without a users.id row")
	}
}

func TestConcurrentAdminProvisioningKeepsOneAccount(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	phone := testPhone()
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE phone=$1 AND role='admin'`, phone) })
	repo := repositorypkg.NewAdminRepo(pool)
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := repo.CreateAdmin(ctx, "Concurrent Test", phone, testEmail(), "hash", models.RoleOperationsAdmin,
				"national", "ALL", nil, models.DefaultAdminPermissions, nil, nil)
			results <- err
		}()
	}
	wg.Wait()
	close(results)
	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
		}
	}
	if succeeded != 1 {
		t.Fatalf("successful concurrent provisions = %d, want exactly 1", succeeded)
	}
	var count int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE phone=$1 AND role='admin'`, phone).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("admin accounts with duplicate phone = %d, want 1", count)
	}
}

func TestConcurrentUpgradeApprovalHasOneWinner(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	adminID := insertTestAdmin(t, pool, models.RoleOperationsAdmin)
	sellerID := insertTestUser(t, pool, "seller", "")
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=ANY($1::int[])`, []int{adminID, sellerID}) })
	var requestID int
	if err := pool.QueryRow(ctx, `
		INSERT INTO upgrade_requests (user_id, role, requested_tier, amount, status)
		VALUES ($1, 'seller', 'gold', 10, 'pending') RETURNING id`, sellerID).Scan(&requestID); err != nil {
		t.Fatal(err)
	}
	repo := repositorypkg.NewAdminRepo(pool)
	results := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results <- repo.ApproveUpgradeRequest(ctx, requestID, adminID)
		}()
	}
	wg.Wait()
	close(results)
	succeeded := 0
	for err := range results {
		if err == nil {
			succeeded++
		}
	}
	if succeeded != 1 {
		t.Fatalf("successful concurrent approvals = %d, want exactly 1", succeeded)
	}
	var status string
	if err := pool.QueryRow(ctx, `SELECT status FROM upgrade_requests WHERE id=$1`, requestID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "approved" {
		t.Fatalf("upgrade request status = %q, want approved", status)
	}
}

func TestAdminLocationAssignmentsExpireAndRevoke(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	ownerID := insertTestAdmin(t, pool, models.RolePlatformOwner)
	targetID := insertTestAdmin(t, pool, models.RoleOperationsAdmin)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=ANY($1::int[])`, []int{ownerID, targetID}) })

	slug := "test-city-" + strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	var locationID int
	if err := pool.QueryRow(ctx, `INSERT INTO location_hierarchy (location_type,name_en,slug,level,is_active,is_deprecated) VALUES ('city','Integration Test City',$1,0,true,false) RETURNING id`, slug).Scan(&locationID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE location_hierarchy SET path='/' || id::text || '/' WHERE id=$1`, locationID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM admin_location_assignments WHERE location_id=$1`, locationID)
		_, _ = pool.Exec(ctx, `DELETE FROM location_hierarchy WHERE id=$1`, locationID)
	})

	validUntil := time.Now().Add(time.Hour)
	repo := repositorypkg.NewAdminRepo(pool)
	if err := repo.UpdateAdminLocationScope(ctx, targetID, ownerID, "regional", "ALL", []int{locationID}, &validUntil, false); err != nil {
		t.Fatal(err)
	}
	scope, err := repo.GetAdminScope(ctx, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if !scope.HasGrant(time.Now()) || len(scope.LocationIDs) != 1 || scope.LocationIDs[0] != locationID {
		t.Fatalf("active location grant not resolved: %+v", scope)
	}
	if _, err := pool.Exec(ctx, `UPDATE admin_location_assignments SET valid_from=NOW()-INTERVAL '2 seconds', valid_until=NOW()-INTERVAL '1 second' WHERE admin_id=$1 AND location_id=$2 AND revoked_at IS NULL`, targetID, locationID); err != nil {
		t.Fatal(err)
	}
	scope, err = repo.GetAdminScope(ctx, targetID)
	if err != nil {
		t.Fatal(err)
	}
	if scope.HasGrant(time.Now()) {
		t.Fatal("expired location grant must fail closed")
	}
	if err := repo.UpdateAdminLocationScope(ctx, targetID, ownerID, "", "", nil, nil, true); err != nil {
		t.Fatal(err)
	}
	var revokedCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM admin_location_assignments WHERE admin_id=$1 AND location_id=$2 AND revoked_at IS NOT NULL`, targetID, locationID).Scan(&revokedCount); err != nil {
		t.Fatal(err)
	}
	if revokedCount != 1 {
		t.Fatalf("revoked assignment history rows = %d, want 1", revokedCount)
	}
}

func TestScopedProductQueryRestrictsSingleAndMultipleCities(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	ownerID := insertTestAdmin(t, pool, models.RolePlatformOwner)
	targetID := insertTestAdmin(t, pool, models.RoleOperationsAdmin)
	sellerIDs := []int{
		insertTestUser(t, pool, "seller", ""),
		insertTestUser(t, pool, "seller", ""),
		insertTestUser(t, pool, "seller", ""),
	}
	key := strings.ReplaceAll(uuid.NewString(), "-", "")[:12]
	var oromiaID, amharaID int
	if err := pool.QueryRow(ctx, `INSERT INTO location_hierarchy (location_type,name_en,slug,level,is_active,is_deprecated) VALUES ('region','Oromia',$1,0,true,false) RETURNING id`, "test-oromia-"+key).Scan(&oromiaID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO location_hierarchy (location_type,name_en,slug,level,is_active,is_deprecated) VALUES ('region','Amhara',$1,0,true,false) RETURNING id`, "test-amhara-"+key).Scan(&amharaID); err != nil {
		t.Fatal(err)
	}
	insertCity := func(name, slug string, parentID int) int {
		t.Helper()
		var id int
		if err := pool.QueryRow(ctx, `INSERT INTO location_hierarchy (parent_id,location_type,name_en,slug,level,is_active,is_deprecated) VALUES ($1,'city',$2,$3,1,true,false) RETURNING id`, parentID, name, slug).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	cityOne := insertCity("Scope City One", "scope-city-one-"+key, oromiaID)
	cityTwo := insertCity("Scope City Two", "scope-city-two-"+key, oromiaID)
	outsideCity := insertCity("Outside Scope City", "outside-city-"+key, amharaID)
	setLocationPath := func(id, parentID int) {
		t.Helper()
		if _, err := pool.Exec(ctx, `UPDATE location_hierarchy SET path='/' || $2::integer::text || '/' || $1::integer::text || '/' WHERE id=$1::integer`, id, parentID); err != nil {
			t.Fatal(err)
		}
	}
	for _, city := range []int{cityOne, cityTwo} {
		setLocationPath(city, oromiaID)
	}
	setLocationPath(outsideCity, amharaID)
	var productIDs []int
	for i, locationID := range []int{cityOne, cityTwo, outsideCity} {
		var productID int
		if err := pool.QueryRow(ctx, `INSERT INTO products (seller_id,title,price,status,location_hierarchy_id) VALUES ($1,$2,100,'pending',$3) RETURNING id`, sellerIDs[i], "Scope Test Listing "+key, locationID).Scan(&productID); err != nil {
			t.Fatal(err)
		}
		productIDs = append(productIDs, productID)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM products WHERE id=ANY($1::int[])`, productIDs)
		_, _ = pool.Exec(ctx, `DELETE FROM admin_location_assignments WHERE admin_id=$1`, targetID)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=ANY($1::int[])`, append([]int{ownerID, targetID}, sellerIDs...))
		_, _ = pool.Exec(ctx, `DELETE FROM location_hierarchy WHERE id=ANY($1::int[])`, []int{cityOne, cityTwo, outsideCity})
		_, _ = pool.Exec(ctx, `DELETE FROM location_hierarchy WHERE id=ANY($1::int[])`, []int{oromiaID, amharaID})
	})

	repo := repositorypkg.NewAdminRepo(pool)
	if err := repo.UpdateAdminLocationScope(ctx, targetID, ownerID, "regional", "ALL", []int{cityOne}, nil, false); err != nil {
		t.Fatal(err)
	}
	scope, err := repo.GetAdminScope(ctx, targetID)
	if err != nil {
		t.Fatal(err)
	}
	products, total, err := repo.ListAllProductsPagedScoped(ctx, 1, 50, scope)
	if err != nil {
		t.Fatal(err)
	}
	if total != 1 || len(products) != 1 || products[0].ID != productIDs[0] {
		t.Fatalf("single-city query returned ids=%v total=%d; want only %d", productIDsOf(products), total, productIDs[0])
	}

	if err := repo.UpdateAdminLocationScope(ctx, targetID, ownerID, "regional", "ALL", []int{cityOne, cityTwo}, nil, false); err != nil {
		t.Fatal(err)
	}
	scope, err = repo.GetAdminScope(ctx, targetID)
	if err != nil {
		t.Fatal(err)
	}
	products, total, err = repo.ListAllProductsPagedScoped(ctx, 1, 50, scope)
	if err != nil {
		t.Fatal(err)
	}
	if total != 2 || len(products) != 2 || products[0].ID == productIDs[2] || products[1].ID == productIDs[2] {
		t.Fatalf("multiple-city query returned ids=%v total=%d; outside city product %d must be excluded", productIDsOf(products), total, productIDs[2])
	}
}

func productIDsOf(products []models.Product) []int {
	ids := make([]int, len(products))
	for i, product := range products {
		ids[i] = product.ID
	}
	return ids
}

func TestDeleteAdminKeepsAuditHistoryInTheDeletionTransaction(t *testing.T) {
	pool := isolatedTestPool(t)
	ctx := context.Background()
	ownerID := insertTestAdmin(t, pool, models.RolePlatformOwner)
	targetID := insertTestAdmin(t, pool, models.RoleOperationsAdmin)
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, ownerID) })

	if err := repositorypkg.NewAdminRepo(pool).DeleteAdmin(ctx, targetID, ownerID); err != nil {
		t.Fatalf("DeleteAdmin() error = %v", err)
	}
	var remaining int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE id=$1`, targetID).Scan(&remaining); err != nil {
		t.Fatal(err)
	}
	if remaining != 0 {
		t.Fatalf("deleted admin rows = %d, want 0", remaining)
	}
	var auditCount int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM audit_logs
		WHERE domain='admin' AND action='ADMIN_DELETED'
		  AND actor_user_id=$1 AND entity_type='admin' AND entity_id=$2
		  AND details->>'deleted_admin_id'=$2::text`, ownerID, targetID).Scan(&auditCount); err != nil {
		t.Fatal(err)
	}
	if auditCount != 1 {
		t.Fatalf("deletion audit rows = %d, want 1", auditCount)
	}
}

func isolatedTestPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set; PostgreSQL integration tests were not run")
	}
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatalf("connect to isolated PostgreSQL test database: %v", err)
	}
	t.Cleanup(pool.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping isolated PostgreSQL test database: %v", err)
	}
	var databaseName string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&databaseName); err != nil {
		t.Fatal(err)
	}
	if databaseName != "huntiq_security_test" {
		t.Fatalf("refusing integration tests against database %q; use the isolated huntiq_security_test database", databaseName)
	}
	migrationsDir := "../database/migrations"
	if err := databasepkg.RunMigrations(ctx, pool, migrationsDir); err != nil {
		t.Fatalf("apply migrations to isolated test database: %v", err)
	}
	return pool
}

func installPermissionFailureTrigger(t *testing.T, pool *pgxpool.Pool, events string) {
	t.Helper()
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `DROP TRIGGER IF EXISTS huntiq_test_fail_permission_write ON admin_permissions`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `DROP FUNCTION IF EXISTS huntiq_test_fail_permission_write()`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `CREATE FUNCTION huntiq_test_fail_permission_write() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'forced admin permission write failure'; END $$`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf(`CREATE TRIGGER huntiq_test_fail_permission_write BEFORE %s ON admin_permissions FOR EACH ROW EXECUTE FUNCTION huntiq_test_fail_permission_write()`, events)); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS huntiq_test_fail_permission_write ON admin_permissions`)
		_, _ = pool.Exec(context.Background(), `DROP FUNCTION IF EXISTS huntiq_test_fail_permission_write()`)
	})
}

func insertTestAdmin(t *testing.T, pool *pgxpool.Pool, role string) int {
	t.Helper()
	return insertTestUserWithAdminRole(t, pool, "admin", role)
}

func insertTestUser(t *testing.T, pool *pgxpool.Pool, role, adminRole string) int {
	t.Helper()
	return insertTestUserWithAdminRole(t, pool, role, adminRole)
}

func insertTestUserWithAdminRole(t *testing.T, pool *pgxpool.Pool, role, adminRole string) int {
	t.Helper()
	ctx := context.Background()
	key := strings.ReplaceAll(uuid.NewString(), "-", "")
	var adminRoleArg interface{}
	if adminRole != "" {
		adminRoleArg = adminRole
	}
	var id int
	err := pool.QueryRow(ctx, `
		INSERT INTO users (name, phone, email, password_hash, role, admin_role, referral_code, scope_type, scope_region, scope_assigned_at)
		VALUES ('Integration Test', $1, $2, 'test-hash', $3::varchar, $4::admin_role, $5, 'national', 'ALL', CASE WHEN $3::varchar = 'admin' THEN NOW() ELSE NULL END)
		RETURNING id`, "+2519"+key[:9], key[:12]+"@example.invalid", role, adminRoleArg, "T"+key[:10]).Scan(&id)
	if err != nil {
		t.Fatalf("insert integration test user: %v", err)
	}
	return id
}

func testPhone() string { return "+2519" + strings.ReplaceAll(uuid.NewString(), "-", "")[:9] }

func testEmail() string {
	return strings.ReplaceAll(uuid.NewString(), "-", "")[:12] + "@example.invalid"
}
