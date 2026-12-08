package main

import (
	"syscall"
	"unsafe"
)

var resultWindow uintptr
var resultAccent uintptr
var resultTitle, resultBody string
var resultClass *uint16

// Owned result window: standard keyboard-accessible button, custom paint.
func showResult(title, body string, flags uintptr) {
	if resultWindow != 0 {
		return
	}
	resultTitle, resultBody = title, body
	resultAccent = color(22, 163, 74)
	if flags == 0x30 {
		resultAccent = color(217, 119, 6)
	}
	if resultClass == nil {
		resultClass, _ = syscall.UTF16PtrFromString("WinRescue360Result")
		c := wc{size: uint32(unsafe.Sizeof(wc{})), proc: syscall.NewCallback(resultProc), instance: inst, cursor: call(user, "LoadCursorW", 0, 32512), brush: surfaceBrush(), name: uintptr(unsafe.Pointer(resultClass))}
		if call(user, "RegisterClassExW", uintptr(unsafe.Pointer(&c))) == 0 {
			resultClass = nil
			msg(body, flags)
			return
		}
	}
	var r rect
	call(user, "GetWindowRect", win, uintptr(unsafe.Pointer(&r)))
	const width = 500
	const height = 285
	resultWindow = call(user, "CreateWindowExW", 0x1|0x80, uintptr(unsafe.Pointer(resultClass)), u("WinRescue360"), 0x80C80000, uintptr(int(r.Left+r.Right)/2-width/2), uintptr(int(r.Top+r.Bottom)/2-height/2), width, height, win, 0, inst, 0)
	if resultWindow == 0 {
		msg(body, flags)
		return
	}
	b := call(user, "CreateWindowExW", 0, u("BUTTON"), u("OK"), 0x5001000B, 22, 191, 440, 43, resultWindow, 101, inst, 0)
	if b == 0 {
		call(user, "DestroyWindow", resultWindow)
		msg(body, flags)
		return
	}
	call(user, "EnableWindow", win, 0)
	call(user, "ShowWindow", resultWindow, 1)
	call(user, "SetFocus", b)
	call(user, "UpdateWindow", resultWindow)
}
func resultProc(h uintptr, m uint32, w, l uintptr) uintptr {
	switch m {
	case 0xF:
		var ps struct {
			DC              uintptr
			Erase           int32
			R               rect
			Restore, Update int32
			Reserved        [32]byte
		}
		dc := call(user, "BeginPaint", h, uintptr(unsafe.Pointer(&ps)))
		var r rect
		call(user, "GetClientRect", h, uintptr(unsafe.Pointer(&r)))
		fill(dc, r, themeSurface())
		call(gdi, "SetBkMode", dc, 1)
		call(gdi, "SetTextColor", dc, resultAccent)
		call(gdi, "SelectObject", dc, titleFont)
		icon := "✓"
		if resultAccent == color(217, 119, 6) {
			icon = "⚠"
		}
		a := rect{0, 12, r.Right, 51}
		call(user, "DrawTextW", dc, u(icon), ^uintptr(0), uintptr(unsafe.Pointer(&a)), 0x25)
		call(gdi, "SetTextColor", dc, themeText())
		call(gdi, "SelectObject", dc, boldFont)
		a = rect{16, 58, r.Right - 16, 90}
		call(user, "DrawTextW", dc, u(resultTitle), ^uintptr(0), uintptr(unsafe.Pointer(&a)), 0x25)
		call(gdi, "SelectObject", dc, font)
		a = rect{25, 98, r.Right - 25, 185}
		call(user, "DrawTextW", dc, u(resultBody), ^uintptr(0), uintptr(unsafe.Pointer(&a)), 0x11)
		call(user, "EndPaint", h, uintptr(unsafe.Pointer(&ps)))
		return 0
	case 0x2B:
		if l == 0 {
			return 0
		}
		d := (*drawItem)(unsafe.Pointer(l))
		fill(d.DC, d.R, resultAccent)
		call(gdi, "SetBkMode", d.DC, 1)
		call(gdi, "SetTextColor", d.DC, color(255, 255, 255))
		call(gdi, "SelectObject", d.DC, boldFont)
		r := d.R
		call(user, "DrawTextW", d.DC, u("OK"), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x25)
		if d.ItemState&0x10 != 0 {
			r.Left += 3
			r.Top += 3
			r.Right -= 3
			r.Bottom -= 3
			call(user, "DrawFocusRect", d.DC, uintptr(unsafe.Pointer(&r)))
		}
		return 1
	case 0x111:
		if w&0xffff == 101 {
			call(user, "DestroyWindow", h)
			return 0
		}
	case 0x10:
		call(user, "DestroyWindow", h)
		return 0
	case 2:
		resultWindow = 0
		call(user, "EnableWindow", win, 1)
		call(user, "SetActiveWindow", win)
		return 0
	}
	return call(user, "DefWindowProcW", h, uintptr(m), w, l)
}
