package middleware

import (
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestRequireAdminPasskeySession(t *testing.T) {
	tests := []struct {
		name       string
		role       string
		method     string
		path       string
		authMethod string
		wantStatus int
	}{
		{name: "passkey session can use admin API", role: "admin", method: http.MethodGet, path: "/api/admin/products", authMethod: "passkey", wantStatus: fiber.StatusNoContent},
		{name: "bootstrap can read own setup permissions", role: "admin", method: http.MethodGet, path: "/api/admin/me/permissions", authMethod: "bootstrap", wantStatus: fiber.StatusNoContent},
		{name: "bootstrap can list its own passkeys", role: "admin", method: http.MethodGet, path: "/api/admin/auth/passkey/list", authMethod: "bootstrap", wantStatus: fiber.StatusNoContent},
		{name: "bootstrap can begin registration", role: "admin", method: http.MethodPost, path: "/api/admin/auth/passkey/register/begin", authMethod: "bootstrap", wantStatus: fiber.StatusNoContent},
		{name: "bootstrap can finish registration", role: "admin", method: http.MethodPost, path: "/api/admin/auth/passkey/register/verify", authMethod: "bootstrap", wantStatus: fiber.StatusNoContent},
		{name: "bootstrap cannot access a business API", role: "admin", method: http.MethodGet, path: "/api/admin/products", authMethod: "bootstrap", wantStatus: fiber.StatusForbidden},
		{name: "bootstrap cannot revoke passkeys", role: "admin", method: http.MethodDelete, path: "/api/admin/auth/passkey/9", authMethod: "bootstrap", wantStatus: fiber.StatusForbidden},
		{name: "legacy session is denied", role: "admin", method: http.MethodGet, path: "/api/admin/me", authMethod: "legacy", wantStatus: fiber.StatusForbidden},
		{name: "missing method is denied", role: "admin", method: http.MethodGet, path: "/api/admin/products", wantStatus: fiber.StatusForbidden},
		{name: "non-admin request continues", role: "buyer", method: http.MethodGet, path: "/api/admin/products", wantStatus: fiber.StatusNoContent},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()
			app.Add(tt.method, tt.path, func(c *fiber.Ctx) error {
				c.Locals("role", tt.role)
				c.Locals("adminAuthMethod", tt.authMethod)
				return c.Next()
			}, New("test-secret").RequireAdminPasskeySession, func(c *fiber.Ctx) error {
				return c.SendStatus(fiber.StatusNoContent)
			})
			res := performRequest(t, app, tt.method, tt.path, "")
			if res.StatusCode != tt.wantStatus {
				t.Fatalf("status = %d, want %d", res.StatusCode, tt.wantStatus)
			}
		})
	}
}
