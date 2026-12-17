package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthAndDemo(t *testing.T) {
	h := handler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"porta":12880`) {
		t.Fatalf("health %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "ara1288") {
		t.Fatalf("demo %d", rec.Code)
	}
}

func TestPlanEndpoint(t *testing.T) {
	h := handler()
	body := `{"reference":"2026-12-17","tasks":[{"title":"X","project":"P","kind":"invoice","due":"2026-12-01","amount":10}]}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(body)))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "overdue") {
		t.Fatalf("plan %d %s", rec.Code, rec.Body.String())
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/plan", strings.NewReader(`{}`)))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad plan %d", rec.Code)
	}
}
