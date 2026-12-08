package main

import "unsafe"

var darkTheme bool
var darkPanelBrush, darkSurfaceBrush, themeButton uintptr

func themeBackground() uintptr {
	if darkTheme {
		return color(10, 22, 38)
	}
	return color(245, 249, 253)
}
func themeSurface() uintptr {
	if darkTheme {
		return color(20, 37, 56)
	}
	return color(255, 255, 255)
}
func themeText() uintptr {
	if darkTheme {
		return color(236, 245, 255)
	}
	return color(20, 36, 58)
}
func themeMuted() uintptr {
	if darkTheme {
		return color(170, 192, 215)
	}
	return color(81, 99, 125)
}
func themeHover() uintptr {
	if darkTheme {
		return color(26, 58, 80)
	}
	return color(224, 242, 255)
}
func themeSelected() uintptr {
	if darkTheme {
		return color(24, 71, 99)
	}
	return color(208, 233, 252)
}
func surfaceBrush() uintptr {
	if darkTheme {
		return darkSurfaceBrush
	}
	return whiteBrush
}
func backgroundBrush() uintptr {
	if darkTheme {
		return darkPanelBrush
	}
	return panelBrush
}
func switchTheme() {
	darkTheme = !darkTheme
	if darkTheme {
		text(themeButton, "Light mode")
	} else {
		text(themeButton, "Dark mode")
	}
	call(user, "RedrawWindow", win, 0, 0, 0x185)
}
func drawThemedControl(l uintptr) uintptr {
	if l == 0 {
		return 0
	}
	d := (*drawItem)(unsafe.Pointer(l))
	if d.CtlID >= 1 && d.CtlID <= 9 {
		return drawOption(l)
	}
	labels := map[uint32]string{21: "Open report", 22: "Windows settings", 23: "System Protection", 25: "Dark mode"}
	label, ok := labels[d.CtlID]
	if !ok {
		return 0
	}
	if d.CtlID == 25 && darkTheme {
		label = "Light mode"
	}
	bg := themeSurface()
	fg := themeText()
	if d.CtlID == 21 {
		bg = color(0, 106, 190)
		fg = color(255, 255, 255)
	}
	if d.ItemState&1 != 0 {
		bg = themeSelected()
		fg = themeText()
	}
	fill(d.DC, d.R, themeBackground())
	r := d.R
	r.Left++
	r.Top++
	r.Right--
	r.Bottom--
	fill(d.DC, r, bg)
	call(gdi, "SetBkMode", d.DC, 1)
	call(gdi, "SetTextColor", d.DC, fg)
	old := call(gdi, "SelectObject", d.DC, font)
	call(user, "DrawTextW", d.DC, u(label), ^uintptr(0), uintptr(unsafe.Pointer(&r)), 0x25)
	if old != 0 {
		call(gdi, "SelectObject", d.DC, old)
	}
	if d.ItemState&0x10 != 0 {
		call(user, "DrawFocusRect", d.DC, uintptr(unsafe.Pointer(&r)))
	}
	return 1
}
