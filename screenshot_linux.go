//go:build linux

package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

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

	if mode == CaptureRegion {
		if ok, err := tryLinuxRegionCapture(tmpPath); ok {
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
	return nil, errors.New("未找到可用的 Linux 截图工具；请安装 grim(+slurp)、gnome-screenshot、scrot 或 imagemagick")
}

func tryLinuxRegionCapture(outPath string) (bool, error) {
	// Wayland: grim + slurp
	if grim, err := exec.LookPath("grim"); err == nil {
		if slurp, err := exec.LookPath("slurp"); err == nil {
			geomBytes, err := exec.Command(slurp).Output()
			if err != nil {
				return true, ErrCaptureCanceled
			}
			geom := strings.TrimSpace(string(geomBytes))
			if geom == "" {
				return true, ErrCaptureCanceled
			}
			if out, err := exec.Command(grim, "-g", geom, outPath).CombinedOutput(); err != nil {
				return true, fmt.Errorf("grim 截图失败: %v (%s)", err, string(out))
			}
			return true, nil
		}
	}
	type tool struct {
		bin  string
		args []string
	}
	tools := []tool{
		{"gnome-screenshot", []string{"-a", "-f", outPath}},
		{"xfce4-screenshooter", []string{"-r", "-s", outPath}},
		{"scrot", []string{"-s", outPath}},
		{"import", []string{outPath}},
	}
	for _, t := range tools {
		if p, err := exec.LookPath(t.bin); err == nil {
			if err := exec.Command(p, t.args...).Run(); err != nil {
				if _, stErr := os.Stat(outPath); os.IsNotExist(stErr) {
					return true, ErrCaptureCanceled
				}
				return true, fmt.Errorf("%s 截图失败: %w", t.bin, err)
			}
			return true, nil
		}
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
				return true, fmt.Errorf("%s 全屏截图失败: %v (%s)", t.bin, err, string(out))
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
