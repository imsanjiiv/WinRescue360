package main

import "unsafe"

type point struct{ X, Y int32 }
type minmax struct{ Reserved, MaxSize, MaxPosition, MinTrack, MaxTrack point }
type layoutControl struct {
	h               uintptr
	x, y, w, height int
}
type windowPlacement struct {
	Length, Flags, Show uint32
	Min, Max            point
	Normal              rect
}
type monitorInfo struct {
	Size          uint32
	Monitor, Work rect
	Flags         uint32
}

func layout() {
	var r rect
	call(user, "GetClientRect", win, uintptr(unsafe.Pointer(&r)))
	w, h := int(r.Right), int(r.Bottom)
	if w <= 0 || h <= 0 {
		return
	}
	// Keep left column legible; grow the results workspace with the window.
	left := w * 36 / 100
	if left < 300 {
		left = 300
	}
	if left > 420 {
		left = 420
	}
	right := left + 26
	rw := w - right - 24
	if rw < 100 {
		rw = 100
	}
	footer := h - 30
	top := 112
	rowHeight := (h - top - 90) / 9
	if rowHeight > 67 {
		rowHeight = 67
	}
	if rowHeight < 48 {
		rowHeight = 48
	}
	for _, c := range controls {
		x, y, cw, ch := c.x, c.y, c.w, c.height
		switch {
		case c.h == detail:
			x = right
			cw = rw
			ch = h - 264 - 112
			if ch < 80 {
				ch = 80
			}
		case c.h == progress || c.h == heading || c.h == status:
			x = right
			cw = rw
		case c.x == 24 && c.y >= 112 && c.y < 643:
			x = 24
			y = top + ((c.y-112)/59)*rowHeight
			cw = left - 24
			ch = rowHeight - 5
		case c.y == 650:
			y = h - 73
		case c.y == 697:
			y = footer
		case c.x == 750 && c.y == 22:
			x = w - 164
		case c.y == 578:
			x = right + (c.x-398)*rw/620
			cw = c.w * rw / 620
			y = h - 98
		case c.x == 398 && c.y == 635:
			x = right
			cw = rw
			y = h - 50
			ch = 40
		case c.x == 398:
			x = right
			cw = rw
		case c.y == 15 && c.x == 84:
			cw = w - 260
		}
		call(user, "MoveWindow", c.h, uintptr(x), uintptr(y), uintptr(cw), uintptr(ch), 1)
	}
	call(user, "RedrawWindow", win, 0, 0, 0x185)
}
func refreshOptions() {
	for _, b := range buttons {
		call(user, "InvalidateRect", b, 0, 1)
	}
}
func updateHover() {
	var p point
	call(user, "GetCursorPos", uintptr(unsafe.Pointer(&p)))
	n := 0
	for i, b := range buttons {
		var r rect
		call(user, "GetWindowRect", b, uintptr(unsafe.Pointer(&r)))
		if !busy && p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom {
			n = i + 1
			break
		}
	}
	if n != hovered {
		hovered = n
		refreshOptions()
	}
	if n != 0 {
		call(user, "SetCursor", call(user, "LoadCursorW", 0, 32649))
	}
}
func toggleFullscreen() {
	if !fullscreen {
		previousPlacement = windowPlacement{Length: uint32(unsafe.Sizeof(windowPlacement{}))}
		if call(user, "GetWindowPlacement", win, uintptr(unsafe.Pointer(&previousPlacement))) == 0 {
			return
		}
		mon := call(user, "MonitorFromWindow", win, 2)
		mi := monitorInfo{Size: uint32(unsafe.Sizeof(monitorInfo{}))}
		if call(user, "GetMonitorInfoW", mon, uintptr(unsafe.Pointer(&mi))) == 0 {
			return
		}
		// GWL_STYLE is -16, passed as a signed pointer-sized value.
		previousStyle = call(user, "GetWindowLongPtrW", win, ^uintptr(15))
		call(user, "SetWindowLongPtrW", win, ^uintptr(15), previousStyle&^0x00CF0000)
		fullscreen = true
		r := mi.Monitor
		call(user, "SetWindowPos", win, 0, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0x64)
	} else {
		fullscreen = false
		call(user, "SetWindowLongPtrW", win, ^uintptr(15), previousStyle)
		call(user, "SetWindowPlacement", win, uintptr(unsafe.Pointer(&previousPlacement)))
		call(user, "SetWindowPos", win, 0, 0, 0, 0, 0, 0x27)
	}
	layout()
}
