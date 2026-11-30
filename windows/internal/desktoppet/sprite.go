package desktoppet

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"sync"

	xdraw "golang.org/x/image/draw"
)

//go:embed assets/amo.png
var amoPNG []byte

// All feature coordinates refer to the approved, unmodified Amo artwork.
var spriteCrop = image.Rect(221, 188, 1203, 977)
var eyeBands = [...]struct{ left, width int }{{491, 164}, {768, 161}}
var decodeSprite = sync.OnceValues(func() (image.Image, error) {
	return png.Decode(bytes.NewReader(amoPNG))
})

type sprite struct {
	base, frame           *image.RGBA
	ivory, charcoal, moss color.RGBA
}

func newSprite(size image.Point) (*sprite, error) {
	art, err := decodeSprite()
	if err != nil {
		return nil, err
	}
	bounds := image.Rectangle{Max: size}
	s := &sprite{base: image.NewRGBA(bounds), frame: image.NewRGBA(bounds)}
	xdraw.NearestNeighbor.Scale(s.base, bounds, art, spriteCrop, draw.Src, nil)
	// Drop faint edge pixels so transparent parts of the window pass clicks through.
	for i := 0; i < len(s.base.Pix); i += 4 {
		if s.base.Pix[i+3] < 128 {
			clear(s.base.Pix[i : i+4])
		}
	}
	s.ivory = s.sample(512, 501)
	s.charcoal = s.sample(600, 470)
	s.moss = s.sample(1020, 240)
	return s, nil
}

func (s *sprite) sample(x, y int) color.RGBA {
	p := s.point(x, y)
	c := s.base.RGBAAt(p.X, p.Y)
	c.A = 255
	return c
}

func (s *sprite) point(x, y int) image.Point {
	return image.Pt(
		((x-spriteCrop.Min.X)*s.base.Bounds().Dx()+spriteCrop.Dx()/2)/spriteCrop.Dx(),
		((y-spriteCrop.Min.Y)*s.base.Bounds().Dy()+spriteCrop.Dy()/2)/spriteCrop.Dy(),
	)
}

func (s *sprite) area(x, y, width, height int) image.Rectangle {
	return image.Rectangle{Min: s.point(x, y), Max: s.point(x+width, y+height)}
}

func (s *sprite) overHead(point image.Point) bool {
	return point.In(s.area(426, 375, 566, 152))
}

func (s *sprite) fill(x, y, width, height int, c color.RGBA) {
	draw.Draw(s.frame, s.area(x, y, width, height), image.NewUniform(c), image.Point{}, draw.Src)
}

func (s *sprite) coverEye(left, width, height int) {
	draw.Draw(s.frame, s.area(left-2, 487, width+4, height), s.base, s.point(left-2, 433), draw.Src)
}

func (s *sprite) paint(p pose) *image.RGBA {
	copy(s.frame.Pix, s.base.Pix)
	for _, eye := range eyeBands {
		switch p.face {
		case faceHunting:
			s.paintHuntingEye(eye.left, eye.width, p.gazeAim)
		case faceSleeping:
			s.coverEye(eye.left, eye.width, 55)
			s.fill(eye.left+30, 520, eye.width-60, 12, s.ivory)
		case facePetted:
			s.coverEye(eye.left, eye.width, 55)
			s.fill(eye.left+40, 503, eye.width-80, 12, s.ivory)
			s.fill(eye.left+25, 515, 18, 12, s.ivory)
			s.fill(eye.left+eye.width-43, 515, 18, 12, s.ivory)
		default:
			s.paintRelaxedEye(eye.left, eye.width, p)
		}
	}
	if p.face == faceSleeping {
		// A small pixel Z printed on the rear page keeps the outer hit area.
		s.fill(1062, 270, 50, 10, s.ivory)
		s.fill(1092, 280, 12, 12, s.ivory)
		s.fill(1075, 292, 17, 12, s.ivory)
		s.fill(1062, 304, 50, 10, s.ivory)
	}
	if p.writing {
		s.fill(439, 756, 139, 10, s.moss)
		s.fill(439, 783, 99, 10, s.moss)
	}
	s.paintPaws(p.left, p.right)
	return s.frame
}

func (s *sprite) paintRelaxedEye(left, width int, p pose) {
	if p.side == gazeRest {
		switch p.lid {
		case eyesHalfClosed:
			s.coverEye(left, width, 35)
		case eyesClosed:
			s.coverEye(left, width, 55)
		}
		return
	}
	s.coverEye(left, width, 55)
	if p.lid == eyesClosed {
		return
	}
	top := 490 + int(p.pitch)*11
	if p.lid == eyesOpen {
		s.fill(left, top, width, 32, s.ivory)
	}
	s.fill(left+21, top+32, width-42, 17, s.ivory)
	if p.lid == eyesOpen {
		pupil := left + (width-28)/2 + (int(p.side)-int(gazeCenter))*40
		s.fill(pupil, top, 28, 39, s.charcoal)
	}
}

func (s *sprite) paintHuntingEye(left, width int, aim gazeAim) {
	s.coverEye(left, width, 55)
	y := 468 + int(aim.pitch)*8
	s.fill(left+25, y, width-50, 81, s.ivory)
	s.fill(left+10, y+13, width-20, 55, s.ivory)
	pupil := left + (width-54)/2
	switch aim.side {
	case gazeLeft:
		pupil -= 21
	case gazeRight:
		pupil += 21
	}
	s.fill(pupil, y+12, 54, 57, s.charcoal)
	s.fill(pupil+8, y+19, 15, 13, s.ivory)
}

func (s *sprite) paintPaws(left, right paw) {
	switch left {
	case pawLift:
		s.fill(527, 579, 99, 21, s.charcoal)
		s.fill(547, 600, 58, 15, s.charcoal)
	case pawReach:
		s.fill(527, 579, 99, 62, s.charcoal)
		s.fill(547, 641, 58, 28, s.charcoal)
	}
	switch right {
	case pawLift:
		draw.Draw(s.frame, s.area(829, 638, 106, 30), s.base, s.point(829, 706), draw.Src)
	case pawReach:
		s.fill(830, 633, 104, 36, s.charcoal)
		s.fill(854, 669, 56, 29, s.charcoal)
	}
}
