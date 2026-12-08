package networking

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	_ "github.com/seriousm4x/upsnap/migrations"
)

func TestSleepDeviceUsesBasicAuthHeaderAndDoesNotLeakSecret(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatalf("failed to create test app: %v", err)
	}
	t.Cleanup(app.Cleanup)

	var gotUser, gotPass string
	var gotOK bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUser, gotPass, gotOK = r.BasicAuth()
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatalf("failed to parse test server URL: %v", err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatalf("failed to parse test server port: %v", err)
	}

	col, err := app.FindCollectionByNameOrId("devices")
	if err != nil {
		t.Fatalf("failed to find devices collection: %v", err)
	}
	dev := core.NewRecord(col)
	dev.Set("ip", u.Hostname())
	dev.Set("sol_auth", true)
	dev.Set("sol_user", "admin")
	dev.Set("sol_password", "p@ss:word/secret#1")
	dev.Set("sol_port", port)

	if _, err := SleepDevice(app, dev); err != nil {
		t.Fatalf("SleepDevice failed: %v", err)
	}
	if !gotOK || gotUser != "admin" || gotPass != "p@ss:word/secret#1" {
		t.Fatalf("BasicAuth mismatch: ok=%v user=%q pass=%q", gotOK, gotUser, gotPass)
	}

	// Verify connection failure does not leak password in error string
	srv.Close()
	_, err = SleepDevice(app, dev)
	if err == nil {
		t.Fatal("expected error after closing server")
	}
	if strings.Contains(err.Error(), "p@ss:word/secret#1") {
		t.Fatalf("error leaked sol_password: %v", err)
	}
}
