package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/your-org/used-tools-marketplace/internal/security"
)

func TestRequireAuthRejectsReplacedAccessToken(t *testing.T) {
	const secret = "middleware-test-secret-with-over-32-bytes"
	activeHash := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	oldToken, err := security.GenerateJWTWithProfileAndSession(
		42, "Test", "", "buyer", "", "normal", "", []string{"buyer"}, activeHash, secret,
	)
	if err != nil {
		t.Fatal(err)
	}

	mw := New(secret).WithActiveSessionValidator(func(_ context.Context, userID int, sessionHash string) error {
		if userID == 42 && sessionHash == activeHash {
			return nil
		}
		return errors.New("session replaced")
	})
	app := fiber.New()
	app.Get("/protected", mw.RequireAuth, func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })

	request := func() *http.Response {
		req := httptest.NewRequest(http.MethodGet, "/protected", nil)
		req.Header.Set("Authorization", "Bearer "+oldToken)
		res, testErr := app.Test(req)
		if testErr != nil {
			t.Fatalf("request failed: %v", testErr)
		}
		return res
	}

	first := request()
	if first.StatusCode != fiber.StatusNoContent {
		t.Fatalf("active token got status %d, want %d", first.StatusCode, fiber.StatusNoContent)
	}
	_ = first.Body.Close()

	activeHash = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	replaced := request()
	if replaced.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("replaced token got status %d, want %d", replaced.StatusCode, fiber.StatusUnauthorized)
	}
	_ = replaced.Body.Close()
}

func TestRequireAuthFailsClosedWhenSessionAuthorityUnavailable(t *testing.T) {
	const secret = "middleware-test-secret-with-over-32-bytes"
	token, err := security.GenerateJWTWithProfileAndSession(
		42, "Test", "", "buyer", "", "normal", "", []string{"buyer"}, "cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc", secret,
	)
	if err != nil {
		t.Fatal(err)
	}
	mw := New(secret).WithActiveSessionValidator(func(_ context.Context, _ int, _ string) error {
		return errors.New("database unavailable")
	})
	app := fiber.New()
	app.Get("/protected", mw.RequireAuth, func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusNoContent) })
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	res, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != fiber.StatusUnauthorized {
		t.Fatalf("database failure got status %d, want %d", res.StatusCode, fiber.StatusUnauthorized)
	}
}
