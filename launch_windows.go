//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
)

func findChromiumBrowser() string {
	candidates := []string{}
	pf86 := os.Getenv("ProgramFiles(x86)")
	pf := os.Getenv("ProgramFiles")
	local := os.Getenv("LocalAppData")

	if pf86 != "" {
		candidates = append(candidates, filepath.Join(pf86, "Microsoft", "Edge", "Application", "msedge.exe"))
	}
	if pf != "" {
		candidates = append(candidates,
			filepath.Join(pf, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(pf, "Google", "Chrome", "Application", "chrome.exe"),
		)
	}
	if local != "" {
		candidates = append(candidates,
			filepath.Join(local, "Microsoft", "Edge", "Application", "msedge.exe"),
			filepath.Join(local, "Google", "Chrome", "Application", "chrome.exe"),
		)
	}
	if pf86 != "" {
		candidates = append(candidates, filepath.Join(pf86, "Google", "Chrome", "Application", "chrome.exe"))
	}

	for _, c := range candidates {
		if info, err := os.Stat(c); err == nil && !info.IsDir() {
			return c
		}
	}
	for _, name := range []string{"msedge.exe", "chrome.exe"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	return ""
}

func launchGameWindow(url, profileDir string) <-chan struct{} {
	if browser := findChromiumBrowser(); browser != "" {
		_ = os.MkdirAll(profileDir, 0o755)
		cmd := exec.Command(
			browser,
			"--app="+url,
			"--new-window",
			"--disable-features=msEdgeStartupBoost",
			"--window-size=1280,760",
			"--user-data-dir="+profileDir,
			"--no-first-run",
			"--no-default-browser-check",
		)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		if err := cmd.Start(); err == nil {
			done := make(chan struct{})
			go func() {
				_ = cmd.Wait()
				close(done)
			}()
			return done
		}
	}

	fallback := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	fallback.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	_ = fallback.Start()
	return nil
}
