package main

import (
	"bytes"
	"embed"
	"image"
	"image/draw"
	"image/png"
	"unsafe"
)

//go:embed artwork/[0-8].png
var iconAssets embed.FS
var iconPixels [9][]byte

func init() {
	for i := range iconPixels {
		raw, err := iconAssets.ReadFile("artwork/" + string(rune('0'+i)) + ".png")
		if err != nil {
			panic(err)
		}
		decoded, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			panic(err)
		}
		if decoded.Bounds().Dx() != 48 || decoded.Bounds().Dy() != 48 {
			panic("invalid icon dimensions")
		}
		img := image.NewNRGBA(image.Rect(0, 0, 48, 48))
		draw.Draw(img, img.Bounds(), decoded, decoded.Bounds().Min, draw.Src)
		iconPixels[i] = img.Pix
	}
}

type rect struct{ Left, Top, Right, Bottom int32 }
type drawItem struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	Hwnd, DC                                      uintptr
	R                                             rect
	Data                                          uintptr
}

func color(r, g, b uintptr) uintptr { return r | g<<8 | b<<16 }
func fill(dc uintptr, r rect, c uintptr) {
	brush := call(gdi, "CreateSolidBrush", c)
	if brush != 0 {
		call(user, "FillRect", dc, uintptr(unsafe.Pointer(&r)), brush)
		call(gdi, "DeleteObject", brush)
	}
}
func drawOption(ptr uintptr) uintptr {
	if ptr == 0 {
		return 0
	}
	d := (*drawItem)(unsafe.Pointer(ptr))
	i := int(d.CtlID) - 1
	if i < 0 || i >= len(names) {
		return 0
	}
	palette := []uintptr{color(37, 99, 235), color(8, 145, 178), color(124, 58, 237), color(13, 148, 136), color(180, 83, 9), color(21, 128, 61), color(79, 70, 229), color(190, 24, 93), color(4, 120, 87)}

	r := d.R
	bg := themeSurface()
	fg := themeText()
	if hovered == i+1 {
		bg = themeHover()
	}
	if selected == i+1 {
		bg = themeSelected()
	}
	if d.ItemState&1 != 0 {
		bg = themeSelected()
	}
	if d.ItemState&4 != 0 {
		bg = themeBackground()
		fg = themeMuted()
	}
	fill(d.DC, r, bg)
	if selected == i+1 || hovered == i+1 {
		fill(d.DC, rect{r.Left, r.Top, r.Left + 4, r.Bottom}, palette[i])
	}
	size := int32(46)
	if r.Bottom-r.Top < 50 {
		size = 40
	}
	icon := rect{r.Left + 8, r.Top + (r.Bottom-r.Top-size)/2, r.Left + 8 + size, r.Top + (r.Bottom-r.Top-size)/2 + size}
	drawIcon(d.DC, icon, i, palette[i], bg)
	call(gdi, "SetBkMode", d.DC, 1)
	old := call(gdi, "SelectObject", d.DC, font)
	label := rect{r.Left + 59, r.Top + (r.Bottom-r.Top-40)/2, r.Right - 8, r.Top + (r.Bottom-r.Top-40)/2 + 22}
	call(gdi, "SetTextColor", d.DC, fg)
	call(user, "DrawTextW", d.DC, u(names[i]), ^uintptr(0), uintptr(unsafe.Pointer(&label)), 0x8024)
	descriptions := []string{"Quick performance check", "Connection and DNS checks", "Printer service and queue", "Wireless display compatibility", "Advanced Windows repair", "Scan without changing settings", "Reconnect wireless networking", "Microsoft Defender quick scan", "Create a recovery checkpoint"}
	sub := rect{r.Left + 59, r.Top + (r.Bottom-r.Top-40)/2 + 22, r.Right - 8, r.Bottom - 2}
	call(gdi, "SelectObject", d.DC, smallFont)
	call(gdi, "SetTextColor", d.DC, themeMuted())
	call(user, "DrawTextW", d.DC, u(descriptions[i]), ^uintptr(0), uintptr(unsafe.Pointer(&sub)), 0x8024)
	if old != 0 {
		call(gdi, "SelectObject", d.DC, old)
	}
	if d.ItemState&0x10 != 0 {
		call(user, "DrawFocusRect", d.DC, uintptr(unsafe.Pointer(&r)))
	}
	return 1
}

// Render pre-antialiased original artwork with alpha composited onto the card.
type bitmapInfo struct {
	Size                   uint32
	Width, Height          int32
	Planes, BitCount       uint16
	Compression, SizeImage uint32
	XPels, YPels           int32
	ClrUsed, ClrImportant  uint32
}

func drawIcon(dc uintptr, r rect, i int, accent, background uintptr) {
	src := iconPixels[i]
	if len(src) != 48*48*4 {
		return
	}
	var pixels [48 * 48 * 4]byte
	for k := 0; k < len(src); k += 4 {
		a := uint32(src[k+3])
		for c := 0; c < 3; c++ {
			v := uint32(src[k+c])
			bg := uint32((background >> uint(8*c)) & 255)
			pixels[k+2-c] = byte((v*a + bg*(255-a) + 127) / 255)
		}
	}
	info := bitmapInfo{Size: 40, Width: 48, Height: -48, Planes: 1, BitCount: 32}
	call(gdi, "SetStretchBltMode", dc, 4)
	call(gdi, "SetBrushOrgEx", dc, 0, 0, 0)
	call(gdi, "StretchDIBits", dc, uintptr(r.Left), uintptr(r.Top), uintptr(r.Right-r.Left), uintptr(r.Bottom-r.Top), 0, 0, 48, 48, uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&info)), 0, 0x00CC0020)
}
