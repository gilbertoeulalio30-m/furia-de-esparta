//go:build !windows

package main

func launchGameWindow(url, profileDir string) (<-chan struct{}, bool) {
	_ = url
	_ = profileDir
	done := make(chan struct{})
	close(done)
	return done, false
}
