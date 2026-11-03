package bootstrap

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/xvq/go-template/internal/core/config"
	"github.com/xvq/go-template/internal/core/infrastructure/buildinfo"
	"github.com/xvq/go-template/internal/core/infrastructure/serverstatus"
	"github.com/xvq/go-template/internal/core/testutil"
)

func TestStatusEndpointSwitch(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(map[bool]string{false: "disabled", true: "enabled"}[enabled], func(t *testing.T) {
			cfg := config.Defaults()
			cfg.Server.StatusEnabled = enabled
			testutil.UseCore(t, cfg, nil, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
			app, err := NewServer(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			res, err := app.Test(httptest.NewRequest("GET", "/health/status", nil))
			if err != nil {
				t.Fatal(err)
			}
			defer res.Body.Close()
			if !enabled {
				if res.StatusCode != 404 {
					t.Fatalf("disabled status: %d", res.StatusCode)
				}
				live, err := app.Test(httptest.NewRequest("GET", "/health/live", nil))
				if err != nil {
					t.Fatal(err)
				}
				live.Body.Close()
				if live.StatusCode != 200 {
					t.Fatal("live disabled with status")
				}
				return
			}
			if res.StatusCode != 200 || res.Header.Get("Cache-Control") != "no-store" {
				t.Fatalf("status response: %v", res)
			}
			var body struct {
				Code string                `json:"code"`
				Data serverstatus.Snapshot `json:"data"`
			}
			if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			if body.Code != "ok" || body.Data.AppName != cfg.App.Name || body.Data.Version != buildinfo.Version || body.Data.Commit != buildinfo.Commit || body.Data.RequestsTotal != 0 || body.Data.RequestsActive != 0 {
				t.Fatalf("snapshot: %+v", body)
			}
		})
	}
}
