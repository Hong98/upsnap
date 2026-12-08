package pb

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/subscriptions"
	_ "github.com/seriousm4x/upsnap/migrations"
)

func newTestApp(t *testing.T) *tests.TestApp {
	t.Helper()
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create test app: %v", err)
	}
	t.Cleanup(app.Cleanup)
	return app
}

func TestUsersCreateRuleLocked(t *testing.T) {
	app := newTestApp(t)

	usersCol, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatalf("failed to load users collection: %v", err)
	}
	if usersCol.CreateRule != nil {
		t.Fatalf("expected users CreateRule to be nil (superuser-only), got %q", *usersCol.CreateRule)
	}
}

func TestSecurityHeadersMiddleware(t *testing.T) {
	app := newTestApp(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	ev := &core.RequestEvent{App: app}
	ev.Request = req
	ev.Response = rec

	if err := SecurityHeaders(ev); err != nil {
		t.Fatalf("SecurityHeaders returned error: %v", err)
	}

	checks := map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "SAMEORIGIN",
		"Referrer-Policy":        "same-origin",
	}
	for k, want := range checks {
		if got := rec.Header().Get(k); got != want {
			t.Fatalf("header %s = %q, want %q", k, got, want)
		}
	}
}

func TestHandlerWebsiteManifestUsesRelativeURLs(t *testing.T) {
	app := newTestApp(t)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/upsnap/manifest.webmanifest", nil)
	req.Host = "evil.attacker.example"
	req.Header.Set("X-Forwarded-Proto", "https")

	ev := &core.RequestEvent{App: app}
	ev.Request = req
	ev.Response = rec

	if err := HandlerWebsiteManifest(ev); err != nil {
		t.Fatalf("HandlerWebsiteManifest failed: %v", err)
	}

	var manifest map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &manifest); err != nil {
		t.Fatalf("failed to decode manifest JSON: %v", err)
	}
	if manifest["scope"] != "/" || manifest["start_url"] != "/" {
		t.Fatalf("expected relative scope and start_url '/', got scope=%v start_url=%v", manifest["scope"], manifest["start_url"])
	}
	if strings.Contains(rec.Body.String(), "evil.attacker.example") {
		t.Fatalf("manifest reflected spoofed Host header: %s", rec.Body.String())
	}
}

func TestPrepareScanRangeBounds(t *testing.T) {
	app := newTestApp(t)
	col, err := app.FindCollectionByNameOrId("settings_private")
	if err != nil {
		t.Fatalf("failed to find settings_private: %v", err)
	}
	rec := core.NewRecord(col)
	rec.Set("interval", "*/3 * * * * *")
	if err := app.Save(rec); err != nil {
		t.Fatalf("failed to save settings_private: %v", err)
	}

	cases := []struct {
		cidr    string
		wantErr bool
	}{
		{"192.168.1.0/24", false},
		{"10.0.0.0/16", false},
		{"0.0.0.0/0", true},
		{"10.0.0.0/8", true},
		{"192.168.1.1/32", true},
		{"fe80::/64", true},
		{"not-a-cidr", true},
	}

	for _, tc := range cases {
		rec.Set("scan_range", tc.cidr)
		if err := app.Save(rec); err != nil {
			t.Fatalf("failed to update scan_range %s: %v", tc.cidr, err)
		}
		ev := &core.RequestEvent{App: app}
		_, _, err := prepareScanRange(ev)
		if (err != nil) != tc.wantErr {
			t.Errorf("prepareScanRange(%q) err=%v, wantErr=%v", tc.cidr, err, tc.wantErr)
		}
	}
}

