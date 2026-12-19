package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

func (r *AdminRepo) ListAdmins(ctx context.Context) ([]models.User, error) {
	rows, err := //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
		r.db.Query(ctx, `
		SELECT id, name, phone, COALESCE(email,''), COALESCE(admin_role::text,'normal') AS admin_role,
		       is_active, created_at, updated_at,
		       COALESCE(scope_type, 'national') AS scope_type,
		       COALESCE(scope_region, 'ALL') AS scope_region,
		       scope_valid_until, scope_revoked_at, parent_admin_id
		FROM users WHERE role='admin'
		ORDER BY created_at ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Phone, &u.Email, &u.AdminRole,
			&u.IsActive, &u.CreatedAt, &u.UpdatedAt,
			&u.ScopeType, &u.ScopeRegion, &u.ScopeValidUntil, &u.ScopeRevokedAt, &u.ParentAdminID); err != nil {
			return nil, err
		}
		u.Role = "admin"
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Load permissions for each normal admin (filtered to valid keys only)
	validPerms := map[string]bool{}
	for _, p := range models.AllAdminPermissions {
		validPerms[p] = true
	}
	for i, u := range users {
		if u.AdminRole != "platform_owner" && u.AdminRole != "super" {
			raw, err := r.GetAdminPermissions(ctx, u.ID)
			if err != nil {
				return nil, fmt.Errorf("load permissions for administrator %d: %w", u.ID, err)
			}
			filtered := make([]string, 0, len(raw))
			for _, p := range raw {
				if validPerms[p] {
					filtered = append(filtered, p)
				}
			}
			users[i].Permissions = filtered
		}
	}
	return users, nil
}

// CreateAdmin provisions an administrator account, its baseline permission set,
// and its creation audit event inside one transaction. Any failure rolls the
// account back completely — partially provisioned admins cannot exist.
func (r *AdminRepo) CreateAdmin(ctx context.Context, name, phone, email, passwordHash, adminRole, scopeType, scopeRegion string, parentAdminID *int, permissions []string, locationIDs []int, scopeValidUntil *time.Time) (int, error) {
	scopeType = strings.ToLower(strings.TrimSpace(scopeType))
	if scopeType == "" {
		scopeType = "national"
	}
	if scopeRegion == "" {
		scopeRegion = "ALL"
	}
	scopeRegion = models.NormalizeRegionName(scopeRegion)
	if scopeType == "national" {
		if len(locationIDs) > 0 {
			return 0, errors.New("national scope cannot include location assignments")
		}
		scopeRegion = "ALL"
	} else if scopeType == "regional" {
		if len(locationIDs) > 0 {
			scopeRegion = "ALL"
		} else if !models.IsCanonicalRegion(scopeRegion, false) {
			return 0, errors.New("regional scope requires a valid region or one or more location assignments")
		}
	} else {
		return 0, errors.New("scope_type must be national or regional")
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	uniqueLocationIDs := make([]int, 0, len(locationIDs))
	seenLocationIDs := make(map[int]bool, len(locationIDs))
	for _, locationID := range locationIDs {
		if locationID <= 0 {
			return 0, errors.New("location ids must be positive")
		}
		if !seenLocationIDs[locationID] {
			seenLocationIDs[locationID] = true
			uniqueLocationIDs = append(uniqueLocationIDs, locationID)
		}
	}
	if len(uniqueLocationIDs) > 0 {
		var validCount int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM location_hierarchy WHERE id=ANY($1::int[]) AND COALESCE(is_active,true) AND NOT COALESCE(is_deprecated,false)`, uniqueLocationIDs).Scan(&validCount); err != nil {
			return 0, err
		}
		if validCount != len(uniqueLocationIDs) {
			return 0, errors.New("one or more location ids are missing, inactive, or deprecated")
		}
	}

	var emailVal interface{}
	if email != "" {
		emailVal = email
	}
	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO users (name, phone, email, password_hash, role, admin_role, is_active,
		                   scope_type, scope_region, scope_valid_until, scope_assigned_at, scope_assigned_by, parent_admin_id, referral_code)
		VALUES ($1, $2, $3, $4, 'admin', $5::admin_role, true, $6, $7, $8, NOW(), $9, $9,
		  'REF' || translate(upper(substring(md5(random()::text || $10::text), 1, 8)), 'IO01', 'ABCD')
		)
		RETURNING id`,
		name, phone, emailVal, passwordHash, adminRole, scopeType, scopeRegion, scopeValidUntil, parentAdminID, phone).Scan(&id)
	if err != nil {
		return 0, err
	}
	if err := setAdminPermissionsTx(ctx, tx, id, permissions); err != nil {
		return 0, err
	}
	for _, locationID := range uniqueLocationIDs {
		if _, err := tx.Exec(ctx, `INSERT INTO admin_location_assignments (admin_id, location_id, granted_by, valid_until) VALUES ($1,$2,$3,$4)`, id, locationID, parentAdminID, scopeValidUntil); err != nil {
			return 0, fmt.Errorf("assign initial location scope %d: %w", locationID, err)
		}
	}
	var actor *int
	if parentAdminID != nil {
		actor = parentAdminID
	}
	target := id
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "admin",
		Action:       "ADMIN_CREATED",
		ActorUserID:  actor,
		TargetUserID: &target,
		Details: map[string]interface{}{
			"admin_role":   adminRole,
			"scope_type":   scopeType,
			"scope_region": scopeRegion,
			"location_ids": uniqueLocationIDs,
			"permissions":  permissions,
			"email":        email,
		},
	}); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return id, nil
}

// setAdminPermissionsTx replaces the admin's full permission matrix with the
// granted set inside an active transaction using a single set-based statement.
func setAdminPermissionsTx(ctx context.Context, tx pgx.Tx, adminID int, granted []string) error {
	grantedSet := map[string]bool{}
	for _, p := range granted {
		grantedSet[p] = true
	}
	perms := make([]string, 0, len(models.AllAdminPermissions))
	enabled := make([]bool, 0, len(models.AllAdminPermissions))
	for _, p := range models.AllAdminPermissions {
		perms = append(perms, p)
		enabled = append(enabled, grantedSet[p])
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO admin_permissions (admin_id, permission, enabled, updated_at)
		SELECT $1, p, e, NOW()
		FROM unnest($2::text[], $3::bool[]) AS t(p, e)
		ON CONFLICT (admin_id, permission) DO UPDATE
		  SET enabled = EXCLUDED.enabled, updated_at = NOW()`,
		adminID, perms, enabled)
	return err
}

func requirePlatformOwnerActorTx(ctx context.Context, tx pgx.Tx, actorID int) error {
	if actorID <= 0 {
		return errors.New("an authenticated platform owner is required")
	}
	var role string
	err := tx.QueryRow(ctx, `
		SELECT COALESCE(admin_role::text, '')
		FROM users
		WHERE id=$1 AND role='admin' AND is_active=true
		FOR SHARE`, actorID).Scan(&role)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("active assigning administrator not found")
		}
		return err
	}
	if role != models.RolePlatformOwner && role != models.LegacyRoleSuper {
		return errors.New("only a platform owner can change administrator governance")
	}
	return nil
}

