//go:build windows

package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"syscall"
	"unsafe"
)

var (
	user32                 = syscall.NewLazyDLL("user32.dll")
	gdi32                  = syscall.NewLazyDLL("gdi32.dll")
	getDC                  = user32.NewProc("GetDC")
	releaseDC              = user32.NewProc("ReleaseDC")
	getSystemMetrics       = user32.NewProc("GetSystemMetrics")
	createCompatibleDC     = gdi32.NewProc("CreateCompatibleDC")
	createCompatibleBitmap = gdi32.NewProc("CreateCompatibleBitmap")
	selectObject           = gdi32.NewProc("SelectObject")
	bitBlt                 = gdi32.NewProc("BitBlt")
	getDIBits              = gdi32.NewProc("GetDIBits")
	deleteObject           = gdi32.NewProc("DeleteObject")
	deleteDC               = gdi32.NewProc("DeleteDC")
	setCursorPos           = user32.NewProc("SetCursorPos")
	mouseEvent             = user32.NewProc("mouse_event")
	keybdEvent             = user32.NewProc("keybd_event")
)

const srccopy = 0x00CC0020 | 0x40000000 // SRCCOPY|CAPTUREBLT

type bitmapInfoHeader struct {
	Size, Width, Height                                         int32
	Planes, BitCount                                            uint16
	Compression, SizeImage, XPels, YPels, ClrUsed, ClrImportant int32
}

func screenSize() (int, int) {
	w, _, _ := getSystemMetrics.Call(0)
	h, _, _ := getSystemMetrics.Call(1)
	return int(w), int(h)
}

func captureJPEG(quality int) ([]byte, int, int, error) {
	w, h := screenSize()
	if w <= 0 || h <= 0 {
		return nil, 0, 0, fmt.Errorf("screen size nahi mila")
	}
	hdc, _, _ := getDC.Call(0)
	if hdc == 0 {
		return nil, 0, 0, fmt.Errorf("GetDC fail")
	}
	defer releaseDC.Call(0, hdc)
	memDC, _, _ := createCompatibleDC.Call(hdc)
	bmp, _, _ := createCompatibleBitmap.Call(hdc, uintptr(w), uintptr(h))
	old, _, _ := selectObject.Call(memDC, bmp)
	bitBlt.Call(memDC, 0, 0, uintptr(w), uintptr(h), hdc, 0, 0, srccopy)
	selectObject.Call(memDC, old)

	bi := bitmapInfoHeader{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, BitCount: 32}
	buf := make([]byte, w*h*4)
	getDIBits.Call(hdc, bmp, 0, uintptr(h), uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&bi)), 0)
	deleteObject.Call(bmp)
	deleteDC.Call(memDC)

	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := 0; i < w*h; i++ {
		img.Pix[i*4+0] = buf[i*4+2]
		img.Pix[i*4+1] = buf[i*4+1]
		img.Pix[i*4+2] = buf[i*4+0]
		img.Pix[i*4+3] = 255
	}
	// Downscale to max 1600 wide: full-res frames are slow to upload and can
	// hit PHP post limits, leaving the viewer with no screen.
	if w > 1600 {
		nw, nh := 1600, h*1600/w
		small := image.NewRGBA(image.Rect(0, 0, nw, nh))
		for y := 0; y < nh; y++ {
			for x := 0; x < nw; x++ {
				si := ((y*h/nh)*w + x*w/nw) * 4
				di := (y*nw + x) * 4
				copy(small.Pix[di:di+4], img.Pix[si:si+4])
			}
		}
		img = small
	}
	var out bytes.Buffer
	if err := jpeg.Encode(&out, img, &jpeg.Options{Quality: quality}); err != nil {
		return nil, 0, 0, err
	}
	return out.Bytes(), w, h, nil
}

func applyInput(ev map[string]any) {
	w, h := screenSize()
	typ, _ := ev["type"].(string)
	xf, _ := ev["x"].(float64)
	yf, _ := ev["y"].(float64)
	if typ == "move" || typ == "down" || typ == "up" {
		setCursorPos.Call(uintptr(xf*float64(w)), uintptr(yf*float64(h)))
	}
	btn, _ := ev["button"].(float64)
	switch typ {
	case "down", "up":
		var flag uintptr
		switch int(btn) {
		case 2:
			flag = 0x0008
			if typ == "up" {
				flag = 0x0010
			}
		case 1:
			flag = 0x0020
			if typ == "up" {
				flag = 0x0040
			}
		default:
			flag = 0x0002
			if typ == "up" {
				flag = 0x0004
			}
		}
		mouseEvent.Call(flag, 0, 0, 0, 0)
	case "wheel":
		delta, _ := ev["delta"].(float64)
		d := int32(-delta)
		mouseEvent.Call(0x0800, 0, 0, uintptr(uint32(d)), 0)
	case "key":
		key, _ := ev["key"].(string)
		down, _ := ev["down"].(bool)
		vk := vkCode(key)
		if vk == 0 {
			return
		}
		var flags uintptr
		if !down {
			flags = 0x0002
		}
		keybdEvent.Call(uintptr(vk), 0, flags, 0)
	}
}

func vkCode(key string) byte {
	if len(key) == 1 {
		c := key[0]
		if c >= 'a' && c <= 'z' {
			return c - 32
		}
		return c
	}
	m := map[string]byte{
		"Enter": 0x0D, "Backspace": 0x08, "Tab": 0x09, "Escape": 0x1B,
		" ": 0x20, "Spacebar": 0x20, "Delete": 0x2E, "Insert": 0x2D,
		"Home": 0x24, "End": 0x23, "PageUp": 0x21, "PageDown": 0x22,
		"ArrowLeft": 0x25, "ArrowUp": 0x26, "ArrowRight": 0x27, "ArrowDown": 0x28,
		"Shift": 0x10, "Control": 0x11, "Alt": 0x12, "Meta": 0x5B,
		"CapsLock": 0x14, "F1": 0x70, "F2": 0x71, "F3": 0x72, "F4": 0x73,
		"F5": 0x74, "F6": 0x75, "F7": 0x76, "F8": 0x77, "F9": 0x78,
		"F10": 0x79, "F11": 0x7A, "F12": 0x7B,
	}
	return m[key]
}
