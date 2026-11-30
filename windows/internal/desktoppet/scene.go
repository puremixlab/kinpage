package desktoppet

import (
	"image"
	"image/draw"
	"sync"

	xdraw "golang.org/x/image/draw"
)

const sceneWidth, sceneHeight = 247, 197

var (
	petArea   = image.Rect(34, 0, 186, 122)
	mouseArea = image.Rect(222, 139, 245, 187)
)

type scenePose struct {
	cat      pose
	controls controlPose
}

type scene struct {
	cat       *sprite
	catBounds image.Rectangle
	frame     *image.RGBA
	devices   *image.RGBA
	glyph     *image.RGBA
}

var idleDevices = sync.OnceValue(func() *image.RGBA {
	frame := image.NewRGBA(image.Rect(0, 0, sceneWidth, sceneHeight))
	paintKeyboard(frame)
	paintMouse(frame, controlPose{})
	return frame
})

func newScene(size image.Point) (*scene, error) {
	scale := func(point image.Point) image.Point {
		return image.Pt(point.X*size.X/sceneWidth, point.Y*size.Y/sceneHeight)
	}
	catBounds := image.Rectangle{Min: scale(petArea.Min), Max: scale(petArea.Max)}
	cat, err := newSprite(catBounds.Size())
	if err != nil {
		return nil, err
	}
	return &scene{
		cat: cat, catBounds: catBounds, frame: image.NewRGBA(image.Rectangle{Max: size}),
		devices: image.NewRGBA(idleDevices().Bounds()), glyph: image.NewRGBA(image.Rect(0, 0, 7, 13)),
	}, nil
}

func (s *scene) paint(p scenePose) *image.RGBA {
	copy(s.devices.Pix, idleDevices().Pix)
	for _, key := range keyboardKeys {
		if p.controls.keys.has(key.code) {
			paintKey(s.devices, key, true)
		}
	}
	if p.controls.buttons != 0 || p.controls.wheel != 0 {
		paintMouse(s.devices, p.controls)
	}
	xdraw.NearestNeighbor.Scale(s.frame, s.frame.Bounds(), s.devices, s.devices.Bounds(), draw.Src, nil)
	draw.Draw(s.frame, s.catBounds, s.cat.paint(p.cat), image.Point{}, draw.Over)
	if p.controls.letter != 0 {
		clear(s.glyph.Pix)
		paintLabel(s.glyph, s.glyph.Bounds(), string(rune(p.controls.letter)), s.cat.charcoal)
		paper := s.cat.area(650, 710, 162, 215).Add(s.catBounds.Min)
		xdraw.NearestNeighbor.Scale(s.frame, paper, s.glyph, s.glyph.Bounds(), draw.Over, nil)
	}
	return s.frame
}

func paintMouse(dst draw.Image, p controlPose) {
	cutCornerRect(dst, mouseArea, 5, peripheralOutline)
	inner := mouseArea.Inset(1)
	cutCornerRect(dst, inner, 4, peripheralRim)
	middle := (inner.Min.X + inner.Max.X) / 2
	seam := inner.Min.Y + 22

	left, right := keyTop, keyTop
	if p.buttons.has(mouseLeft) {
		left = keyAccent
	}
	if p.buttons.has(mouseRight) {
		right = keyAccent
	}
	fillRect(dst, image.Rect(inner.Min.X+1, inner.Min.Y+5, middle, seam), left)
	fillRect(dst, image.Rect(middle+1, inner.Min.Y+5, inner.Max.X-1, seam), right)
	fillRect(dst, image.Rect(inner.Min.X+4, inner.Min.Y+2, middle, inner.Min.Y+5), left)
	fillRect(dst, image.Rect(middle+1, inner.Min.Y+2, inner.Max.X-4, inner.Min.Y+5), right)
	fillRect(dst, image.Rect(middle, inner.Min.Y, middle+1, seam), peripheralOutline)
	fillRect(dst, image.Rect(inner.Min.X, seam, inner.Max.X, seam+1), keyShadow)
	fillRect(dst, image.Rect(middle-2, inner.Min.Y+6, middle+3, inner.Min.Y+16), peripheralOutline)
	wheelTop := inner.Min.Y + 8
	wheelColor := peripheralRim
	if p.wheel != 0 || p.buttons.has(mouseMiddle) {
		wheelTop += int(p.wheel) * 2
		wheelColor = keyAccent
	}
	fillRect(dst, image.Rect(middle-1, wheelTop, middle+2, wheelTop+6), wheelColor)
}
