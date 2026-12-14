//go:build windows

package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"syscall"
	"unsafe"
)

var (
	winUser32 = syscall.NewLazyDLL("user32.dll")
	winGdi32  = syscall.NewLazyDLL("gdi32.dll")

	procGetSystemMetrics       = winUser32.NewProc("GetSystemMetrics")
	procGetDC                  = winUser32.NewProc("GetDC")
	procReleaseDC              = winUser32.NewProc("ReleaseDC")
	procCreateCompatibleDC     = winGdi32.NewProc("CreateCompatibleDC")
	procDeleteDC               = winGdi32.NewProc("DeleteDC")
	procCreateCompatibleBitmap = winGdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = winGdi32.NewProc("SelectObject")
	procDeleteObject           = winGdi32.NewProc("DeleteObject")
	procBitBlt                 = winGdi32.NewProc("BitBlt")
	procGetDIBits              = winGdi32.NewProc("GetDIBits")
)

const (
	smCXScreen        = 0
	smCYScreen        = 1
	smXVirtualScreen  = 76
	smYVirtualScreen  = 77
	smCXVirtualScreen = 78
	smCYVirtualScreen = 79
	srccopy           = 0x00CC0020
	captureBlt        = 0x40000000
	dibRGBColors      = 0
	biRGB             = 0
)

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	BmiHeader bitmapInfoHeader
	BmiColors [1]uint32
}

// captureScreenPlatform captures the Windows desktop using pure-Go Win32 GDI
// (zero CGO, zero external dependencies, works in locked-down environments).
// Interactive region selection is handled cleanly by the built-in Crop Studio.
func captureScreenPlatform(_ CaptureMode) ([]byte, error) {
	x := int(int32(getSystemMetric(smXVirtualScreen)))
	y := int(int32(getSystemMetric(smYVirtualScreen)))
	w := int(int32(getSystemMetric(smCXVirtualScreen)))
	h := int(int32(getSystemMetric(smCYVirtualScreen)))
	if w <= 0 || h <= 0 {
		x, y = 0, 0
		w = int(int32(getSystemMetric(smCXScreen)))
		h = int(int32(getSystemMetric(smCYScreen)))
	}
	if w <= 0 || h <= 0 {
		return nil, errors.New("无法获取 Windows 屏幕分辨率")
	}

	hdcScreen, _, _ := procGetDC.Call(0)
	if hdcScreen == 0 {
		return nil, errors.New("无法获取桌面设备上下文 (GetDC)")
	}
	defer procReleaseDC.Call(0, hdcScreen)

	hdcMem, _, _ := procCreateCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return nil, errors.New("无法创建内存绘图上下文 (CreateCompatibleDC)")
	}
	defer procDeleteDC.Call(hdcMem)

	hbm, _, _ := procCreateCompatibleBitmap.Call(hdcScreen, uintptr(w), uintptr(h))
	if hbm == 0 {
		return nil, errors.New("无法创建兼容位图 (CreateCompatibleBitmap)")
	}
	defer procDeleteObject.Call(hbm)

	oldObj, _, _ := procSelectObject.Call(hdcMem, hbm)
	defer procSelectObject.Call(hdcMem, oldObj)

	ok, _, err := procBitBlt.Call(
		hdcMem, 0, 0, uintptr(w), uintptr(h),
		hdcScreen, uintptr(x), uintptr(y),
		srccopy|captureBlt,
	)
	if ok == 0 {
		return nil, fmt.Errorf("Windows 截屏失败 (BitBlt): %v", err)
	}

	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bi.BmiHeader))
	bi.BmiHeader.BiWidth = int32(w)
	bi.BmiHeader.BiHeight = -int32(h) // top-down DIB
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32
	bi.BmiHeader.BiCompression = biRGB

	raw := make([]byte, w*h*4)
	lines, _, err := procGetDIBits.Call(
		hdcMem,
		hbm,
		0,
		uintptr(h),
		uintptr(unsafe.Pointer(&raw[0])),
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors,
	)
	if lines == 0 {
		return nil, fmt.Errorf("读取屏幕像素失败 (GetDIBits): %v", err)
	}

	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	// Convert BGRA -> RGBA (opaque).
	dst := img.Pix
	for i := 0; i < len(raw); i += 4 {
		dst[i+0] = raw[i+2]
		dst[i+1] = raw[i+1]
		dst[i+2] = raw[i+0]
		dst[i+3] = 255
	}

	var out bytes.Buffer
	if err := png.Encode(&out, img); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func getSystemMetric(index uintptr) uintptr {
	r, _, _ := procGetSystemMetrics.Call(index)
	return r
}