// UpdateAdminRole changes the enterprise role and atomically resets its domain
// baseline permissions plus the audit event in one transaction.
func (r *AdminRepo) UpdateAdminRole(ctx context.Context, adminID int, adminRole string, baselinePermissions []string, actorID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(0x48554e540001)); err != nil {
		return fmt.Errorf("lock administrator role governance: %w", err)
	}
	if err := requirePlatformOwnerActorTx(ctx, tx, actorID); err != nil {
		return err
	}
	if actorID == adminID {
		return errors.New("administrators cannot change their own role")
	}
	var currentRole string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(admin_role::text, '') FROM users WHERE id=$1 AND role='admin' FOR UPDATE`, adminID).Scan(&currentRole); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("admin with id %d not found", adminID)
		}
		return err
	}
	if (currentRole == "super" || currentRole == "platform_owner") && adminRole != "super" && adminRole != "platform_owner" {
		var owners int
		if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role='admin' AND admin_role IN ('super', 'platform_owner')`).Scan(&owners); err != nil {
			return err
		}
		if owners <= 1 {
			return fmt.Errorf("cannot demote the last Platform Owner")
		}
	}

	tag, err := tx.Exec(ctx, `
		UPDATE users SET admin_role=$1::admin_role, updated_at=NOW()
		WHERE id=$2 AND role='admin'`,
		adminRole, adminID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("admin with id %d not found", adminID)
	}
	if err := setAdminPermissionsTx(ctx, tx, adminID, baselinePermissions); err != nil {
		return err
	}
	target := adminID
	actor := actorID
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "admin",
		Action:       "ADMIN_ROLE_UPDATED",
		ActorUserID:  &actor,
		TargetUserID: &target,
		Details:      map[string]interface{}{"admin_role": adminRole},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AdminRepo) DeleteAdmin(ctx context.Context, adminID, actorID int) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(0x48554e540001)); err != nil {
		return fmt.Errorf("lock administrator governance: %w", err)
	}
	if err := requirePlatformOwnerActorTx(ctx, tx, actorID); err != nil {
		return err
	}
	if adminID == actorID {
		return errors.New("administrators cannot delete themselves")
	}
	var adminRole string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(admin_role::text, '') FROM users WHERE id=$1 AND role='admin' FOR UPDATE`, adminID).Scan(&adminRole); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("admin with id %d not found", adminID)
		}
		return err
	}
	if adminRole == models.RolePlatformOwner || adminRole == models.LegacyRoleSuper {
		return errors.New("Platform Owner accounts cannot be deleted via the API")
	}
	actor := actorID
	target := adminID
	targetEntity := int64(adminID)
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "admin",
		Action:       "ADMIN_DELETED",
		ActorUserID:  &actor,
		TargetUserID: &target,
		EntityType:   "admin",
		EntityID:     &targetEntity,
		Details:      map[string]interface{}{"deleted_admin_id": adminID},
	}); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM users WHERE id=$1 AND role='admin'`, adminID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AdminRepo) CountSuperAdmins(ctx context.Context) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE role='admin' AND (admin_role='super' OR admin_role='platform_owner')`).Scan(&count) //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	return count, err
}

func (r *AdminRepo) IsAdminSuper(ctx context.Context, adminID int) (bool, error) {
	var adminRole string
	err := r.db.QueryRow(ctx, `SELECT COALESCE(admin_role::text,'') FROM users WHERE id=$1 AND role='admin'`, adminID).Scan(&adminRole) //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	return adminRole == "super" || adminRole == "platform_owner", nil
}

// ── Granular Permissions ──────────────────────────────────────────────────────

func (r *AdminRepo) GetAdminPermissions(ctx context.Context, adminID int) ([]string, error) {
	rows, err := //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
		r.db.Query(ctx, `
		SELECT permission FROM admin_permissions
		WHERE admin_id=$1 AND enabled=TRUE
		ORDER BY permission`, adminID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var perms []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, err
		}
		perms = append(perms, p)
	}
	return perms, rows.Err()
}

// GetEffectiveAdminPermissions combines role defaults with explicit database
// grants and revocations. Explicit rows always override the role baseline.
func (r *AdminRepo) GetEffectiveAdminPermissions(ctx context.Context, adminID int) ([]string, error) {
	var adminRole string
	if err := r.db.QueryRow(ctx, `SELECT COALESCE(admin_role::text, '') FROM users WHERE id=$1 AND role='admin'`, adminID).Scan(&adminRole); err != nil {
		return nil, err
	}
	rows, err := r.db.Query(ctx, `SELECT permission, enabled FROM admin_permissions WHERE admin_id=$1`, adminID)
	if err != nil {
		return nil, err
	}
	overrides := make(map[string]bool)
	for rows.Next() {
		var permission string
		var enabled bool
		if err := rows.Scan(&permission, &enabled); err != nil {
			rows.Close()
			return nil, err
		}
		overrides[permission] = enabled
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	baseline := models.RoleDomainPermissions[adminRole]
	if adminRole == models.LegacyRoleSuper {
		baseline = models.RoleDomainPermissions[models.RolePlatformOwner]
	}
	candidates := make(map[string]struct{}, len(models.AllAdminPermissions)+len(baseline))
	for _, permission := range models.AllAdminPermissions {
		candidates[permission] = struct{}{}
	}
	for permission := range baseline {
		candidates[permission] = struct{}{}
	}

	permissions := make([]string, 0, len(candidates))
	for permission := range candidates {
		if enabled, hasOverride := overrides[permission]; hasOverride {
			if enabled {
				permissions = append(permissions, permission)
			}
			continue
		}
		if baseline[permission] {
			permissions = append(permissions, permission)
		}
	}
	sort.Strings(permissions)
	return permissions, nil
}

// SetAdminPermissions replaces all permissions for an admin inside a single
// transaction (set-based upsert) so concurrent updates cannot interleave into
// a partial permission matrix.
func (r *AdminRepo) SetAdminPermissions(ctx context.Context, adminID, actorID int, permissions []string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, int64(0x48554e540001)); err != nil {
		return fmt.Errorf("lock administrator permission governance: %w", err)
	}
	if err := requirePlatformOwnerActorTx(ctx, tx, actorID); err != nil {
		return err
	}
	if actorID == adminID {
		return errors.New("administrators cannot change their own permissions")
	}
	var adminRole string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(admin_role::text, '') FROM users WHERE id=$1 AND role='admin' FOR UPDATE`, adminID).Scan(&adminRole); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("admin with id %d not found", adminID)
		}
		return err
	}
	if err := setAdminPermissionsTx(ctx, tx, adminID, permissions); err != nil {
		return err
	}
	target := adminID
	actor := actorID
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "admin",
		Action:       "ADMIN_PERMISSIONS_UPDATED",
		ActorUserID:  &actor,
		TargetUserID: &target,
		Details:      map[string]interface{}{"permissions": permissions},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AdminRepo) HasPermission(ctx context.Context, adminID int, permission string) (bool, error) {
	// 1. Explicit database override in admin_permissions is authoritative (enabled or explicitly revoked)
	var enabled bool
	err := r.db.QueryRow(ctx, `
		SELECT enabled FROM admin_permissions
		WHERE admin_id=$1 AND permission=$2`, adminID, permission).Scan(&enabled)
	if err == nil {
		return enabled, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}

	// 2. If no explicit row exists, check user's role from database
	var adminRole *string
	err = r.db.QueryRow(ctx, `SELECT admin_role FROM users WHERE id=$1 AND role='admin'`, adminID).Scan(&adminRole)
	if err != nil || adminRole == nil {
		return false, nil
	}
	// 3. Fall back to role domain baseline
	role := *adminRole
	if role == models.LegacyRoleSuper {
		role = models.RolePlatformOwner
	}
	if domainPerms, ok := models.RoleDomainPermissions[role]; ok && domainPerms[permission] {
		return true, nil
	}

	return false, nil
}

// ── Admin Activity Logs ───────────────────────────────────────────────────────

