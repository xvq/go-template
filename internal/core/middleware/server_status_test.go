package middleware

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/xvq/go-template/internal/core/config"
	"github.com/xvq/go-template/internal/core/infrastructure/serverstatus"
	"github.com/xvq/go-template/internal/core/response"
	"github.com/xvq/go-template/internal/core/testutil"
)

func TestStatusCountsErrorsAndExcludesHealth(t *testing.T) {
	testutil.UseCore(t, config.Defaults(), nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	stats := serverstatus.New("test", "dev", "unknown")
	onError := response.ErrorHandler()
	app := fiber.New(fiber.Config{ErrorHandler: onError})
	Register(app, context.Background(), onError, stats)
	app.Get("/ok", func(c fiber.Ctx) error {
		if stats.Snapshot().RequestsActive != 1 {
			t.Error("request not counted while running")
		}
		return c.SendStatus(200)
	})
	app.Get("/error", func(c fiber.Ctx) error { return fiber.NewError(400) })
	app.Get("/panic", func(c fiber.Ctx) error { panic("test") })
	for _, path := range []string{"/health/live", "/health/ready", "/health/status"} {
		app.Get(path, func(c fiber.Ctx) error { return c.SendStatus(200) })
	}
	for _, path := range []string{"/health/live", "/health/ready", "/health/status", "/health/status?x=1", "/HEALTH/STATUS/"} {
		res, err := app.Test(httptest.NewRequest("GET", path, nil))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("%s: %d", path, res.StatusCode)
		}
	}
	if stats.Snapshot().RequestsTotal != 0 {
		t.Fatal("health requests counted")
	}
	for i, test := range []struct {
		path string
		code int
	}{{"/ok", 200}, {"/error", 400}, {"/panic", 500}, {"/missing", 404}, {"/health/other", 404}} {
		res, err := app.Test(httptest.NewRequest("GET", test.path, nil))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != test.code {
			t.Fatalf("%s: %d", test.path, res.StatusCode)
		}
		got := stats.Snapshot()
		if got.RequestsTotal != uint64(i+1) || got.RequestsActive != 0 {
			t.Fatalf("%s: %+v", test.path, got)
		}
	}
}
