package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestServeGameHTML(t *testing.T) {
	pinged := false
	savePath := filepath.Join(t.TempDir(), "save.json")
	h := newHandler(savePath, func() { pinged = true }, nil)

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
	h := newHandler(savePath, func() { count++ }, nil)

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

func TestByeEndpoint(t *testing.T) {
	byeCount := 0
	savePath := filepath.Join(t.TempDir(), "save.json")
	h := newHandler(savePath, nil, func() { byeCount++ })

	req := httptest.NewRequest(http.MethodPost, "/__bye", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d", rec.Code)
	}
	if byeCount != 1 {
		t.Fatalf("expected bye count 1, got %d", byeCount)
	}
}

func TestSaveRoundtrip(t *testing.T) {
	savePath := filepath.Join(t.TempDir(), "nested", "save.json")
	h := newHandler(savePath, nil, nil)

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

func TestWaitForShutdown_IgnoresEarlyBrowserExit(t *testing.T) {
	lc := &lifecycleState{}
	doneCh := make(chan struct{})
	close(doneCh) // Simulates Edge Startup Boost / handoff exiting immediately

	exited := make(chan struct{})
	go func() {
		waitForShutdown(lc, doneCh, 15*time.Millisecond, 10*time.Second, 5*time.Second, 60*time.Millisecond, 300*time.Millisecond)
		close(exited)
	}()

	// Must remain alive even though doneCh closed immediately
	select {
	case <-exited:
		t.Fatalf("waitForShutdown exited prematurely on early browser launcher exit")
	case <-time.After(140 * time.Millisecond):
	}

	// Browser finishes loading and sends pings, then user closes the window
	lc.MarkPing(time.Now())
	select {
	case <-exited:
		t.Fatalf("waitForShutdown exited while active client was connected")
	case <-time.After(100 * time.Millisecond):
	}

	lc.MarkBye(time.Now())
	select {
	case <-exited:
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("waitForShutdown did not exit after client /__bye")
	}
}

func TestWaitForShutdown_SurvivesReloadAfterBye(t *testing.T) {
	lc := &lifecycleState{}
	lc.MarkPing(time.Now())

	exited := make(chan struct{})
	go func() {
		waitForShutdown(lc, nil, 15*time.Millisecond, 10*time.Second, 5*time.Second, 120*time.Millisecond, 100*time.Millisecond)
		close(exited)
	}()

	// User hits F5: /__bye arrives followed quickly by /__ping from the reloaded page
	lc.MarkBye(time.Now())
	time.Sleep(40 * time.Millisecond)
	lc.MarkPing(time.Now())

	select {
	case <-exited:
		t.Fatalf("waitForShutdown exited despite reload ping canceling bye")
	case <-time.After(220 * time.Millisecond):
	}

	// Cleanly shut down
	lc.MarkBye(time.Now())
	select {
	case <-exited:
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("waitForShutdown did not exit on final bye")
	}
}

func TestWaitForShutdown_ExitsOnIdleTimeout(t *testing.T) {
	lc := &lifecycleState{}
	lc.MarkPing(time.Now())

	exited := make(chan struct{})
	go func() {
		waitForShutdown(lc, nil, 15*time.Millisecond, 10*time.Second, 100*time.Millisecond, 100*time.Millisecond, 100*time.Millisecond)
		close(exited)
	}()

	select {
	case <-exited:
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("waitForShutdown did not exit after idle timeout")
	}
}
