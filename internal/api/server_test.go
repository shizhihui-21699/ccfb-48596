package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"aquarium-advisor/internal/advisor"
	"aquarium-advisor/internal/api"
)

func TestCatalogEndpoint(t *testing.T) {
	srv := api.New(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/catalog", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var cat struct {
		Count   int `json:"count"`
		Species []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"species"`
		Media []any `json:"media"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &cat); err != nil {
		t.Fatal(err)
	}
	if cat.Count < 30 || len(cat.Species) != cat.Count {
		t.Fatalf("品种数量异常 count=%d len=%d", cat.Count, len(cat.Species))
	}
	if len(cat.Media) < 6 {
		t.Fatalf("滤材数量异常: %d", len(cat.Media))
	}
}

func TestPlanEndpointConflict(t *testing.T) {
	srv := api.New(nil)
	body := `{
		"tank": {"lengthCm":120,"widthCm":50,"heightCm":60},
		"mediaIds": ["ceramic","bacteria_house"],
		"wishlist": [
			{"speciesId":"arowana","star":true},
			{"speciesId":"neon"}
		]
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/plan", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	var plan advisor.PlanResult
	if err := json.Unmarshal(rec.Body.Bytes(), &plan); err != nil {
		t.Fatal(err)
	}
	if !plan.OK {
		t.Fatalf("方案应可行: blockers=%v", plan.Blockers)
	}
	if plan.StarID != "arowana" || len(plan.Combo) != 1 || plan.Combo[0].Species.ID != "arowana" {
		t.Fatalf("银龙应单独保留: %+v", plan.Combo)
	}
	if len(plan.Dropped) != 1 || plan.Dropped[0].Code != "predation" {
		t.Fatalf("红绿灯应被捕食淘汰: %+v", plan.Dropped)
	}
}

func TestPlanEndpointBadRequest(t *testing.T) {
	srv := api.New(nil)
	body := `{"tank":{"lengthCm":0,"widthCm":30,"heightCm":30},"mediaIds":[],"wishlist":[{"speciesId":"neon"}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/plan", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("非法尺寸应 400, got %d", rec.Code)
	}
}

func TestHealthEndpoint(t *testing.T) {
	srv := api.New(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != 200 || !bytes.Contains(rec.Body.Bytes(), []byte(`"ok":true`)) {
		t.Fatalf("health 异常: %d %s", rec.Code, rec.Body.String())
	}
}
