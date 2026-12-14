//go:build !darwin && !windows && !linux

package main

import "errors"

func shouldHideWindowForCapture(mode CaptureMode) bool {
	return mode == CaptureFullScreen || mode == CaptureDelayed
}

func captureScreenPlatform(_ CaptureMode) ([]byte, error) {
	return nil, errors.New("当前操作系统暂不支持内置截屏")
}
