package desktoppet

import (
	"image"
	"time"
)

type pointerMotion struct {
	position, strokeOrigin          image.Point
	sampled, moved, petted, hunting time.Time
	shake, stroke                   pointerTurns
	overHead                        bool
}

type pointerTurns struct {
	delta         image.Point
	moved, turned time.Time
	count         int
}

// turn counts changes of direction within a short gesture, so a single quick
// sweep can follow the pointer without triggering the shake or petting pose.
func (p *pointerTurns) turn(now time.Time, delta image.Point, gap time.Duration) bool {
	if delta.X*p.delta.X+delta.Y*p.delta.Y < 0 && recent(now, p.moved, gap) {
		if !recent(now, p.turned, gap) {
			p.count = 0
		}
		p.turned = now
		p.count++
	}
	p.delta, p.moved = delta, now
	if p.count >= 2 {
		p.count = 0
		return true
	}
	return false
}

func (m *motion) trackPointer(now time.Time, cursor image.Point, bounds image.Rectangle, overHead, held bool) gazeAim {
	p := &m.pointer
	delta, previous := cursor.Sub(p.position), p.sampled
	p.position, p.sampled = cursor, now
	if !previous.IsZero() && delta != (image.Point{}) {
		p.moved = now
		m.wake(now)
	}
	// Work in screen pixels scaled by the sprite's width so gestures feel
	// comparable between monitors with different DPI.
	switch {
	case held || m.reduced:
		p.shake, p.stroke = pointerTurns{}, pointerTurns{}
		overHead = false
	case overHead:
		p.shake = pointerTurns{}
		if !p.overHead {
			p.strokeOrigin = cursor
		}
		dx := cursor.X - p.strokeOrigin.X
		if abs(dx) >= max(1, 7*bounds.Dx()/152) {
			p.strokeOrigin = cursor
			if p.stroke.turn(now, image.Pt(dx, 0), 520*time.Millisecond) {
				p.petted = now
			}
		}
	default:
		p.stroke = pointerTurns{}
		if recent(now, previous, 105*time.Millisecond) && max(abs(delta.X), abs(delta.Y)) >= max(1, 28*bounds.Dx()/152) {
			if p.shake.turn(now, delta, 330*time.Millisecond) {
				p.hunting = now
			}
		}
	}
	p.overHead = overHead

	if cursor.In(bounds.Inset(-bounds.Dx()*3/8)) || recent(now, p.moved, 900*time.Millisecond) {
		return aimToward(cursor, bounds)
	}
	return gazeAim{}
}

func abs(value int) int { return max(value, -value) }
