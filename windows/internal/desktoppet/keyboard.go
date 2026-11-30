package desktoppet

import (
	"image"
	"image/color"
	"image/draw"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

const (
	keyBackspace = 0x08
	keyTab       = 0x09
	keyEnter     = 0x0d
	keyShift     = 0x10
	keyControl   = 0x11
	keyAlt       = 0x12
	keyCaps      = 0x14
	keyEscape    = 0x1b
	keySpace     = 0x20
	keyLeft      = 0x25
	keyUp        = 0x26
	keyRight     = 0x27
	keyDown      = 0x28
	keyWindows   = 0x5b
)

type keyCap struct {
	code  byte
	label string
	units int
}

type placedKey struct {
	keyCap
	bounds image.Rectangle
}

var keyboardBounds = image.Rect(3, 124, 217, 194)

var (
	keyboardKeys  = buildKeyboard()
	displayedKeys = func() []byte {
		keys := make([]byte, 0, len(keyboardKeys))
		for _, cap := range keyboardKeys {
			keys = append(keys, cap.code)
		}
		return keys
	}()
	keyboardMask = func() keySet {
		var keys keySet
		for _, code := range displayedKeys {
			keys.add(code)
		}
		return keys
	}()
)

func visibleKey(code byte) byte {
	switch code {
	case 0xa0, 0xa1: // VK_LSHIFT / VK_RSHIFT
		code = keyShift
	case 0xa2, 0xa3: // VK_LCONTROL / VK_RCONTROL
		code = keyControl
	case 0xa4, 0xa5: // VK_LMENU / VK_RMENU
		code = keyAlt
	case 0x5c: // VK_RWIN
		code = keyWindows
	}
	if keyboardMask.has(code) {
		return code
	}
	return 0
}

func buildKeyboard() []placedKey {
	rows := [][]keyCap{
		keyRow(keyCap{keyEscape, "ESC", 4}, "1234567890",
			keyCap{0xbd, "-", 2}, keyCap{0xbb, "=", 2}, keyCap{keyBackspace, "BKS", 4}),
		keyRow(keyCap{keyTab, "TAB", 4}, "QWERTYUIOP",
			keyCap{0xdb, "[", 2}, keyCap{0xdd, "]", 2}, keyCap{0xdc, "\\", 3}),
		keyRow(keyCap{keyCaps, "CAP", 4}, "ASDFGHJKL",
			keyCap{0xba, ";", 2}, keyCap{0xde, "'", 2}, keyCap{keyEnter, "ENT", 5}),
		keyRow(keyCap{keyShift, "SHF", 5}, "ZXCVBNM",
			keyCap{0xbc, ",", 2}, keyCap{0xbe, ".", 2}, keyCap{0xbf, "/", 2}, keyCap{keyUp, "^", 5}),
		{
			{keyControl, "CTL", 4}, {keyWindows, "WIN", 4}, {keyAlt, "ALT", 4}, {keySpace, "", 10},
			{keyLeft, "<", 3}, {keyDown, "v", 3}, {keyRight, ">", 3},
		},
	}
	inner := keyboardBounds.Inset(4)
	var caps []placedKey
	for i, row := range rows {
		total := 0
		for _, cap := range row {
			total += cap.units
		}
		y := inner.Min.Y + i*13
		x, used := inner.Min.X, 0
		for _, cap := range row {
			used += cap.units
			end := inner.Min.X + used*inner.Dx()/total
			caps = append(caps, placedKey{cap, image.Rect(x, y, end-2, y+11)})
			x = end
		}
	}
	return caps
}

func keyRow(leading keyCap, letters string, trailing ...keyCap) []keyCap {
	row := []keyCap{leading}
	for i := range len(letters) {
		row = append(row, keyCap{letters[i], letters[i : i+1], 2})
	}
	return append(row, trailing...)
}

var (
	peripheralOutline = color.RGBA{51, 52, 50, 255}
	peripheralRim     = color.RGBA{145, 159, 145, 255}
	keyTop            = color.RGBA{246, 242, 232, 255}
	keyShadow         = color.RGBA{106, 124, 111, 255}
	keyAccent         = color.RGBA{61, 93, 75, 255}
)

func paintKeyboard(dst draw.Image) {
	cutCornerRect(dst, keyboardBounds, 3, peripheralOutline)
	cutCornerRect(dst, keyboardBounds.Inset(1), 2, peripheralRim)
	for _, key := range keyboardKeys {
		paintKey(dst, key, false)
	}
}

func paintKey(dst draw.Image, key placedKey, down bool) {
	fillRect(dst, key.bounds, keyShadow)
	face := key.bounds
	background, foreground := keyTop, peripheralOutline
	if down {
		face.Min.Y++
		background, foreground = keyAccent, keyTop
	} else {
		face.Max.Y--
	}
	fillRect(dst, face, background)
	if key.code == keySpace {
		center := (face.Min.X + face.Max.X) / 2
		fillRect(dst, image.Rect(center-12, face.Max.Y-3, center+12, face.Max.Y-2), foreground)
	} else {
		paintLabel(dst, face, key.label, foreground)
	}
}

func paintLabel(dst draw.Image, bounds image.Rectangle, label string, ink color.RGBA) {
	face := basicfont.Face7x13
	x := bounds.Min.X + (bounds.Dx()-len(label)*face.Advance)/2
	y := bounds.Min.Y + (bounds.Dy()+face.Ascent-face.Descent)/2
	d := font.Drawer{Dst: dst, Src: image.NewUniform(ink), Face: face, Dot: fixed.P(x, y)}
	d.DrawString(label)
}

func fillRect(dst draw.Image, bounds image.Rectangle, paint color.RGBA) {
	draw.Draw(dst, bounds, image.NewUniform(paint), image.Point{}, draw.Src)
}

func cutCornerRect(dst draw.Image, bounds image.Rectangle, corner int, paint color.RGBA) {
	fillRect(dst, image.Rect(bounds.Min.X, bounds.Min.Y+corner, bounds.Max.X, bounds.Max.Y-corner), paint)
	fillRect(dst, image.Rect(bounds.Min.X+corner, bounds.Min.Y, bounds.Max.X-corner, bounds.Max.Y), paint)
}
