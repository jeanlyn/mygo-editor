//go:build linux

package main

import (
	"errors"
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

func overlayWindowRect(disp mygo.Display) mygo.Rectangle {
	if disp.Bounds.Width > 0 && disp.Bounds.Height > 0 {
		return disp.Bounds
	}
	return disp.WorkArea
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

	if (mode == CaptureRegion || mode == CaptureRegionHide) && disp != nil {
		r := overlayWindowRect(*disp)
		if ok, err := tryLinuxGeometryCapture(r, tmpPath); ok {
			if err != nil {
				return nil, err
			}
			return readTempShot(tmpPath)
		}
	}

	if ok, err := tryLinuxFullCapture(tmpPath); ok {
		if err != nil {
			return nil, err
		}
		return readTempShot(tmpPath)
	}
	return nil, errors.New("未找到可用的 Linux 截图工具；请安装 grim、gnome-screenshot、xfce4-screenshooter、scrot 或 imagemagick")
}

// tryLinuxGeometryCapture captures only the target display when grim (Wayland)
// or ImageMagick import (X11) supports explicit geometry so multi-monitor 1:1
// overlays align cleanly.
func tryLinuxGeometryCapture(r mygo.Rectangle, outPath string) (bool, error) {
	if r.Width <= 0 || r.Height <= 0 {
		return false, nil
	}
	if p, err := exec.LookPath("grim"); err == nil {
		geom := fmt.Sprintf("%d,%d %dx%d", r.X, r.Y, r.Width, r.Height)
		if out, err := exec.Command(p, "-g", geom, outPath).CombinedOutput(); err != nil {
			return true, fmt.Errorf("grim 截图失败: %v (%s)", err, string(out))
		}
		return true, nil
	}
	if p, err := exec.LookPath("import"); err == nil {
		crop := fmt.Sprintf("%dx%d+%d+%d", r.Width, r.Height, r.X, r.Y)
		if out, err := exec.Command(p, "-window", "root", "-crop", crop, outPath).CombinedOutput(); err != nil {
			return true, fmt.Errorf("import 截图失败: %v (%s)", err, string(out))
		}
		return true, nil
	}
	return false, nil
}

func tryLinuxFullCapture(outPath string) (bool, error) {
	type tool struct {
		bin  string
		args []string
	}
	tools := []tool{
		{"grim", []string{outPath}},
		{"gnome-screenshot", []string{"-f", outPath}},
		{"xfce4-screenshooter", []string{"-f", "-s", outPath}},
		{"scrot", []string{outPath}},
		{"import", []string{"-window", "root", outPath}},
	}
	for _, t := range tools {
		if p, err := exec.LookPath(t.bin); err == nil {
			if out, err := exec.Command(p, t.args...).CombinedOutput(); err != nil {
				return true, fmt.Errorf("%s 截屏失败: %v (%s)", t.bin, err, string(out))
			}
			return true, nil
		}
	}
	return false, nil
}

func readTempShot(tmpPath string) ([]byte, error) {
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
