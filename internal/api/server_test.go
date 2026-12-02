package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"serveralive/internal/agentserver"
	"serveralive/internal/api"
	"serveralive/internal/auth"
	"serveralive/internal/config"
	"serveralive/internal/database"
	"serveralive/internal/hub"
	"serveralive/internal/prober"
)

func newTestServer(t *testing.T) (*httptest.Server, *database.Store) {
	t.Helper()
	tmpDir := t.TempDir()
	store, err := database.Open(tmpDir)
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	cfg := &config.Config{
		UIPort:    10100,
		AgentPort: 10101,
		DataDir:   tmpDir,
		JWTSecret: "test-jwt-secret-key",
	}
	authSvc := auth.NewService(cfg.JWTSecret)
	eventHub := hub.New()
	proberSvc := prober.New(store, eventHub)
	agentSrv := agentserver.New(cfg.AgentPort, store, eventHub)
	srv := api.New(cfg, store, authSvc, eventHub, proberSvc, agentSrv)

	ts := httptest.NewServer(srv.Handler())
	t.Cleanup(ts.Close)
	return ts, store
}

func doJSON(t *testing.T, method, url, token string, body any) (*http.Response, map[string]any) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
	}
	req, err := http.NewRequest(method, url, &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}
	defer resp.Body.Close()

	var out map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return resp, out
}

func TestOnboardingPrivateModeAndStarterTopology(t *testing.T) {
	ts, _ := newTestServer(t)

	// 1. Bootstrap before onboarding -> initialized == false
	resp, boot1 := doJSON(t, http.MethodGet, ts.URL+"/api/v1/bootstrap", "", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	if boot1["initialized"] != false {
		t.Fatalf("expected initialized=false, got %v", boot1["initialized"])
	}

	// 2. Onboarding with mismatched passwords -> 400 Bad Request
	respMismatch, _ := doJSON(t, http.MethodPost, ts.URL+"/api/v1/onboarding/complete", "", map[string]any{
		"app_name":         "MyHomeLab",
		"language":         "zh-CN",
		"skip_auth":        false,
		"username":         "admin",
		"password":         "pass1234",
		"confirm_password": "wrong",
	})
	if respMismatch.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 on password mismatch, got %d", respMismatch.StatusCode)
	}

	// 3. Valid onboarding with credentials
	respSetup, setupOut := doJSON(t, http.MethodPost, ts.URL+"/api/v1/onboarding/complete", "", map[string]any{
		"app_name":         "MyHomeLab",
		"language":         "zh-CN",
		"skip_auth":        false,
		"username":         "admin",
		"password":         "pass1234",
		"confirm_password": "pass1234",
	})
	if respSetup.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on setup, got %d: %v", respSetup.StatusCode, setupOut)
	}
	token, _ := setupOut["token"].(string)
	if token == "" {
		t.Fatalf("expected JWT token after password setup")
	}

	// 4. Unauthenticated access must be blocked in Private Mode
	_, bootUnauth := doJSON(t, http.MethodGet, ts.URL+"/api/v1/bootstrap", "", nil)
	if bootUnauth["initialized"] != true || bootUnauth["authenticated"] != false {
		t.Fatalf("expected initialized=true & authenticated=false without token, got %v", bootUnauth)
	}
	respBlocked, _ := doJSON(t, http.MethodGet, ts.URL+"/api/v1/nodes", "", nil)
	if respBlocked.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on /api/v1/nodes without token, got %d", respBlocked.StatusCode)
	}

	// 5. Authenticated bootstrap returns starter UniFi home network topology
	_, bootAuth := doJSON(t, http.MethodGet, ts.URL+"/api/v1/bootstrap", token, nil)
	if bootAuth["authenticated"] != true {
		t.Fatalf("expected authenticated=true with valid JWT")
	}
	nodes, _ := bootAuth["nodes"].([]any)
	edges, _ := bootAuth["edges"].([]any)
	groups, _ := bootAuth["groups"].([]any)
	if len(nodes) < 6 {
		t.Fatalf("expected starter topology nodes (>=6), got %d", len(nodes))
	}
	if len(edges) < 5 {
		t.Fatalf("expected starter topology edges (>=5), got %d", len(edges))
	}
	if len(groups) < 3 {
		t.Fatalf("expected starter groups (>=3), got %d", len(groups))
	}

	// 6. Canvas layout sync (drag + undo/redo persistence)
	firstNode := nodes[0].(map[string]any)
	firstID := firstNode["id"].(string)
	respSync, _ := doJSON(t, http.MethodPut, ts.URL+"/api/v1/canvas/sync", token, map[string]any{
		"positions": []map[string]any{
			{"id": firstID, "pos_x": 222, "pos_y": 333},
		},
		"edges": edges,
	})
	if respSync.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on canvas sync, got %d", respSync.StatusCode)
	}

	// 7. Built-in brand assets (/builtin-assets/logo.png & Background.jpg) must return 200
	for _, assetPath := range []string{"/builtin-assets/logo.png", "/builtin-assets/Background.jpg"} {
		r, err := http.Get(ts.URL + assetPath)
		if err != nil {
			t.Fatalf("fetch %s: %v", assetPath, err)
		}
		_ = r.Body.Close()
		if r.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 for %s, got %d", assetPath, r.StatusCode)
		}
	}
}

func TestOnboardingSkipAuthOpenMode(t *testing.T) {
	ts, _ := newTestServer(t)

	respSetup, _ := doJSON(t, http.MethodPost, ts.URL+"/api/v1/onboarding/complete", "", map[string]any{
		"app_name":  "ServerAlive",
		"language":  "en-US",
		"skip_auth": true,
	})
	if respSetup.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on skip_auth setup, got %d", respSetup.StatusCode)
	}

	// Without token, user should immediately be authenticated in skip_auth mode
	_, boot := doJSON(t, http.MethodGet, ts.URL+"/api/v1/bootstrap", "", nil)
	if boot["authenticated"] != true {
		t.Fatalf("expected authenticated=true when password setup was skipped")
	}
}
