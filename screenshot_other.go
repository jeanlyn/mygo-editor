//go:build !darwin && !windows && !linux

package main

import (
	"errors"

	"github.com/egoist/mygo"
)

func shouldHideWindowForCapture(mode CaptureMode) bool {
	return mode == CaptureRegionHide || mode == CaptureFullScreen || mode == CaptureDelayed
}

func useFullScreenSnipOverlay(_ CaptureMode) bool {
	return false
}

func overlayWindowRect(disp mygo.Display) mygo.Rectangle {
	return disp.Bounds
}

func captureScreenPlatform(_ CaptureMode, _ *mygo.Display) ([]byte, error) {
	return nil, errors.New("当前操作系统暂不支持内置截屏")
}
