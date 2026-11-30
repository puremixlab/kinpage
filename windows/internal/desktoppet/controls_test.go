package desktoppet

import (
	"bytes"
	"image"
	"testing"
	"time"
)

func TestAmoControlsDisplayTapsAndHolds(t *testing.T) {
	start := time.Unix(100, 0)
	var c controls
	c.input(start, inputEvent{key: 'A'})
	c.input(start.Add(10*time.Millisecond), inputEvent{key: 'A', keyUp: true})
	c.input(start.Add(40*time.Millisecond), inputEvent{key: 'B', mouseDown: 1 << mouseRight, pulse: scrollDownPulse})
	first := c.frame(start.Add(60 * time.Millisecond))
	if !first.keys.has('A') || !first.keys.has('B') || first.letter != 'B' || !first.buttons.has(mouseRight) || first.wheel != 1 {
		t.Fatalf("visible controls should show two recent taps and the latest letter: %+v", first)
	}
	c.input(start.Add(70*time.Millisecond), inputEvent{mouseUp: 1 << mouseRight})
	afterTap := c.frame(start.Add(300 * time.Millisecond))
	if afterTap.keys.has('A') || !afterTap.keys.has('B') || afterTap.letter != 'B' || afterTap.buttons != 0 || afterTap.wheel != 0 {
		t.Fatalf("released controls should clear before the held key: %+v", afterTap)
	}
	afterLetter := c.frame(start.Add(1500 * time.Millisecond))
	if afterLetter.letter != 0 || c.letter != 0 || !afterLetter.keys.has('B') {
		t.Fatalf("the letter should expire before the held key: %+v", afterLetter)
	}
	if got := c.frame(start.Add(11 * time.Second)); got != (controlPose{}) {
		t.Fatalf("missing releases must not leave controls stuck: %+v", got)
	}
}

func TestAmoSceneRendersKeyboardMouseAndLetter(t *testing.T) {
	scene, err := newScene(image.Pt(sceneWidth, sceneHeight))
	if err != nil {
		t.Fatal(err)
	}
	idle := scene.paint(scenePose{})
	idlePixels := append([]byte(nil), idle.Pix...)
	mouse := image.Pt(226, 154)
	if idle.RGBAAt(12, 132).A != 255 || idle.RGBAAt(mouse.X, mouse.Y).A != 255 || idle.RGBAAt(0, 0).A != 0 {
		t.Fatal("keyboard and mouse should be visible at rest with a transparent border")
	}
	mouseIdle := idle.RGBAAt(mouse.X, mouse.Y)
	var active controlPose
	active.keys.add('A')
	active.letter = 'A'
	active.buttons = 1 << mouseLeft
	changed := scene.paint(scenePose{controls: active})
	if changed.RGBAAt(mouse.X, mouse.Y) == mouseIdle {
		t.Fatal("the left mouse button should visibly react")
	}

	for _, key := range keyboardKeys {
		if key.code != 'A' {
			continue
		}
		point := key.bounds.Min.Add(image.Pt(1, 2))
		if got := changed.RGBAAt(point.X, point.Y); got != keyAccent {
			t.Fatalf("A keycap color = %v, want %v", got, keyAccent)
		}
	}
	paper := scene.cat.area(650, 710, 162, 215).Add(scene.catBounds.Min)
	different := false
	for y := paper.Min.Y; y < paper.Max.Y; y++ {
		at := changed.PixOffset(paper.Min.X, y)
		end := at + paper.Dx()*4
		if !bytes.Equal(changed.Pix[at:end], idlePixels[at:end]) {
			different = true
			break
		}
	}
	if !different {
		t.Fatal("the letter should be drawn on the paper")
	}
	if restored := scene.paint(scenePose{}); !bytes.Equal(restored.Pix, idlePixels) {
		t.Fatal("returning to idle should remove the overlay highlights and letter")
	}
}