func setupAppWithRegularCreator(t testing.TB) (*tests.TestApp, string) {
	t.Helper()
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create test app: %v", err)
	}
	registerDeviceCommandGuards(app)

	usersCol, err := app.FindCollectionByNameOrId("users")
	if err != nil {
		t.Fatalf("failed to find users collection: %v", err)
	}
	user := core.NewRecord(usersCol)
	user.Set("username", "regularuser")
	user.SetPassword("StrongPass123!")
	if err := app.Save(user); err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	permsCol, err := app.FindCollectionByNameOrId("permissions")
	if err != nil {
		t.Fatalf("failed to find permissions collection: %v", err)
	}
	perm := core.NewRecord(permsCol)
	perm.Set("user", user.Id)
	perm.Set("create", true)
	if err := app.Save(perm); err != nil {
		t.Fatalf("failed to create permission: %v", err)
	}

	token, err := user.NewAuthToken()
	if err != nil {
		t.Fatalf("failed to generate user token: %v", err)
	}
	return app, token
}

func TestDeviceCommandGuardsRejectNonSuperuser(t *testing.T) {
	appReject, tokenReject := setupAppWithRegularCreator(t)
	scenario := tests.ApiScenario{
		Name:   "non-superuser cannot set shutdown_cmd on device create",
		Method: http.MethodPost,
		URL:    "/api/collections/devices/records",
		Body: strings.NewReader(`{
			"name": "TestPC",
			"ip": "192.168.1.10",
			"mac": "aa:bb:cc:dd:ee:ff",
			"netmask": "255.255.255.0",
			"shutdown_cmd": "id"
		}`),
		Headers: map[string]string{
			"Authorization": tokenReject,
			"Content-Type":  "application/json",
		},
		TestAppFactory: func(t testing.TB) *tests.TestApp {
			return appReject
		},
		ExpectedStatus: http.StatusForbidden,
		ExpectedContent: []string{
			"Only superusers can configure custom shell commands.",
		},
	}
	scenario.Test(t)

	appAllow, tokenAllow := setupAppWithRegularCreator(t)
	scenarioAllow := tests.ApiScenario{
		Name:   "non-superuser can create device without shell commands",
		Method: http.MethodPost,
		URL:    "/api/collections/devices/records",
		Body: strings.NewReader(`{
			"name": "SafePC",
			"ip": "192.168.1.11",
			"mac": "aa:bb:cc:dd:ee:01",
			"netmask": "255.255.255.0"
		}`),
		Headers: map[string]string{
			"Authorization": tokenAllow,
			"Content-Type":  "application/json",
		},
		TestAppFactory: func(t testing.TB) *tests.TestApp {
			return appAllow
		},
		ExpectedStatus: http.StatusOK,
		ExpectedContent: []string{
			`"name":"SafePC"`,
		},
	}
	scenarioAllow.Test(t)
}

func TestSSEKeepaliveSendsAndStopsOnCancel(t *testing.T) {
	client := subscriptions.NewDefaultClient()
	defer client.Discard()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		startSSEKeepalive(ctx, client, 10*time.Millisecond)
		close(done)
	}()

	select {
	case msg := <-client.Channel():
		if msg.Name != "PB_KEEPALIVE" {
			t.Fatalf("expected PB_KEEPALIVE message, got %q", msg.Name)
		}
	case <-time.After(1 * time.Second):
		t.Fatal("timed out waiting for SSE keepalive message")
	}

	cancel()
	select {
	case <-done:
	case <-time.After(1 * time.Second):
		t.Fatal("startSSEKeepalive did not stop after context cancellation")
	}
}

func TestImportSettingsAcceptsEveryDescriptor(t *testing.T) {
	app := newTestApp(t)
	t.Setenv("UPSNAP_INTERVAL", "@every 10s")

	if err := importSettings(app); err != nil {
		t.Fatalf("importSettings failed: %v", err)
	}

	rec, err := app.FindFirstRecordByFilter("settings_private", "")
	if err != nil {
		t.Fatalf("failed to load settings_private: %v", err)
	}
	if got := rec.GetString("interval"); got != "@every 10s" {
		t.Fatalf("interval = %q, want %q", got, "@every 10s")
	}
}
