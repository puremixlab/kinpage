package desktoppet

import (
	"image"
	"time"
)

type gaze int8

const (
	gazeRest gaze = iota
	gazeLeft
	gazeCenter
	gazeRight
)

type eyelid uint8

const (
	eyesOpen eyelid = iota
	eyesHalfClosed
	eyesClosed
)

type paw uint8

const (
	pawRest paw = iota
	pawLift
	pawReach
)

type gazeAim struct {
	side  gaze
	pitch int8
}

type expression uint8

const (
	faceRelaxed expression = iota
	faceHunting
	facePetted
	faceSleeping
)

type pose struct {
	gazeAim
	face        expression
	lid         eyelid
	left, right paw
	writing     bool
}

type inputPulse uint8

const (
	keyPulse inputPulse = 1 << iota
	leftButtonPulse
	rightButtonPulse
	scrollUpPulse
	scrollDownPulse
)

const sleepAfter = 30 * time.Second

type motion struct {
	started, lastActivity   time.Time
	tapped, typed, scrolled time.Time
	leftStroke, rightStroke time.Time
	scrollPitch             int8
	nextKeyRight            bool
	aim, requestedAim       gazeAim
	requestChanged          time.Time
	pointer                 pointerMotion
	reduced                 bool
}

func recent(now, at time.Time, duration time.Duration) bool {
	return !at.IsZero() && now.Sub(at) >= 0 && now.Sub(at) < duration
}

func (m *motion) wake(now time.Time) {
	if now.Sub(m.lastActivity) >= sleepAfter {
		m.started = now
	}
	m.lastActivity = now
}

func (m *motion) tap(now time.Time) {
	m.wake(now)
	m.tapped = now
}

func (m *motion) input(now time.Time, pulse inputPulse) {
	m.wake(now)
	if pulse&keyPulse != 0 {
		m.typed = now
		stroke := &m.leftStroke
		if m.nextKeyRight {
			stroke = &m.rightStroke
		}
		m.nextKeyRight = !m.nextKeyRight
		strike(stroke, now)
	}
	if pulse&leftButtonPulse != 0 {
		strike(&m.leftStroke, now)
	}
	if pulse&rightButtonPulse != 0 {
		strike(&m.rightStroke, now)
	}
	switch {
	case pulse&scrollUpPulse != 0:
		m.scrolled, m.scrollPitch = now, -1
	case pulse&scrollDownPulse != 0:
		m.scrolled, m.scrollPitch = now, 1
	}
}

func strike(stroke *time.Time, now time.Time) {
	// Give each paw time to complete its downstroke during rapid typing.
	if !recent(now, *stroke, 115*time.Millisecond) {
		*stroke = now
	}
}

func pawAt(now, stroke time.Time, lift, reach time.Duration) paw {
	switch {
	case recent(now, stroke, lift):
		return pawLift
	case recent(now, stroke, reach):
		return pawReach
	default:
		return pawRest
	}
}

func (m *motion) frame(now time.Time, target gazeAim, dragging bool) pose {
	if target != m.requestedAim {
		m.requestedAim = target
		m.requestChanged = now
	}
	delay := 135 * time.Millisecond
	if target.side == gazeRest {
		delay = 210 * time.Millisecond
	}
	if m.reduced || now.Sub(m.requestChanged) >= delay {
		m.aim = target
	}
	if dragging {
		frame := pose{gazeAim: gazeAim{side: gazeCenter}}
		if !m.reduced {
			frame.left, frame.right = pawReach, pawReach
		}
		return frame
	}
	if now.Sub(m.lastActivity) >= sleepAfter {
		return pose{face: faceSleeping}
	}

	frame := pose{gazeAim: m.aim}
	if !m.reduced {
		frame.lid = blinkAt(now.Sub(m.started))
		frame.left = pawAt(now, m.leftStroke, 42*time.Millisecond, 145*time.Millisecond)
		frame.right = pawAt(now, m.rightStroke, 42*time.Millisecond, 145*time.Millisecond)
		frame.writing = recent(now, m.typed, 420*time.Millisecond)
	}
	if recent(now, m.tapped, 580*time.Millisecond) {
		frame.gazeAim = gazeAim{side: gazeCenter}
		frame.lid = eyesOpen
		if !m.reduced {
			frame.right = pawAt(now, m.tapped, 110*time.Millisecond, 320*time.Millisecond)
		}
		return frame
	}
	if m.reduced {
		return frame
	}

	switch {
	case recent(now, m.pointer.petted, 1100*time.Millisecond):
		frame.face = facePetted
	case recent(now, m.pointer.hunting, 900*time.Millisecond):
		frame.face = faceHunting
		frame.gazeAim = target
	case recent(now, m.scrolled, 240*time.Millisecond):
		if frame.side == gazeRest {
			frame.side = gazeCenter
		}
		frame.pitch = m.scrollPitch
	}
	return frame
}

func blinkAt(elapsed time.Duration) eyelid {
	const firstBlink = 2300 * time.Millisecond
	if elapsed < firstBlink {
		return eyesOpen
	}
	switch phase := (elapsed - firstBlink) % (3885 * time.Millisecond); {
	case phase < 70*time.Millisecond:
		return eyesHalfClosed
	case phase < 200*time.Millisecond:
		return eyesClosed
	case phase < 285*time.Millisecond:
		return eyesHalfClosed
	default:
		return eyesOpen
	}
}

func aimToward(cursor image.Point, bounds image.Rectangle) gazeAim {
	x := cursor.X - (bounds.Min.X + bounds.Dx()/2)
	y := cursor.Y - (bounds.Min.Y + bounds.Dy()*2/5)
	aim := gazeAim{side: gazeCenter}
	switch {
	case x < -bounds.Dx()/10:
		aim.side = gazeLeft
	case x > bounds.Dx()/10:
		aim.side = gazeRight
	}
	switch {
	case y < -bounds.Dy()/8:
		aim.pitch = -1
	case y > bounds.Dy()/8:
		aim.pitch = 1
	}
	return aim
}

func clampPosition(position, size image.Point, workArea image.Rectangle) image.Point {
	return image.Pt(
		max(workArea.Min.X, min(position.X, workArea.Max.X-size.X)),
		max(workArea.Min.Y, min(position.Y, workArea.Max.Y-size.Y)),
	)
}
