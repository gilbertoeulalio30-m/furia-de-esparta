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

func resolveDataDir() string {
	if appData := os.Getenv("APPDATA"); appData != "" {
		return filepath.Join(appData, "FuriaDeEsparta")
	}
	if cfg, err := os.UserConfigDir(); err == nil && cfg != "" {
		return filepath.Join(cfg, "FuriaDeEsparta")
	}
	return filepath.Join(os.TempDir(), "FuriaDeEsparta")
}

func newHandler(savePath string, onPing func()) http.Handler {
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

	var mu sync.Mutex
	seenPing := false
	lastPing := time.Now()
	onPing := func() {
		mu.Lock()
		seenPing = true
		lastPing = time.Now()
		mu.Unlock()
	}

	ln, err := listenLocal()
	if err != nil {
		return
	}
	defer ln.Close()

	srv := &http.Server{
		Handler:           newHandler(savePath, onPing),
		ReadHeaderTimeout: 5 * time.Second,
	}
	go func() {
		_ = srv.Serve(ln)
	}()

	url := "http://" + ln.Addr().String() + "/"
	doneCh, waited := launchGameWindow(url, profileDir)

	if waited {
		<-doneCh
	} else {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		startedAt := time.Now()
		for range ticker.C {
			mu.Lock()
			seen := seenPing
			idle := time.Since(lastPing)
			mu.Unlock()
			if seen && idle > 20*time.Second {
				break
			}
			if !seen && time.Since(startedAt) > 60*time.Second {
				break
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
