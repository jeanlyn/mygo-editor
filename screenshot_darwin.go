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
	return mode == CaptureRegionHide || mode == CaptureFullScreen || mode == CaptureDelayed
}

func useFullScreenSnipOverlay(mode CaptureMode) bool {
	return mode == CaptureRegion || mode == CaptureRegionHide
}

// overlayWindowRect uses WorkArea on macOS so a non-fullscreen always-on-top
// window aligns 1:1 with screencapture -R without being shifted by the menu bar.
func overlayWindowRect(disp mygo.Display) mygo.Rectangle {
	if disp.WorkArea.Width > 0 && disp.WorkArea.Height > 0 {
		return disp.WorkArea
	}
	return disp.Bounds
}

func captureScreenPlatform(mode CaptureMode, disp *mygo.Display) ([]byte, error) {
	tmpFile, err := os.CreateTemp("", "snapnote-shot-*.png")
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

	args := []string{"-x", "-t", "png"}
	if (mode == CaptureRegion || mode == CaptureRegionHide) && disp != nil {
		r := overlayWindowRect(*disp)
		if r.Width > 0 && r.Height > 0 {
			args = append(args, "-R", fmt.Sprintf("%d,%d,%d,%d", r.X, r.Y, r.Width, r.Height))
		}
	}
	args = append(args, tmpPath)

	cmd := exec.Command(bin, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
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
