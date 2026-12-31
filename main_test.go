package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestServeGameHTML(t *testing.T) {
	pinged := false
	savePath := filepath.Join(t.TempDir(), "save.json")
	h := newHandler(savePath, func() { pinged = true })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if !pinged {
		t.Fatalf("expected ping callback on GET /")
	}
	body, _ := io.ReadAll(rec.Body)
	s := string(body)
	if !strings.Contains(s, "Fúria de Esparta") || !strings.Contains(s, "<canvas") {
		t.Fatalf("embedded HTML missing expected title or canvas")
	}
}

func TestPingEndpoint(t *testing.T) {
	count := 0
	savePath := filepath.Join(t.TempDir(), "save.json")
	h := newHandler(savePath, func() { count++ })

	req := httptest.NewRequest(http.MethodPost, "/__ping", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
	if count != 1 {
		t.Fatalf("expected ping count 1, got %d", count)
	}
}

func TestSaveRoundtrip(t *testing.T) {
	savePath := filepath.Join(t.TempDir(), "nested", "save.json")
	h := newHandler(savePath, nil)

	// Missing save returns {}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/save", nil))
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "{}" {
		t.Fatalf("expected empty json {}, got %d %q", rec.Code, rec.Body.String())
	}

	payload := `{"gold":420,"bestTime":310,"upgrades":{"forca":2}}`
	postReq := httptest.NewRequest(http.MethodPost, "/api/save", bytes.NewBufferString(payload))
	postRec := httptest.NewRecorder()
	h.ServeHTTP(postRec, postReq)
	if postRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on POST /api/save, got %d", postRec.Code)
	}

	getRec := httptest.NewRecorder()
	h.ServeHTTP(getRec, httptest.NewRequest(http.MethodGet, "/api/save", nil))
	if getRec.Code != http.StatusOK || getRec.Body.String() != payload {
		t.Fatalf("expected roundtrip %q, got %d %q", payload, getRec.Code, getRec.Body.String())
	}
}
