package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/models"
)

func TestRequireAdminScopeUsesAuthenticatedIntegerIdentity(t *testing.T) {
	now := time.Now()
	app := fiber.New()
	resolvedID := 0
	mw := New("secret").WithAdminScopeLoader(func(_ context.Context, adminID int) (models.AdminScope, error) {
		resolvedID = adminID
		return models.AdminScope{
			AdminID: adminID, AdminRole: models.RoleOperationsAdmin,
			ScopeType: "regional", ScopeRegion: "Oromia", AssignedAt: &now,
		}, nil
	})
	app.Get("/api/admin/me", func(c *fiber.Ctx) error {
		c.Locals("role", "admin")
		c.Locals("userID", 41)
		c.Locals("adminRole", models.RolePlatformOwner) // stale token claim
		return c.Next()
	}, mw.RequireAdminScope, func(c *fiber.Ctx) error {
		if got, _ := c.Locals("adminRole").(string); got != models.RoleOperationsAdmin {
			t.Errorf("admin role after live scope resolution = %q, want %q", got, models.RoleOperationsAdmin)
		}
		return c.SendStatus(fiber.StatusNoContent)
	})
	res := performRequest(t, app, http.MethodGet, "/api/admin/me?admin_id=900", "")
	if res.StatusCode != fiber.StatusNoContent {
		t.Fatalf("status = %d, want %d", res.StatusCode, fiber.StatusNoContent)
	}
	if resolvedID != 41 {
		t.Fatalf("scope resolver received admin id %d; want authenticated user id 41", resolvedID)
	}
}

