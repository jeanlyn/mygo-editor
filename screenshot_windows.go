//go:build windows

package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/png"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/egoist/mygo"
)

var (
	winUser32 = syscall.NewLazyDLL("user32.dll")
	winGdi32  = syscall.NewLazyDLL("gdi32.dll")

	procGetSystemMetrics       = winUser32.NewProc("GetSystemMetrics")
	procGetMonitorInfoW        = winUser32.NewProc("GetMonitorInfoW")
	procGetDC                  = winUser32.NewProc("GetDC")
	procReleaseDC              = winUser32.NewProc("ReleaseDC")
	procCreateCompatibleDC     = winGdi32.NewProc("CreateCompatibleDC")
	procDeleteDC               = winGdi32.NewProc("DeleteDC")
	procCreateDIBSection       = winGdi32.NewProc("CreateDIBSection")
	procCreateCompatibleBitmap = winGdi32.NewProc("CreateCompatibleBitmap")
	procSelectObject           = winGdi32.NewProc("SelectObject")
	procDeleteObject           = winGdi32.NewProc("DeleteObject")
	procBitBlt                 = winGdi32.NewProc("BitBlt")
	procGetDIBits              = winGdi32.NewProc("GetDIBits")
	procGdiFlush               = winGdi32.NewProc("GdiFlush")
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

type winRect struct {
	Left, Top, Right, Bottom int32
}

type winMonitorInfo struct {
	CbSize    uint32
	RcMonitor winRect
	RcWork    winRect
	DwFlags   uint32
}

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

// On Windows, hide the editor briefly before grabbing the desktop in all modes
// so the editor never obscures what the user wants to capture.
func shouldHideWindowForCapture(_ CaptureMode) bool {
	return true
}

// useFullScreenSnipOverlay returns true for interactive region capture on
// Windows so users get a native 1:1 full-screen WeChat/Snipaste-style snipper
// directly over their real desktop instead of a shrunk modal window.
func useFullScreenSnipOverlay(mode CaptureMode) bool {
	return mode == CaptureRegion
}

func overlayWindowRect(disp mygo.Display) mygo.Rectangle {
	if disp.Bounds.Width > 0 && disp.Bounds.Height > 0 {
		return disp.Bounds
	}
	return disp.WorkArea
}

// captureScreenPlatform captures the target display (or virtual desktop) on
// Windows using pure-Go Win32 GDI (CreateDIBSection + BitBlt + GdiFlush).
func captureScreenPlatform(_ CaptureMode, disp *mygo.Display) ([]byte, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	var x, y, w, h int
	if disp != nil && disp.ID != 0 {
		var mi winMonitorInfo
		mi.CbSize = uint32(unsafe.Sizeof(mi))
		ok, _, _ := procGetMonitorInfoW.Call(uintptr(disp.ID), uintptr(unsafe.Pointer(&mi)))
		if ok != 0 {
			x = int(mi.RcMonitor.Left)
			y = int(mi.RcMonitor.Top)
			w = int(mi.RcMonitor.Right - mi.RcMonitor.Left)
			h = int(mi.RcMonitor.Bottom - mi.RcMonitor.Top)
		}
	}
	if w <= 0 || h <= 0 {
		x = int(int32(getSystemMetric(smXVirtualScreen)))
		y = int(int32(getSystemMetric(smYVirtualScreen)))
		w = int(int32(getSystemMetric(smCXVirtualScreen)))
		h = int(int32(getSystemMetric(smCYVirtualScreen)))
	}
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

	var bi bitmapInfo
	bi.BmiHeader.BiSize = uint32(unsafe.Sizeof(bi.BmiHeader))
	bi.BmiHeader.BiWidth = int32(w)
	bi.BmiHeader.BiHeight = -int32(h) // top-down DIB
	bi.BmiHeader.BiPlanes = 1
	bi.BmiHeader.BiBitCount = 32
	bi.BmiHeader.BiCompression = biRGB
	bi.BmiHeader.BiSizeImage = uint32(w * h * 4)

	// Primary path: CreateDIBSection gives direct access to 32-bit BGRA pixels.
	var bitsPtr unsafe.Pointer
	hbm, _, _ := procCreateDIBSection.Call(
		hdcScreen,
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bitsPtr)),
		0,
		0,
	)
	if hbm != 0 && bitsPtr != nil {
		defer procDeleteObject.Call(hbm)
		oldObj, _, _ := procSelectObject.Call(hdcMem, hbm)
		ok, err := bitBltScreen(hdcMem, hdcScreen, x, y, w, h)
		_, _, _ = procGdiFlush.Call()
		_, _, _ = procSelectObject.Call(hdcMem, oldObj)
		if !ok {
			return nil, fmt.Errorf("Windows 截屏失败 (BitBlt): %v", err)
		}
		raw := unsafe.Slice((*byte)(bitsPtr), w*h*4)
		return encodeBGRAAsPNG(raw, w, h)
	}

	// Fallback path: CreateCompatibleBitmap + BitBlt + deselect + GetDIBits.
	hbmCompat, _, _ := procCreateCompatibleBitmap.Call(hdcScreen, uintptr(w), uintptr(h))
	if hbmCompat == 0 {
		return nil, errors.New("无法创建兼容位图 (CreateCompatibleBitmap)")
	}
	defer procDeleteObject.Call(hbmCompat)

	oldObj, _, _ := procSelectObject.Call(hdcMem, hbmCompat)
	ok, err := bitBltScreen(hdcMem, hdcScreen, x, y, w, h)
	_, _, _ = procSelectObject.Call(hdcMem, oldObj) // Must deselect before GetDIBits!
	if !ok {
		return nil, fmt.Errorf("Windows 截屏失败 (BitBlt): %v", err)
	}

	raw := make([]byte, w*h*4)
	lines, _, err := procGetDIBits.Call(
		hdcScreen,
		hbmCompat,
		0,
		uintptr(h),
		uintptr(unsafe.Pointer(&raw[0])),
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors,
	)
	if lines == 0 {
		return nil, fmt.Errorf("读取屏幕像素失败 (GetDIBits): %v", err)
	}
	return encodeBGRAAsPNG(raw, w, h)
}

func bitBltScreen(hdcMem, hdcScreen uintptr, x, y, w, h int) (bool, error) {
	ok, _, err := procBitBlt.Call(
		hdcMem, 0, 0, uintptr(w), uintptr(h),
		hdcScreen, uintptr(int32(x)), uintptr(int32(y)),
		srccopy|captureBlt,
	)
	if ok != 0 {
		return true, nil
	}
	// Some virtual/RDP display drivers reject CAPTUREBLT; retry with plain SRCCOPY.
	ok, _, err = procBitBlt.Call(
		hdcMem, 0, 0, uintptr(w), uintptr(h),
		hdcScreen, uintptr(int32(x)), uintptr(int32(y)),
		srccopy,
	)
	return ok != 0, err
}

func encodeBGRAAsPNG(raw []byte, w, h int) ([]byte, error) {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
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
