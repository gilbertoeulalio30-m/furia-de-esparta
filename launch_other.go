//go:build !windows

package main

func launchGameWindow(url, profileDir string) <-chan struct{} {
	_ = url
	_ = profileDir
	return nil
}
