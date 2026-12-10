//go:build !windows

package main

import "fmt"

func captureJPEG(quality int) ([]byte, int, int, error) {
	return nil, 0, 0, fmt.Errorf("screen capture sirf Windows par hai")
}
func applyInput(ev map[string]any) {}