func (r *AdminRepo) InsertAdminLog(ctx context.Context, l models.AdminLog) error {
	var entType string
	var entID *int64
	if l.ProductID != nil {
		entType = "product"
		v := int64(*l.ProductID)
		entID = &v
	}
	return (BaseRepo{db: r.db}).WriteAudit(ctx, AuditEvent{
		Domain:       "admin",
		Action:       l.Action,
		ActorUserID:  &l.AdminID,
		TargetUserID: l.TargetUserID,
		EntityType:   entType,
		EntityID:     entID,
		IPAddress:    l.IPAddress,
		Details: map[string]interface{}{
			"notes":      l.Notes,
			"details":    l.Details,
			"product_id": l.ProductID,
		},
	})
}

// validAdminLogActions is the allowlist of action values accepted in log filters.
var validAdminLogActions = map[string]bool{
	"approve": true, "reject": true, "delete": true, "activate": true, "deactivate": true,
	"tier_change": true, "warn": true, "ban": true, "verify_fee": true, "reject_fee": true,
	"repair_missing_email": true, "create": true, "update": true,
}

func (r *AdminRepo) ListAdminLogs(ctx context.Context, f models.AdminLogFilter) ([]models.AdminLog, int, error) {
	// Allowlist action to prevent arbitrary values reaching the SQL builder
	if f.Action != "" && !validAdminLogActions[f.Action] {
		f.Action = ""
	}
	// Validate date format to prevent malformed strings reaching the DB
	const dateLayout = "2006-01-02"
	if f.DateFrom != "" {
		if _, err := time.Parse(dateLayout, f.DateFrom); err != nil {
			return nil, 0, fmt.Errorf("invalid date_from format — use YYYY-MM-DD")
		}
	}
	if f.DateTo != "" {
		if _, err := time.Parse(dateLayout, f.DateTo); err != nil {
			return nil, 0, fmt.Errorf("invalid date_to format — use YYYY-MM-DD")
		}
	}

	var wb strings.Builder
	wb.WriteString("1=1")
	args := []interface{}{}

	if f.AdminID > 0 {
		args = appendCond(&wb, args, " AND al.actor_user_id=", f.AdminID)
	}
	if f.Action != "" {
		args = appendCond(&wb, args, " AND al.action=", f.Action)
	}
	if f.IPAddress != "" {
		args = appendCond(&wb, args, " AND al.ip_address ILIKE ", likeWrap(f.IPAddress))
	}
	if f.DateFrom != "" {
		args = appendCond(&wb, args, " AND al.created_at>=", f.DateFrom)
	}
	if f.DateTo != "" {
		args = appendCond(&wb, args, " AND al.created_at<=", f.DateTo+" 23:59:59")
	}

	whereStr := "al.domain = 'admin' AND " + wb.String()

	// Count
	var total int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM audit_logs al WHERE `+whereStr, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	limit, _, offset := NormalizeLimitPage(f.Limit, f.Page, 50, 100)

	i := len(args) + 1
	args = append(args, limit, offset)
	rows, err := r.db.Query(ctx,
		`SELECT al.id::int, COALESCE(al.actor_user_id, 0), COALESCE(u.name,'') AS admin_name,
		       (al.details->>'product_id')::int, al.target_user_id, COALESCE(tu.name,'') AS target_name,
		       al.action, COALESCE(al.details->>'notes',''), COALESCE(al.details->>'details',''), COALESCE(al.ip_address,''),
		       al.created_at
		FROM audit_logs al
		LEFT JOIN users u  ON u.id = al.actor_user_id
		LEFT JOIN users tu ON tu.id = al.target_user_id
		WHERE `+whereStr+`
		ORDER BY al.created_at DESC
		LIMIT $`+strconv.Itoa(i)+` OFFSET $`+strconv.Itoa(i+1),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []models.AdminLog
	for rows.Next() {
		var l models.AdminLog
		if err := rows.Scan(&l.ID, &l.AdminID, &l.AdminName, &l.ProductID, &l.TargetUserID,
			&l.TargetName, &l.Action, &l.Notes, &l.Details, &l.IPAddress, &l.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, l)
	}
	return out, total, rows.Err()
}

// ── Tier Management ───────────────────────────────────────────────────────────

func (r *AdminRepo) SetSellerTier(ctx context.Context, userID int, tier string, changedBy int, reason string) error {
	tier = strings.ToLower(strings.TrimSpace(tier))
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var oldMem, oldTier, oldBuyer string
	err = tx.QueryRow(ctx, `SELECT CASE WHEN membership_expires_at IS NOT NULL AND membership_expires_at <= NOW() THEN 'normal' ELSE COALESCE(membership_tier, 'normal') END,
		CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::text, 'normal') END,
		CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (buyer_tier_expires_at IS NOT NULL AND buyer_tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(buyer_tier::text, 'normal') END
		FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&oldMem, &oldTier, &oldBuyer)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}
	oldEff := (&models.User{MembershipTier: oldMem, Tier: oldTier, BuyerTier: oldBuyer}).EffectiveTier()
	rank := map[string]int{"normal": 0, "gold": 1, "premium": 2, "ultra": 3}
	if _, ok := rank[tier]; !ok {
		return fmt.Errorf("invalid tier %q", tier)
	}
	if rank[tier] > rank[oldEff]+1 {
		return fmt.Errorf("progressive hierarchy violation: cannot skip %s directly to %s", oldEff, tier)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE users
		SET membership_tier=$1, tier=$3::seller_tier, buyer_tier=$4::buyer_tier, updated_at=NOW()
		WHERE id=$2`, tier, userID, tier, tier); err != nil {
		return err
	}
	actor := changedBy
	target := userID
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "user_tier",
		Action:       "tier_changed",
		ActorUserID:  &actor,
		TargetUserID: &target,
		Details: map[string]interface{}{
			"tier_type": "membership",
			"old_tier":  oldEff,
			"new_tier":  tier,
			"reason":    reason,
		},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *AdminRepo) SetBuyerTier(ctx context.Context, userID int, tier string, changedBy int, reason string) error {
	return r.SetSellerTier(ctx, userID, tier, changedBy, reason)
}

func (r *AdminRepo) ListTierHistory(ctx context.Context, userID int) ([]models.TierHistory, error) {
	rows, err := //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
		r.db.Query(ctx, `
		SELECT h.id::int, COALESCE(h.target_user_id, 0), COALESCE(u.name,'') AS user_name,
		       COALESCE(h.details->>'tier_type','membership'), COALESCE(h.details->>'old_tier',''), COALESCE(h.details->>'new_tier',''),
		       h.actor_user_id, COALESCE(a.name,'') AS changed_by_name,
		       COALESCE(h.details->>'reason',''), h.created_at
		FROM audit_logs h
		LEFT JOIN users u ON u.id = h.target_user_id
		LEFT JOIN users a ON a.id = h.actor_user_id
		WHERE h.domain = 'user_tier' AND h.target_user_id=$1
		ORDER BY h.created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []models.TierHistory
	for rows.Next() {
		var h models.TierHistory
		if err := rows.Scan(&h.ID, &h.UserID, &h.UserName, &h.TierType, &h.OldTier, &h.NewTier,
			&h.ChangedBy, &h.ChangedByName, &h.Reason, &h.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (r *AdminRepo) ListPremiumUsers(ctx context.Context, role string, tierType string, tier string) ([]models.User, error) {
	var rows interface {
		Next() bool
		Scan(...interface{}) error
		Close()
		Err() error
	}
	var err error

	if tierType == "buyer" {
		q := `
			SELECT id, name, phone, COALESCE(business_name,''), COALESCE(email,''), rating, role,
			       COALESCE(admin_role::text,''), is_active, tier, total_value_sold, buyer_tier, otp_verified, created_at, updated_at
			FROM users
			WHERE role != 'admin'`
		args := []interface{}{}
		if tier != "" && tier != "all" {
			q += ` AND buyer_tier=$1`
			args = append(args, tier)
		}
		q += ` ORDER BY created_at DESC`
		rows, err = r.db.Query(ctx, q, args...) //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	} else {
		q := `
			SELECT id, name, phone, COALESCE(business_name,''), COALESCE(email,''), rating, role,
			       COALESCE(admin_role::text,''), is_active, tier, total_value_sold, buyer_tier, otp_verified, created_at, updated_at
			FROM users
			WHERE role='seller'`
		args := []interface{}{}
		if tier != "" && tier != "all" {
			q += ` AND tier=$1`
			args = append(args, tier)
		}
		q += ` ORDER BY total_value_sold DESC`
		rows, err = r.db.Query(ctx, q, args...) //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Phone, &u.BusinessName, &u.Email, &u.Rating,
			&u.Role, &u.AdminRole, &u.IsActive, &u.Tier, &u.TotalValueSold, &u.BuyerTier,
			&u.OTPVerified, &u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

// DeleteAdminLogs removes admin activity log records to free storage.
// before="" → deletes all logs; before="YYYY-MM-DD" → deletes logs older than that date.
func (r *AdminRepo) DeleteAdminLogs(ctx context.Context, before string) (int64, error) {
	var tag interface{ RowsAffected() int64 }
	var err error
	if before == "" {
		tag, err = r.db.Exec(ctx, `DELETE FROM audit_logs WHERE domain = 'admin'`) //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	} else {
		tag, err = r.db.Exec(ctx, `DELETE FROM audit_logs WHERE domain = 'admin' AND created_at < $1::date`, before) //nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	}
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ── Seller Upgrade Requests (Admin) ──────────────────────────────────────────

// ListUpgradeRequests returns all seller upgrade requests, optionally filtered by status.
// ── Upgrade Requests (unified seller + buyer) ─────────────────────────────────

// ListUpgradeRequests returns upgrade requests filtered by role and/or status.
// role: "seller" | "buyer" | "" (all)
// status: "pending" | "approved" | "rejected" | "" (all)
func (r *AdminRepo) ListUpgradeRequests(ctx context.Context, status string) ([]map[string]interface{}, error) {
	return r.listUpgradeRequests(ctx, "", status, 1, 100)
}

func (r *AdminRepo) ListBuyerUpgradeRequests(ctx context.Context, status string, page, limit int) ([]map[string]interface{}, int, error) {
	return r.listUpgradeRequestsPaged(ctx, "buyer", status, page, limit)
}

// listUpgradeRequests is the internal helper used by both seller and buyer list methods.
func (r *AdminRepo) listUpgradeRequests(ctx context.Context, role, status string, page, limit int) ([]map[string]interface{}, error) {
	results, _, err := r.listUpgradeRequestsPaged(ctx, role, status, page, limit)
	return results, err
}

// validUpgradeRole and validUpgradeStatus are allowlists that prevent arbitrary
// values from reaching the SQL query builder.
var validUpgradeRole = map[string]bool{"seller": true, "buyer": true}
var validUpgradeStatus = map[string]bool{"pending": true, "approved": true, "rejected": true}

func (r *AdminRepo) listUpgradeRequestsPaged(ctx context.Context, role, status string, page, limit int) ([]map[string]interface{}, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 100
	}
	if page <= 0 {
		page = 1
	}
	offset := (page - 1) * limit

	// Allowlist role and status — reject unknown values before they reach SQL
	if role != "" && !validUpgradeRole[role] {
		return nil, 0, fmt.Errorf("invalid role filter: must be seller or buyer")
	}
	if status != "" && status != "all" && !validUpgradeStatus[status] {
		return nil, 0, fmt.Errorf("invalid status filter: must be pending, approved, or rejected")
	}

	var wb strings.Builder
	wb.WriteString("1=1")
	args := []interface{}{}
	if role != "" {
		args = appendCond(&wb, args, " AND r.role=", role)
	}
	if status != "" && status != "all" {
		args = appendCond(&wb, args, " AND r.status=", status)
	}
	whereStr := wb.String()

	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM upgrade_requests r WHERE `+whereStr, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	i := len(args) + 1
	args = append(args, limit, offset)
	rows, err := r.db.Query(ctx,
		`SELECT r.id, r.user_id, r.role, u.name, u.phone,
		       CASE r.role
		         WHEN 'seller' THEN COALESCE(u.tier::text,'normal')
		         ELSE COALESCE(u.buyer_tier::text,'normal')
		       END AS current_tier,
		       r.requested_tier, r.payment_method, r.payer_phone,
		       r.reference, r.amount, COALESCE(r.notes,''),
		       r.status, COALESCE(r.reject_reason,''), r.reviewed_by, r.reviewed_at, r.created_at
		FROM upgrade_requests r
		JOIN users u ON u.id = r.user_id
		WHERE `+whereStr+` ORDER BY r.created_at DESC LIMIT $`+strconv.Itoa(i)+` OFFSET $`+strconv.Itoa(i+1),
		args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var out []map[string]interface{}
	for rows.Next() {
		var id, userID int
		var role, name, phone, currentTier, requestedTier, method, payerPhone, ref, notes, st, rejectReason string
		var amount float64
		var reviewedBy *int
		var reviewedAt, createdAt *time.Time
		if err := rows.Scan(&id, &userID, &role, &name, &phone, &currentTier,
			&requestedTier, &method, &payerPhone, &ref, &amount, &notes,
			&st, &rejectReason, &reviewedBy, &reviewedAt, &createdAt); err != nil {
			continue
		}
		out = append(out, map[string]interface{}{
			"id": id, "user_id": userID, "role": role,
			"user_name": name, "user_phone": phone, "current_tier": currentTier,
			"requested_tier": requestedTier, "payment_method": method,
			"payer_phone": payerPhone, "reference": ref, "amount": amount,
			"notes": notes, "status": st, "reject_reason": rejectReason,
			"reviewed_by": reviewedBy, "reviewed_at": reviewedAt, "created_at": createdAt,
		})
	}
	if out == nil {
		out = []map[string]interface{}{}
	}
	return out, total, rows.Err()
}

// ApproveUpgradeRequest approves a seller or buyer upgrade request and applies the tier.
func (r *AdminRepo) ApproveUpgradeRequest(ctx context.Context, requestID, adminID int) error {
	return r.approveUpgradeRequest(ctx, requestID, adminID, "seller")
}

func (r *AdminRepo) ApproveBuyerUpgradeRequest(ctx context.Context, requestID, adminID int) error {
	return r.approveUpgradeRequest(ctx, requestID, adminID, "buyer")
}

func (r *AdminRepo) approveUpgradeRequest(ctx context.Context, requestID, adminID int, expectedRole string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var userID int
	var role, requestedTier, status string
	var amount float64
	var reference, payerPhone, paymentMethod string
	err = tx.QueryRow(ctx, `
		SELECT user_id, role, requested_tier, status, amount, reference, payer_phone, payment_method
		FROM upgrade_requests WHERE id=$1 FOR UPDATE`,
		requestID).Scan(&userID, &role, &requestedTier, &status, &amount, &reference, &payerPhone, &paymentMethod)
	if err != nil {
		return fmt.Errorf("upgrade request not found")
	}
	if status != "pending" {
		return fmt.Errorf("request is already %s", status)
	}
	if role != expectedRole {
		return fmt.Errorf("request is not a %s upgrade", expectedRole)
	}
	if userID == adminID {
		return errors.New("maker-checker separation: administrator cannot approve their own upgrade request")
	}

	// Enforce progressive transition & unified membership across all columns
	var curMem, curTier, curBuyer string
	if err := tx.QueryRow(ctx, `SELECT CASE WHEN membership_expires_at IS NOT NULL AND membership_expires_at <= NOW() THEN 'normal' ELSE COALESCE(membership_tier, 'normal') END,
		CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (tier_expires_at IS NOT NULL AND tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(tier::text, 'normal') END,
		CASE WHEN (membership_expires_at IS NOT NULL AND membership_expires_at <= NOW()) OR (buyer_tier_expires_at IS NOT NULL AND buyer_tier_expires_at <= NOW()) THEN 'normal' ELSE COALESCE(buyer_tier::text, 'normal') END
		FROM users WHERE id=$1 FOR UPDATE`, userID).Scan(&curMem, &curTier, &curBuyer); err != nil {
		return err
	}
	curEff := (&models.User{MembershipTier: curMem, Tier: curTier, BuyerTier: curBuyer}).EffectiveTier()
	rank := map[string]int{"normal": 0, "gold": 1, "premium": 2, "ultra": 3}
	if rank[requestedTier] != rank[curEff]+1 {
		return fmt.Errorf("progressive upgrade required: %s cannot skip directly to %s", curEff, requestedTier)
	}

	_, err = tx.Exec(ctx, `
		UPDATE users
		SET membership_tier=$1, tier=$3::seller_tier, buyer_tier=$4::buyer_tier,
		    membership_paid_at=NOW(), tier_paid_at=NOW(), buyer_tier_paid_at=NOW(), updated_at=NOW()
		WHERE id=$2`, requestedTier, userID, requestedTier, requestedTier)
	if err == nil && role == "buyer" {
		_, err = tx.Exec(ctx, `
			INSERT INTO payment_orders (order_id, user_id, provider, environment, order_type, target_tier, user_role, duration_days, amount, currency, title, status, payer_phone, is_demo, verified_at)
			VALUES (COALESCE(NULLIF($4,''), 'BTP-' || $1::text || '-' || EXTRACT(EPOCH FROM NOW())::bigint::text),
			        $1, COALESCE(NULLIF($6,''), 'manual'), 'production', 'tier_upgrade', $2, 'buyer', 30, $3, 'ETB',
			        'Buyer ' || $2 || ' upgrade', 'SUCCESSFUL', $5, false, NOW())
			ON CONFLICT (order_id) DO NOTHING`,
			userID, requestedTier, amount, reference, payerPhone, paymentMethod)
	}
	if err != nil {
		return err
	}

	tag, err := tx.Exec(ctx, `
		UPDATE upgrade_requests SET status='approved', reviewed_by=$1, reviewed_at=NOW(), updated_at=NOW()
		WHERE id=$2 AND status='pending'`, adminID, requestID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("request not found or already reviewed")
	}
	return tx.Commit(ctx)
}

// RejectUpgradeRequest rejects a seller or buyer upgrade request.
func (r *AdminRepo) RejectUpgradeRequest(ctx context.Context, requestID, adminID int) error {
	return r.rejectUpgradeRequest(ctx, requestID, adminID, "seller", "")
}

func (r *AdminRepo) RejectBuyerUpgradeRequest(ctx context.Context, requestID, adminID int, reason string) error {
	return r.rejectUpgradeRequest(ctx, requestID, adminID, "buyer", reason)
}

func (r *AdminRepo) rejectUpgradeRequest(ctx context.Context, requestID, adminID int, expectedRole, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	var userID int
	var role, status string
	err = tx.QueryRow(ctx, `SELECT user_id, role, status FROM upgrade_requests WHERE id=$1 FOR UPDATE`, requestID).Scan(&userID, &role, &status)
	if err != nil {
		return fmt.Errorf("upgrade request not found")
	}
	if status != "pending" {
		return fmt.Errorf("request is already %s", status)
	}
	if role != expectedRole {
		return fmt.Errorf("request is not a %s upgrade", expectedRole)
	}
	if userID == adminID {
		return errors.New("maker-checker separation: administrator cannot reject their own upgrade request")
	}

	tag, err := tx.Exec(ctx, `
		UPDATE upgrade_requests
		SET status='rejected', reviewed_by=$1, reviewed_at=NOW(),
		    reject_reason=NULLIF($2,''), updated_at=NOW()
		WHERE id=$3 AND status='pending'`,
		adminID, reason, requestID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("request not found or already reviewed")
	}
	return tx.Commit(ctx)
}

// (unified upgrade request methods are above)

// GetUpgradeRequestDetails returns (userID, role, requestedTier, amount, error) for commission recording.
func (r *AdminRepo) GetUpgradeRequestDetails(ctx context.Context, requestID int) (int, string, string, float64, error) {
	var userID int
	var role, requestedTier string
	var amount float64
	err := r.db.QueryRow(ctx, //nolint:gosec // G201/G202: parameterized query, no user input in SQL structure
		`SELECT user_id, role, requested_tier, amount FROM upgrade_requests WHERE id=$1`, requestID,
	).Scan(&userID, &role, &requestedTier, &amount)
	return userID, role, requestedTier, amount, err
}

// ── Listing Fee Payment Verification ─────────────────────────────────────────

// ListPendingFeePayments returns products where the seller has submitted a payment
// claim (fee_payment_pending=TRUE) but admin has not yet verified it (fee_paid=FALSE).
func (r *AdminRepo) IssueWarning(ctx context.Context, userID, adminID int, reason string) error {
	//nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	_, err := r.db.Exec(ctx, `
		INSERT INTO moderation_cases (case_type, subject_user_id, reporter_id, reason, status)
		VALUES ('user_warning', $1, $2, $3, 'active')`, userID, adminID, reason)
	return err
}

func (r *AdminRepo) SuspendUser(ctx context.Context, userID, adminID int, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Mark user as inactive, explicitly NOT banned, set referral_suspended and deactivation_reason
	//nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	tag, err := tx.Exec(ctx,
		`UPDATE users 
		 SET is_active=FALSE, is_banned=FALSE, referral_suspended=TRUE, deactivation_reason=$1, updated_at=NOW() 
		 WHERE id=$2`,
		reason, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user with id %d not found", userID)
	}

	// 2. Suspend capabilities in user_capabilities
	//nolint:gosec
	_, err = tx.Exec(ctx,
		`UPDATE user_capabilities 
		 SET status='suspended', 
		     metadata=jsonb_set(COALESCE(metadata, '{}'::jsonb), '{suspend_reason}', to_jsonb($2::text)) 
		 WHERE user_id=$1`,
		userID, reason)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *AdminRepo) BanUser(ctx context.Context, userID, adminID int, reason string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// 1. Mark as permanently banned, inactive, referral permanently blocked
	//nolint:gosec // G201/G202: all values passed as $N parameters, no user input in SQL structure
	tag, err := tx.Exec(ctx,
		`UPDATE users 
		 SET is_banned=TRUE, is_active=FALSE, referral_suspended=TRUE, referral_permanently_blocked=TRUE, referral_block_reason=$1, deactivation_reason=$1, updated_at=NOW() 
		 WHERE id=$2`,
		reason, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("user with id %d not found", userID)
	}

	// 2. Revoke user capabilities
	//nolint:gosec
	_, err = tx.Exec(ctx,
		`UPDATE user_capabilities 
		 SET status='revoked', 
		     metadata=jsonb_set(COALESCE(metadata, '{}'::jsonb), '{ban_reason}', to_jsonb($2::text)) 
		 WHERE user_id=$1`,
		userID, reason)
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *AdminRepo) CheckSystemHealth(ctx context.Context) (map[string]interface{}, error) {
	report := make(map[string]interface{})

	// 1. Sub-admins with no permissions
	var noPermAdmins []map[string]interface{}
	rows, err := r.db.Query(ctx, `
		SELECT id, name, email 
		FROM users 
		WHERE role='admin' AND admin_role NOT IN ('super', 'platform_owner') 
		AND id NOT IN (SELECT admin_id FROM admin_permissions)`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id int
			var name, email string
			if err := rows.Scan(&id, &name, &email); err == nil {
				noPermAdmins = append(noPermAdmins, map[string]interface{}{"id": id, "name": name, "email": email})
			}
		}
	}
	report["no_permission_admins"] = noPermAdmins

	// 2. Duplicate phones across same roles
	var dupPhones []map[string]interface{}
	rows, err = r.db.Query(ctx, `
		SELECT phone, role, COUNT(*) 
		FROM users 
		GROUP BY phone, role 
		HAVING COUNT(*) > 1`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var phone, role string
			var count int
			if err := rows.Scan(&phone, &role, &count); err == nil {
				dupPhones = append(dupPhones, map[string]interface{}{"phone": phone, "role": role, "count": count})
			}
		}
	}
	report["duplicate_phones"] = dupPhones

	// 3. Duplicate emails
	var dupEmails []map[string]interface{}
	rows, err = r.db.Query(ctx, `
		SELECT email, COUNT(*) 
		FROM users 
		WHERE email IS NOT NULL 
		GROUP BY email 
		HAVING COUNT(*) > 1`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var email string
			var count int
			if err := rows.Scan(&email, &count); err == nil {
				dupEmails = append(dupEmails, map[string]interface{}{"email": email, "count": count})
			}
		}
	}
	report["duplicate_emails"] = dupEmails

	// 4. Admins missing emails (security risk)
	var adminsNoEmail []map[string]interface{}
	rows, err = r.db.Query(ctx, "SELECT id, name, phone FROM users WHERE role='admin' AND (email IS NULL OR email = '')")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var id int
			var name, phone string
			if err := rows.Scan(&id, &name, &phone); err == nil {
				adminsNoEmail = append(adminsNoEmail, map[string]interface{}{"id": id, "name": name, "phone": phone})
			}
		}
	}
	report["admins_missing_email"] = adminsNoEmail

	// 5. Duplicate referral codes
	var dupRefCodes []map[string]interface{}
	rows, err = r.db.Query(ctx, "SELECT referral_code, COUNT(*) FROM users GROUP BY referral_code HAVING COUNT(*) > 1")
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var code string
			var count int
			if err := rows.Scan(&code, &count); err == nil {
				dupRefCodes = append(dupRefCodes, map[string]interface{}{"referral_code": code, "count": count})
			}
		}
	}
	report["duplicate_referral_codes"] = dupRefCodes

	// 5. Circular Referrals (A -> B -> A)
	var circular []map[string]interface{}
	cRows, err := //nolint:gosec // G201/G202: parameterized query, no user input in SQL structure
		r.db.Query(ctx, `
		WITH RECURSIVE referral_chains AS (
			-- Base case: everyone who has an inviter
			SELECT id, invited_by, ARRAY[id] as path, false as is_cycle
			FROM users
			WHERE invited_by IS NOT NULL
			UNION ALL
			-- Recursive step: walk up the chain
			SELECT u.id, u.invited_by, rc.path || u.id, u.id = ANY(rc.path)
			FROM users u
			INNER JOIN referral_chains rc ON rc.invited_by = u.id
			WHERE u.invited_by IS NOT NULL AND NOT rc.is_cycle
		)
		SELECT id, path FROM referral_chains WHERE is_cycle = true`)
	if err == nil {
		defer cRows.Close()
		for cRows.Next() {
			var id int
			var path []int
			if err := cRows.Scan(&id, &path); err == nil {
				circular = append(circular, map[string]interface{}{
					"user_id": id,
					"path":    path,
				})
			}
		}
	}
	report["circular_referrals"] = circular

	return report, nil
}
func (r *AdminRepo) RepairMissingAdminEmails(ctx context.Context, adminID int, emailMap map[int]string) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for id, email := range emailMap {
		_, err := tx.Exec(ctx, `UPDATE users SET email = $1, updated_at = NOW() WHERE id = $2 AND role = 'admin'`, email, id)
		if err != nil {
			return err
		}
		targetID := id
		if err := WriteAuditTx(ctx, tx, AuditEvent{
			Domain:       "admin",
			Action:       "repair_missing_email",
			ActorUserID:  &adminID,
			TargetUserID: &targetID,
			Details:      map[string]interface{}{"notes": "Repaired missing admin email to: " + email},
		}); err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

// ── Operations Monitoring (Role 02) ───────────────────────────────────────────

// GetOperationsHealth returns system health metrics

// ── Admin Geographic Scope (int identity) ────────────────────────────────────

// GetAdminScope resolves the authoritative geographic scope of an administrator
// from the authenticated users row. Missing rows yield a zero scope, which the
// authorization model treats as fail-closed for regional data access.
func (r *AdminRepo) GetAdminScope(ctx context.Context, adminID int) (models.AdminScope, error) {
	sc := models.AdminScope{AdminID: adminID}
	err := r.db.QueryRow(ctx, `
		SELECT COALESCE(admin_role::text,''), COALESCE(scope_type,''), COALESCE(scope_region,''),
		       scope_valid_until, scope_revoked_at, scope_assigned_at, scope_assigned_by, parent_admin_id
		FROM users WHERE id=$1 AND role='admin' AND is_active=true`, adminID, //nolint:gosec // G201/G202: parameterized query
	).Scan(&sc.AdminRole, &sc.ScopeType, &sc.ScopeRegion, &sc.ValidUntil, &sc.RevokedAt, &sc.AssignedAt, &sc.AssignedBy, &sc.ParentAdminID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return sc, fmt.Errorf("active administrator with id %d not found", adminID)
		}
		return sc, err
	}
	rows, err := r.db.Query(ctx, `
		SELECT DISTINCT location_id
		FROM admin_location_assignments
		WHERE admin_id=$1
		  AND valid_from <= NOW()
		  AND (valid_until IS NULL OR valid_until > NOW())
		  AND revoked_at IS NULL
		ORDER BY location_id`, adminID)
	if err != nil {
		return sc, err
	}
	defer rows.Close()
	for rows.Next() {
		var locationID int
		if err := rows.Scan(&locationID); err != nil {
			return sc, err
		}
		sc.LocationIDs = append(sc.LocationIDs, locationID)
	}
	if err := rows.Err(); err != nil {
		return sc, err
	}
	return sc, nil
}

// UpdateAdminLocationScope replaces an administrator's geographic grant set
// and audit event atomically. Actor and target identities both resolve through
// the canonical integer users.id relationship.
func (r *AdminRepo) UpdateAdminLocationScope(ctx context.Context, adminID, actorID int, scopeType, scopeRegion string, locationIDs []int, validUntil *time.Time, revoke bool) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock($1, $2)`, int32(0x48554e54), int32(adminID)); err != nil {
		return fmt.Errorf("lock administrator geographic assignment: %w", err)
	}

	var actorRole string
	if err := tx.QueryRow(ctx, `SELECT COALESCE(admin_role::text,'') FROM users WHERE id=$1 AND role='admin' AND is_active=true FOR UPDATE`, actorID).Scan(&actorRole); err != nil {
		return fmt.Errorf("resolve active assigning administrator: %w", err)
	}
	if actorRole != models.RolePlatformOwner && actorRole != models.LegacyRoleSuper {
		return errors.New("only a platform owner can change administrator geographic assignments")
	}
	if actorID == adminID {
		return errors.New("administrators cannot change their own geographic assignment")
	}
	var targetID int
	if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id=$1 AND role='admin' FOR UPDATE`, adminID).Scan(&targetID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("administrator with id %d not found", adminID)
		}
		return err
	}

	if revoke {
		scopeType, scopeRegion, locationIDs = "regional", "ALL", nil
	} else {
		scopeType = strings.ToLower(strings.TrimSpace(scopeType))
		scopeRegion = models.NormalizeRegionName(scopeRegion)
		if scopeType != "national" && scopeType != "regional" {
			return errors.New("scope_type must be national or regional")
		}
		if scopeType == "national" {
			if len(locationIDs) != 0 {
				return errors.New("national scope cannot include location assignments")
			}
			scopeRegion = "ALL"
		} else if len(locationIDs) > 0 {
			scopeRegion = "ALL"
		} else if !models.IsCanonicalRegion(scopeRegion, false) {
			return errors.New("regional scope requires a valid region or one or more location assignments")
		}
	}

	seenLocations := make(map[int]bool, len(locationIDs))
	uniqueLocationIDs := make([]int, 0, len(locationIDs))
	for _, locationID := range locationIDs {
		if locationID <= 0 {
			return errors.New("location ids must be positive")
		}
		if !seenLocations[locationID] {
			seenLocations[locationID] = true
			uniqueLocationIDs = append(uniqueLocationIDs, locationID)
		}
	}
	if len(uniqueLocationIDs) > 0 {
		var validCount int
		if err := tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM location_hierarchy
			WHERE id=ANY($1::int[]) AND COALESCE(is_active,true) AND NOT COALESCE(is_deprecated,false)`, uniqueLocationIDs).Scan(&validCount); err != nil {
			return err
		}
		if validCount != len(uniqueLocationIDs) {
			return errors.New("one or more location ids are missing, inactive, or deprecated")
		}
	}

	if _, err := tx.Exec(ctx, `
		UPDATE admin_location_assignments
		SET revoked_at=COALESCE(revoked_at,NOW()), revoked_by=$2
		WHERE admin_id=$1 AND revoked_at IS NULL`, adminID, actorID); err != nil {
		return fmt.Errorf("revoke prior location assignments: %w", err)
	}
	var revokedAt *time.Time
	if revoke {
		now := time.Now().UTC()
		revokedAt = &now
	}
	tag, err := tx.Exec(ctx, `
		UPDATE users
		SET scope_type=$1, scope_region=$2, scope_valid_until=$3, scope_revoked_at=$4,
		    scope_assigned_at=NOW(), scope_assigned_by=$5, updated_at=NOW()
		WHERE id=$6 AND role='admin'`, scopeType, scopeRegion, validUntil, revokedAt, actorID, adminID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("administrator with id %d not found", adminID)
	}
	for _, locationID := range uniqueLocationIDs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO admin_location_assignments (admin_id, location_id, granted_by, valid_until)
			VALUES ($1, $2, $3, $4)`, adminID, locationID, actorID, validUntil); err != nil {
			return fmt.Errorf("assign location %d: %w", locationID, err)
		}
	}
	actor := actorID
	target := adminID
	if err := WriteAuditTx(ctx, tx, AuditEvent{
		Domain:       "admin",
		Action:       "ADMIN_SCOPE_UPDATED",
		ActorUserID:  &actor,
		TargetUserID: &target,
		Details: map[string]interface{}{
			"scope_type":        scopeType,
			"scope_region":      scopeRegion,
			"location_ids":      uniqueLocationIDs,
			"scope_valid_until": validUntil,
			"revoked":           revoke,
		},
	}); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// productScopePredicate returns a live database predicate for an admin's
// geographic access. It checks the current users row and current grant rows so
// scope expiry or revocation during a request cannot reuse a stale context.
func productScopePredicate(scope models.AdminScope, productAlias string, firstArg int) (string, []interface{}) {
	if scope.AdminID <= 0 || !scope.Valid(time.Now()) {
		return "FALSE", nil
	}
	adminArg := firstArg
	args := []interface{}{scope.AdminID}
	adminRef := "$" + strconv.Itoa(adminArg)
	adminBase := `admin_scope.id=` + adminRef + `
		AND admin_scope.role='admin' AND admin_scope.is_active=true
		AND (admin_scope.scope_assigned_at IS NOT NULL OR admin_scope.admin_role IN ('platform_owner','super'))
		AND admin_scope.scope_revoked_at IS NULL
		AND (admin_scope.scope_valid_until IS NULL OR admin_scope.scope_valid_until > NOW())`
	if scope.IsNational(time.Now()) {
		return `EXISTS (SELECT 1 FROM users admin_scope WHERE ` + adminBase + ` AND admin_scope.scope_type='national' AND admin_scope.scope_region='ALL')`, args
	}
	if scope.ScopeType != "regional" {
		return "FALSE", nil
	}
	if len(scope.LocationIDs) > 0 {
		// Join live admin_location_assignments — location IDs live in the DB, so
		// they are not passed as query parameters (keeps args = [adminID] only).
		return `EXISTS (
			SELECT 1
			FROM admin_location_assignments assignment
			WHERE assignment.admin_id=` + adminRef + `
			  AND assignment.valid_from <= NOW()
			  AND (assignment.valid_until IS NULL OR assignment.valid_until > NOW())
			  AND assignment.revoked_at IS NULL
			  AND assignment.location_id IN (SELECT ancestor.id FROM get_location_ancestors(` + productAlias + `.location_hierarchy_id) ancestor)
		)`, args
	}
	names, slugs := models.RegionMatchSets(scope.ScopeRegion)
	if len(names) == 0 {
		return "FALSE", nil
	}
	regionArg := firstArg + 1
	namesArg := firstArg + 2
	slugsArg := firstArg + 3
	args = append(args, models.NormalizeRegionName(scope.ScopeRegion), names, slugs)
	return `EXISTS (
		SELECT 1
		FROM users admin_scope
		WHERE ` + adminBase + ` AND admin_scope.scope_type='regional'
		  AND admin_scope.scope_region=$` + strconv.Itoa(regionArg) + `
		  AND EXISTS (
			SELECT 1 FROM get_location_ancestors(` + productAlias + `.location_hierarchy_id) ancestor
			WHERE ancestor.location_type='region'
			  AND (ancestor.name_en=ANY($` + strconv.Itoa(namesArg) + `::text[]) OR ancestor.slug=ANY($` + strconv.Itoa(slugsArg) + `::text[]))
		  )
	)`, args
}

// regionResolveSQL walks a location node's ancestors to its region-level row.
const regionResolveSQL = `
	WITH RECURSIVE anc AS (
		SELECT lh.id, lh.parent_id, lh.location_type, lh.name_en
		FROM location_hierarchy lh
		WHERE lh.id = (SELECT location_id FROM products WHERE id = $1)
		UNION ALL
		SELECT l2.id, l2.parent_id, l2.location_type, l2.name_en
		FROM location_hierarchy l2
		JOIN anc ON l2.id = anc.parent_id
	)
	SELECT name_en FROM anc WHERE location_type = 'region' LIMIT 1`

// ProductRegion resolves the canonical region name of a product's location.
// Returns "" when no region ancestor exists (callers treat as out-of-scope
// for regional administrators).
func (r *AdminRepo) ProductRegion(ctx context.Context, productID int) (string, error) {
	var region sql.NullString
	if err := r.db.QueryRow(ctx, regionResolveSQL, productID).Scan(&region); err != nil { //nolint:gosec // G201/G202: parameterized query
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return region.String, nil
}

// UserPrimaryRegion resolves a user's primary region from their earliest
// listing's location ancestry.
func (r *AdminRepo) UserPrimaryRegion(ctx context.Context, userID int) (string, error) {
	var region sql.NullString
	err := r.db.QueryRow(ctx, `
	WITH RECURSIVE anc AS (
		SELECT lh.id, lh.parent_id, lh.location_type, lh.name_en
		FROM location_hierarchy lh
		WHERE lh.id = (SELECT p.location_id FROM products p
		               WHERE p.seller_id = $1
		               ORDER BY p.created_at ASC LIMIT 1)
		UNION ALL
		SELECT l2.id, l2.parent_id, l2.location_type, l2.name_en
		FROM location_hierarchy l2
		JOIN anc ON l2.id = anc.parent_id
	)
	SELECT name_en FROM anc WHERE location_type = 'region' LIMIT 1`, userID).Scan(&region) //nolint:gosec // G201/G202: parameterized query
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return region.String, nil
}

// ListPendingScoped lists pending moderation queue rows restricted to the
// admin's geographic scope (national scope sees everything).
func (r *AdminRepo) ListPendingScoped(ctx context.Context, scope models.AdminScope) ([]models.Product, error) {
	filter, args := productScopePredicate(scope, "p", 1)
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.seller_id, p.location_id, p.title, COALESCE(p.price, 0),
		       COALESCE(p.description,''), p.category_id,
		       COALESCE(p.subcategory,''), COALESCE(p.item,''), p.condition,
		       p.status, COALESCE(p.admin_notes,''), p.created_at, p.updated_at
		FROM products p
		WHERE p.status = 'pending' AND `+filter+`
		ORDER BY p.created_at ASC`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	products, err := scanProducts(rows)
	if err != nil {
		return nil, err
	}
	return r.attachImages(ctx, products)
}

// ListAllProductsPagedScoped pages all products restricted to scope.
func (r *AdminRepo) ListAllProductsPagedScoped(ctx context.Context, page, limit int, scope models.AdminScope) ([]models.Product, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	filter, args := productScopePredicate(scope, "p", 1)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM products p WHERE `+filter, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limitArg := len(args) + 1
	offsetArg := limitArg + 1
	dataArgs := append(append([]interface{}{}, args...), limit, offset)
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.seller_id, p.location_id, p.title, COALESCE(p.price, 0),
		       COALESCE(p.description,''), p.category_id,
		       COALESCE(p.subcategory,''), COALESCE(p.item,''), p.condition,
		       p.status, COALESCE(p.admin_notes,''), p.created_at, p.updated_at
		FROM products p
		WHERE `+filter+`
		ORDER BY p.created_at DESC
		LIMIT $`+strconv.Itoa(limitArg)+` OFFSET $`+strconv.Itoa(offsetArg), dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	products, err := scanProducts(rows)
	if err != nil {
		return nil, 0, err
	}
	products, err = r.attachImages(ctx, products)
	return products, total, err
}

// ListProductsByStatusPagedScoped pages status-filtered products by scope.
func (r *AdminRepo) ListProductsByStatusPagedScoped(ctx context.Context, status string, page, limit int, scope models.AdminScope) ([]models.Product, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	filter, scopeArgs := productScopePredicate(scope, "p", 2)
	args := append([]interface{}{status}, scopeArgs...)
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM products p WHERE p.status=$1 AND `+filter, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	limitArg := len(args) + 1
	offsetArg := limitArg + 1
	dataArgs := append(append([]interface{}{}, args...), limit, offset)
	rows, err := r.db.Query(ctx, `
		SELECT p.id, p.seller_id, p.location_id, p.title, COALESCE(p.price, 0),
		       COALESCE(p.description,''), p.category_id,
		       COALESCE(p.subcategory,''), COALESCE(p.item,''), p.condition,
		       p.status, COALESCE(p.admin_notes,''), p.created_at, p.updated_at
		FROM products p
		WHERE p.status = $1 AND `+filter+`
		ORDER BY p.created_at DESC
		LIMIT $`+strconv.Itoa(limitArg)+` OFFSET $`+strconv.Itoa(offsetArg), dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	products, err := scanProducts(rows)
	if err != nil {
		return nil, 0, err
	}
	products, err = r.attachImages(ctx, products)
	return products, total, err
}

// ListSellersFilteredPagedScoped pages the seller directory restricted to
// sellers with at least one listing inside the admin's scope region.
func (r *AdminRepo) ListSellersFilteredPagedScoped(ctx context.Context, page, limit int, search, status, tier, strategy string, scope models.AdminScope) ([]models.User, int, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	if page < 1 {
		page = 1
	}
	offset := (page - 1) * limit
	productScope, args := productScopePredicate(scope, "sp", 1)
	scopedClause := fmt.Sprintf(`EXISTS (SELECT 1 FROM products sp WHERE sp.seller_id = u.id AND %s)`, productScope)

	whereClauses := []string{"u.role='seller'", scopedClause}
	argIdx := len(args) + 1
	if search != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("(u.name ILIKE $%d OR u.phone ILIKE $%d OR u.business_name ILIKE $%d OR u.email ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+search+"%")
		argIdx++
	}
	switch status {
	case "active":
		whereClauses = append(whereClauses, fmt.Sprintf("u.is_active = $%d", argIdx))
		args = append(args, true)
		argIdx++
	case "inactive", "deactivated":
		whereClauses = append(whereClauses, fmt.Sprintf("u.is_active = $%d", argIdx))
		args = append(args, false)
		argIdx++
	}
	if tier != "" && tier != "all" {
		whereClauses = append(whereClauses, fmt.Sprintf("u.tier = $%d", argIdx))
		args = append(args, tier)
		argIdx++
	}
	whereSQL := strings.Join(whereClauses, " AND ")
	var total int
	if err := r.db.QueryRow(ctx, fmt.Sprintf(`SELECT COUNT(*) FROM users u WHERE %s`, whereSQL), args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	dataQuery := fmt.Sprintf(`
		SELECT u.id, u.name, u.phone, COALESCE(u.business_name,''), COALESCE(u.email,''),
		       u.rating, u.role, u.is_active,
		       COALESCE(u.tier::text,'normal') AS tier,
		       COALESCE(u.total_value_sold,0) AS total_value_sold,
		       COALESCE(ps.net_profit, 0) AS net_profit,
		       COALESCE(u.deactivation_reason,'') AS deactivation_reason,
		       COALESCE(u.seller_preference,'sale') AS seller_preference,
		       u.created_at, u.updated_at
		FROM users u
		LEFT JOIN seller_profit_summary ps ON ps.seller_id = u.id
		WHERE %s
		ORDER BY u.created_at DESC
		LIMIT $%d OFFSET $%d`, whereSQL, argIdx, argIdx+1)
	args = append(args, limit, offset)
	rows, err := r.db.Query(ctx, dataQuery, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var users []models.User
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.ID, &u.Name, &u.Phone, &u.BusinessName, &u.Email,
			&u.Rating, &u.Role, &u.IsActive, &u.Tier, &u.TotalValueSold,
			&u.NetProfit, &u.DeactivationReason, &u.SellerPreference,
			&u.CreatedAt, &u.UpdatedAt); err != nil {
			return nil, 0, err
		}
		users = append(users, u)
	}
	return users, total, rows.Err()
}
