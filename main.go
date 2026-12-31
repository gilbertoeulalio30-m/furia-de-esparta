package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

//go:embed furia_de_esparta.html
var gameHTML []byte

const maxSaveBytes = 64 * 1024

type lifecycleState struct {
	mu       sync.Mutex
	seenPing bool
	lastPing time.Time
	byeAt    time.Time
}

func (lc *lifecycleState) MarkPing(now time.Time) {
	lc.mu.Lock()
	lc.seenPing = true
	lc.lastPing = now
	lc.byeAt = time.Time{}
	lc.mu.Unlock()
}

func (lc *lifecycleState) MarkBye(now time.Time) {
	lc.mu.Lock()
	lc.byeAt = now
	lc.mu.Unlock()
}

func (lc *lifecycleState) Snapshot() (seenPing bool, lastPing, byeAt time.Time) {
	lc.mu.Lock()
	seenPing = lc.seenPing
	lastPing = lc.lastPing
	byeAt = lc.byeAt
	lc.mu.Unlock()
	return
}

func resolveDataDir() string {
	if appData := os.Getenv("APPDATA"); appData != "" {
		return filepath.Join(appData, "FuriaDeEsparta")
	}
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		return filepath.Join(cfg, "FuriaDeEsparta")
	}
	return filepath.Join(os.TempDir(), "FuriaDeEsparta")
}

func newHandler(savePath string, onPing func(), onBye func()) http.Handler {
	var saveMu sync.Mutex
	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if onPing != nil {
			onPing()
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(gameHTML)
	})

	mux.HandleFunc("/__ping", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if onPing != nil {
			onPing()
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("/__bye", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if onBye != nil {
			onBye()
		}
		w.WriteHeader(http.StatusNoContent)
	})

	mux.HandleFunc("/api/save", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			saveMu.Lock()
			data, err := os.ReadFile(savePath)
			saveMu.Unlock()
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.Header().Set("Cache-Control", "no-store")
			if err != nil || len(data) == 0 || !json.Valid(data) {
				_, _ = w.Write([]byte("{}"))
				return
			}
			_, _ = w.Write(data)

		case http.MethodPost:
			limited := io.LimitReader(r.Body, maxSaveBytes+1)
			body, err := io.ReadAll(limited)
			if err != nil {
				http.Error(w, "read error", http.StatusBadRequest)
				return
			}
			if len(body) > maxSaveBytes {
				http.Error(w, "save too large", http.StatusRequestEntityTooLarge)
				return
			}
			if !json.Valid(body) {
				http.Error(w, "invalid json", http.StatusBadRequest)
				return
			}
			saveMu.Lock()
			dir := filepath.Dir(savePath)
			if mkErr := os.MkdirAll(dir, 0o755); mkErr == nil {
				tmpPath := savePath + ".tmp"
				if wrErr := os.WriteFile(tmpPath, body, 0o600); wrErr == nil {
					_ = os.Rename(tmpPath, savePath)
				}
			}
			saveMu.Unlock()
			w.WriteHeader(http.StatusNoContent)

		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	return mux
}

// waitForShutdown blocks until the game window cleanly closes, times out, or
// fails to connect. Early launcher exits (common with Edge Startup Boost or
// multi-process handoff on Windows) are intentionally ignored.
func waitForShutdown(
	lc *lifecycleState,
	doneCh <-chan struct{},
	checkInterval, startupGrace, idleTimeout, byeGrace, minDoneAge time.Duration,
) {
	startedAt := time.Now()
	var procExitedAt time.Time

	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()

	for {
		select {
		case _, ok := <-doneCh:
			if !ok || true {
				if procExitedAt.IsZero() {
					procExitedAt = time.Now()
				}
				doneCh = nil
			}
		case now := <-ticker.C:
			seenPing, lastPing, byeAt := lc.Snapshot()

			if !byeAt.IsZero() && now.Sub(byeAt) >= byeGrace && !lastPing.After(byeAt) {
				return
			}

			if seenPing && !procExitedAt.IsZero() &&
				procExitedAt.Sub(startedAt) >= minDoneAge &&
				now.Sub(procExitedAt) >= byeGrace &&
				!lastPing.After(procExitedAt) {
				return
			}

			if seenPing && now.Sub(lastPing) >= idleTimeout {
				return
			}

			if !seenPing && now.Sub(startedAt) >= startupGrace {
				return
			}
		}
	}
}

func listenLocal() (net.Listener, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:47821")
	if err == nil {
		return ln, nil
	}
	return net.Listen("tcp", "127.0.0.1:0")
}

func main() {
	dataDir := resolveDataDir()
	_ = os.MkdirAll(dataDir, 0o755)
	savePath := filepath.Join(dataDir, "save.json")
	profileDir := filepath.Join(dataDir, "profile")

	lc := &lifecycleState{}

	ln, err := listenLocal()
	if err != nil {
		return
	}
	defer ln.Close()

	srv := &http.Server{
		Handler: newHandler(
			savePath,
			func() { lc.MarkPing(time.Now()) },
			func() { lc.MarkBye(time.Now()) },
		),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		_ = srv.Serve(ln)
	}()

	url := "http://" + ln.Addr().String() + "/"
	doneCh := launchGameWindow(url, profileDir)

	waitForShutdown(
		lc,
		doneCh,
		500*time.Millisecond,
		90*time.Second,
		15*time.Second,
		2500*time.Millisecond,
		3*time.Second,
	)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
