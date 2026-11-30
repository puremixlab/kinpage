package desktoppet

import (
	"image"
	"testing"
	"time"
)

func TestAmoMotion(t *testing.T) {
	start := time.Unix(100, 0)
	m := motion{started: start, lastActivity: start}
	check := func(elapsed time.Duration, target gaze, want pose) {
		t.Helper()
		if got := m.frame(start.Add(elapsed), gazeAim{side: target}, false); got != want {
			t.Fatalf("at %v, frame = %+v, want %+v", elapsed, got, want)
		}
	}
	check(0, gazeRest, pose{})
	check(2300*time.Millisecond, gazeRest, pose{lid: eyesHalfClosed})
	check(2400*time.Millisecond, gazeRest, pose{lid: eyesClosed})
	check(2600*time.Millisecond, gazeRest, pose{})
	check(3000*time.Millisecond, gazeLeft, pose{})
	check(3150*time.Millisecond, gazeLeft, pose{gazeAim: gazeAim{side: gazeLeft}})
	check(3200*time.Millisecond, gazeRest, pose{gazeAim: gazeAim{side: gazeLeft}})
	check(3410*time.Millisecond, gazeRest, pose{})

	m.tap(start.Add(4 * time.Second))
	center := gazeAim{side: gazeCenter}
	check(4*time.Second, gazeRest, pose{gazeAim: center, right: pawLift})
	check(4150*time.Millisecond, gazeRest, pose{gazeAim: center, right: pawReach})
	check(4320*time.Millisecond, gazeRest, pose{gazeAim: center})
	check(4580*time.Millisecond, gazeRest, pose{})

	m.reduced = true
	m.tap(start.Add(6300 * time.Millisecond))
	check(6400*time.Millisecond, gazeRight, pose{gazeAim: center})
	check(6900*time.Millisecond, gazeRight, pose{gazeAim: gazeAim{side: gazeRight}})
}

func TestAmoPlacementAndGazeOnSecondaryDisplay(t *testing.T) {
	work := image.Rect(-1920, 0, 0, 1040)
	size := image.Pt(152, 122)
	position := clampPosition(image.Pt(-80, 1010), size, work)
	if want := image.Pt(-152, 918); position != want {
		t.Fatalf("clamped position = %v, want %v", position, want)
	}
	bounds := image.Rectangle{Min: position, Max: position.Add(size)}
	for _, test := range []struct {
		cursor image.Point
		want   gazeAim
	}{
		{image.Pt(-210, 960), gazeAim{}},
		{image.Pt(-165, 960), gazeAim{side: gazeLeft}},
		{image.Pt(-76, 960), gazeAim{side: gazeCenter}},
		{image.Pt(-10, 960), gazeAim{side: gazeRight}},
		{image.Pt(-76, 910), gazeAim{side: gazeCenter, pitch: -1}},
		{image.Pt(-76, 1010), gazeAim{side: gazeCenter, pitch: 1}},
		{image.Pt(-76, 800), gazeAim{}},
	} {
		m := motion{}
		if got := m.trackPointer(time.Unix(100, 0), test.cursor, bounds, false, false); got != test.want {
			t.Errorf("gaze toward %v = %v, want %v", test.cursor, got, test.want)
		}
	}
}

func TestAmoInputKeepsBothPawsResponsive(t *testing.T) {
	start := time.Unix(100, 0)
	m := motion{started: start, lastActivity: start}
	m.input(start, keyPulse)
	m.input(start.Add(60*time.Millisecond), keyPulse)
	m.input(start.Add(80*time.Millisecond), keyPulse)
	got := m.frame(start.Add(85*time.Millisecond), gazeAim{}, false)
	if got.left != pawReach || got.right != pawLift || !got.writing {
		t.Fatalf("typing should alternate paws without restarting the first stroke: %+v", got)
	}
	got = m.frame(start.Add(230*time.Millisecond), gazeAim{}, false)
	if got.left != pawRest || got.right != pawRest || !got.writing {
		t.Fatalf("paws should settle independently of the writing marks: %+v", got)
	}
	m.input(start.Add(time.Second), leftButtonPulse|rightButtonPulse|scrollUpPulse)
	got = m.frame(start.Add(1060*time.Millisecond), gazeAim{}, false)
	if got.left != pawReach || got.right != pawReach || got.pitch != -1 || got.writing {
		t.Fatalf("mouse buttons and wheel should react together: %+v", got)
	}
	m.input(start.Add(1150*time.Millisecond), scrollDownPulse)
	got = m.frame(start.Add(1210*time.Millisecond), gazeAim{}, false)
	if got.pitch != 1 {
		t.Fatalf("scroll down pitch = %d, want 1", got.pitch)
	}
	m.reduced = true
	m.input(start.Add(1500*time.Millisecond), keyPulse|leftButtonPulse)
	got = m.frame(start.Add(1560*time.Millisecond), gazeAim{}, false)
	if got != (pose{}) {
		t.Fatalf("reduced motion should keep an idle sprite on keyboard and click pulses: %+v", got)
	}
}

func TestAmoPointerGesturesAndIdle(t *testing.T) {
	start := time.Unix(100, 0)
	m := motion{started: start, lastActivity: start}
	bounds := image.Rect(0, 0, 152, 122)
	sample := func(at time.Duration, x int, overHead, held bool) pose {
		now := start.Add(at)
		aim := m.trackPointer(now, image.Pt(x, 37), bounds, overHead, held)
		return m.frame(now, aim, held)
	}
	sample(0, 300, false, false)
	sample(32*time.Millisecond, 340, false, false)
	if got := sample(64*time.Millisecond, 380, false, false); got.face != faceRelaxed {
		t.Fatalf("one quick sweep should not trigger hunt: %+v", got)
	}
	sample(96*time.Millisecond, 340, false, false)
	if got := sample(128*time.Millisecond, 390, false, false); got.face != faceHunting || got.side != gazeRight {
		t.Fatalf("two quick reversals should trigger hunting with pointer gaze: %+v", got)
	}
	sample(1500*time.Millisecond, 71, true, false)
	sample(1600*time.Millisecond, 86, true, false)
	sample(1700*time.Millisecond, 65, true, false)
	if got := sample(1800*time.Millisecond, 83, true, false); got.face != facePetted {
		t.Fatalf("head strokes should trigger a relaxed face: %+v", got)
	}
	if got := sample(1832*time.Millisecond, 83, true, true); got.left != pawReach || got.right != pawReach || got.face != faceRelaxed {
		t.Fatalf("dragging should take precedence and brace both paws: %+v", got)
	}
	if got := sample(33*time.Second, 83, true, false); got.face != faceSleeping {
		t.Fatalf("an unmoving pointer should not prevent sleep: %+v", got)
	}
	m.input(start.Add(34*time.Second), keyPulse)
	if got := m.frame(start.Add(34*time.Second), gazeAim{}, false); got.face != faceRelaxed || got.left != pawLift {
		t.Fatalf("typing should wake the pet and restart the blink cycle: %+v", got)
	}
	// A new idle interval ends when the pointer moves in another application.
	_ = sample(65*time.Second, 83, true, false)
	if got := sample(66*time.Second, 330, false, false); got.face != faceRelaxed {
		t.Fatalf("pointer movement should wake the pet: %+v", got)
	}
}
