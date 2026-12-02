package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientPoolRoutePortalAndDeploy(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok-secret" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Query().Get("api-version") != "1":
			w.WriteHeader(http.StatusBadRequest)
		case r.Method == http.MethodPost && r.URL.Path == "/api/tenants/t1/pools":
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(Pool{ID: "p1", TenantID: "t1", Name: "web", Targets: []string{"127.0.0.1:8080"}, Protocol: "http1"})
		case r.Method == http.MethodPut && r.URL.Path == "/api/tenants/t1/portal":
			var in PortalSettings
			_ = json.NewDecoder(r.Body).Decode(&in)
			in.TenantID = "t1"
			_ = json.NewEncoder(w).Encode(in)
		case r.Method == http.MethodPost && r.URL.Path == "/api/tenants/t1/deployments":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"deployment":{"revision":3,"config_version":9,"routes":2}}`))
		case r.Method == http.MethodGet && r.URL.Path == "/api/tenants/t1/usage":
			_ = json.NewEncoder(w).Encode(UsageSummary{TenantID: "t1", Days: 7, Since: "2026-11-18", TotalRequests: 1234})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c, err := New(srv.URL, "tok-secret", "t1")
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx := context.Background()

	pool, err := c.CreatePool(ctx, "", PoolInput{Name: "web", Targets: []string{"127.0.0.1:8080"}, Protocol: "http1"})
	if err != nil || pool.ID != "p1" {
		t.Fatalf("CreatePool: %+v, err=%v", pool, err)
	}

	portal, err := c.UpdatePortal(ctx, "", PortalSettings{
		Enabled: true, Title: "Dev Portal", PublicDocs: true, SelfServiceKeys: true,
		AllowedScopes: []string{"read"}, MaxKeysPerUser: 5, DefaultKeyTTLDays: 30,
	})
	if err != nil || !portal.Enabled || portal.Title != "Dev Portal" {
		t.Fatalf("UpdatePortal: %+v, err=%v", portal, err)
	}

	dep, err := c.Deploy(ctx, "")
	if err != nil || dep.Deployment.Revision != 3 || dep.Deployment.ConfigVersion != 9 {
		t.Fatalf("Deploy: %+v, err=%v", dep, err)
	}

	usage, err := c.GetUsage(ctx, "", 7)
	if err != nil || usage.TotalRequests != 1234 {
		t.Fatalf("GetUsage: %+v, err=%v", usage, err)
	}
}
