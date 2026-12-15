//go:build darwin

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/egoist/mygo"
)

func shouldHideWindowForCapture(mode CaptureMode) bool {
	return mode == CaptureFullScreen || mode == CaptureDelayed
}

func useFullScreenSnipOverlay(_ CaptureMode) bool {
	return false
}

func captureScreenPlatform(mode CaptureMode, _ *mygo.Display) ([]byte, error) {
	tmpFile, err := os.CreateTemp("", "mygo-shot-*.png")
	if err != nil {
		return nil, err
	}
	tmpPath := tmpFile.Name()
	_ = tmpFile.Close()
	_ = os.Remove(tmpPath)
	defer os.Remove(tmpPath)

	bin := "/usr/sbin/screencapture"
	if _, err := os.Stat(bin); err != nil {
		if found, lerr := exec.LookPath("screencapture"); lerr == nil {
			bin = found
		}
	}

	var args []string
	switch mode {
	case CaptureRegion:
		// Interactive selection (-i) without sound (-x) in PNG format.
		args = []string{"-i", "-x", "-t", "png", tmpPath}
	default:
		args = []string{"-x", "-t", "png", tmpPath}
	}

	cmd := exec.Command(bin, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		// On macOS, pressing Esc during interactive capture can exit with non-zero
		// or leave no file behind.
		if _, statErr := os.Stat(tmpPath); os.IsNotExist(statErr) {
			return nil, ErrCaptureCanceled
		}
		return nil, fmt.Errorf("macOS 截图失败: %v (%s)", err, string(out))
	}

	data, err := os.ReadFile(filepath.Clean(tmpPath))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrCaptureCanceled
		}
		return nil, err
	}
	if len(data) == 0 {
		return nil, ErrCaptureCanceled
	}
	return data, nil
}