func TestRequireAdminScopeFailsClosed(t *testing.T) {
	valid := time.Now()
	tests := []struct {
		name       string
		userID     int
		loader     func(context.Context, int) (models.AdminScope, error)
		wantStatus int
	}{
		{
			name:       "missing administrator identity",
			loader:     func(context.Context, int) (models.AdminScope, error) { return models.AdminScope{}, nil },
			wantStatus: fiber.StatusUnauthorized,
		},
		{
			name:   "invalid identity relationship or database failure",
			userID: 41,
			loader: func(context.Context, int) (models.AdminScope, error) {
				return models.AdminScope{}, errors.New("admin row not found")
			},
			wantStatus: fiber.StatusInternalServerError,
		},
		{
			name:   "unassigned regional administrator",
			userID: 41,
			loader: func(_ context.Context, id int) (models.AdminScope, error) {
				return models.AdminScope{AdminID: id, AdminRole: models.RoleOperationsAdmin, ScopeType: "regional", ScopeRegion: "ALL"}, nil
			},
			wantStatus: fiber.StatusForbidden,
		},
		{
			name:   "expired administrator scope",
			userID: 41,
			loader: func(_ context.Context, id int) (models.AdminScope, error) {
				expired := valid.Add(-time.Minute)
				return models.AdminScope{AdminID: id, AdminRole: models.RoleOperationsAdmin, ScopeType: "national", ScopeRegion: "ALL", AssignedAt: &valid, ValidUntil: &expired}, nil
			},
			wantStatus: fiber.StatusForbidden,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			mw := New("secret").WithAdminScopeLoader(tt.loader)
			app.Get("/api/admin/me", func(c *fiber.Ctx) error {
				c.Locals("role", "admin")
				if tt.userID != 0 {
					c.Locals("userID", tt.userID)
				}
				return c.Next()
			}, mw.RequireAdminScope, func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
			res := performRequest(t, app, http.MethodGet, "/api/admin/me", "")
			if res.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
		})
	}

	app := fiber.New()
	app.Get("/api/admin/me", func(c *fiber.Ctx) error {
		c.Locals("role", "admin")
		c.Locals("userID", 41)
		return c.Next()
	}, New("secret").RequireAdminScope, func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
	if res := performRequest(t, app, http.MethodGet, "/api/admin/me", ""); res.StatusCode != fiber.StatusServiceUnavailable {
		t.Fatalf("missing scope authority status = %d, want %d", res.StatusCode, fiber.StatusServiceUnavailable)
	}
}

func TestAdminGeographicAuthorizationFailsClosedForUnscopedRoutes(t *testing.T) {
	now := time.Now()
	route := func(path string, scope models.AdminScope) int {
		app := fiber.New()
		mw := New("secret")
		app.Get(path, func(c *fiber.Ctx) error {
			c.Locals("role", "admin")
			c.Locals("userID", scope.AdminID)
			c.Locals("adminScope", scope)
			return c.Next()
		}, mw.RequireAdminGeographicAuthorization, func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
		return performRequest(t, app, http.MethodGet, path, "").StatusCode
	}
	regional := models.AdminScope{AdminID: 9, AdminRole: models.RoleOperationsAdmin, ScopeType: "regional", ScopeRegion: "Oromia", AssignedAt: &now}
	if got := route("/api/admin/products", regional); got != fiber.StatusNoContent {
		t.Fatalf("scoped product route status = %d, want %d", got, fiber.StatusNoContent)
	}
	if got := route("/api/admin/analytics/overview", regional); got != fiber.StatusForbidden {
		t.Fatalf("unscoped report route status = %d, want %d", got, fiber.StatusForbidden)
	}
	national := models.AdminScope{AdminID: 9, AdminRole: models.RoleOperationsAdmin, ScopeType: "national", ScopeRegion: "ALL", AssignedAt: &now}
	if got := route("/api/admin/analytics/overview", national); got != fiber.StatusNoContent {
		t.Fatalf("explicit national route status = %d, want %d", got, fiber.StatusNoContent)
	}
}

func TestRequirePermissionUsesDatabaseAuthorityAndLiveRevocation(t *testing.T) {
	granted := true
	mw := New("secret").WithPermissionChecker(func(adminID int, permission string) (bool, error) {
		if adminID != 55 || permission != "products" {
			t.Fatalf("permission check got admin=%d permission=%q", adminID, permission)
		}
		return granted, nil
	})
	app := fiber.New()
	app.Get("/admin/products", func(c *fiber.Ctx) error {
		c.Locals("role", "admin")
		c.Locals("userID", 55)
		c.Locals("adminRole", models.RoleOperationsAdmin)
		return c.Next()
	}, mw.RequirePermission("products"), func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
	if res := performRequest(t, app, http.MethodGet, "/admin/products", ""); res.StatusCode != fiber.StatusNoContent {
		t.Fatalf("granted request status = %d, want %d", res.StatusCode, fiber.StatusNoContent)
	}
	granted = false
	if res := performRequest(t, app, http.MethodGet, "/admin/products", ""); res.StatusCode != fiber.StatusForbidden {
		t.Fatalf("revoked permission request status = %d, want %d", res.StatusCode, fiber.StatusForbidden)
	}
}

func TestRequirePermissionDeniesNonAdminAndAuthorityErrors(t *testing.T) {
	tests := []struct {
		name       string
		role       string
		checker    func(int, string) (bool, error)
		wantStatus int
	}{
		{name: "marketplace user", role: "seller", checker: func(int, string) (bool, error) { return true, nil }, wantStatus: fiber.StatusForbidden},
		{name: "missing checker", role: "admin", wantStatus: fiber.StatusServiceUnavailable},
		{name: "database error", role: "admin", checker: func(int, string) (bool, error) { return false, errors.New("database unavailable") }, wantStatus: fiber.StatusInternalServerError},
		{name: "missing identity", role: "admin", checker: func(int, string) (bool, error) { return true, nil }, wantStatus: fiber.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mw := New("secret")
			if tt.checker != nil {
				mw.WithPermissionChecker(tt.checker)
			}
			app := fiber.New()
			app.Get("/admin/products", func(c *fiber.Ctx) error {
				c.Locals("role", tt.role)
				c.Locals("adminRole", models.RoleOperationsAdmin)
				if tt.name != "missing identity" {
					c.Locals("userID", 55)
				}
				return c.Next()
			}, mw.RequirePermission("products"), func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
			if res := performRequest(t, app, http.MethodGet, "/admin/products", ""); res.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
		})
	}
}

func TestGeographicAssignmentDoesNotGrantDepartmentPermission(t *testing.T) {
	now := time.Now()
	scope := models.AdminScope{
		AdminID: 55, AdminRole: models.RoleOperationsAdmin, ScopeType: "regional",
		ScopeRegion: "Oromia", AssignedAt: &now,
	}
	mw := New("secret").
		WithPermissionChecker(func(int, string) (bool, error) { return false, nil })
	app := fiber.New()
	app.Get("/api/admin/products", func(c *fiber.Ctx) error {
		c.Locals("role", "admin")
		c.Locals("userID", 55)
		c.Locals("adminScope", scope)
		return c.Next()
	}, mw.RequireAdminGeographicAuthorization, mw.RequirePermission("finance"), func(c *fiber.Ctx) error {
		return c.SendStatus(fiber.StatusNoContent)
	})
	res := performRequest(t, app, http.MethodGet, "/api/admin/products", "")
	if res.StatusCode != fiber.StatusForbidden {
		t.Fatalf("regional assignment without finance permission status = %d, want %d", res.StatusCode, fiber.StatusForbidden)
	}
}

func performRequest(t *testing.T, app *fiber.App, method, path, body string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	return res
}
