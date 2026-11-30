package desktoppet

import "time"

type mouseButton uint8

const (
	mouseLeft mouseButton = iota
	mouseRight
	mouseMiddle
	mouseButtonCount
)

type mouseButtons uint8

func (buttons mouseButtons) has(button mouseButton) bool {
	return buttons&(1<<button) != 0
}

type inputEvent struct {
	pulse              inputPulse
	key                byte
	keyUp              bool
	mouseDown, mouseUp mouseButtons
}

type keySet [4]uint64

func (keys *keySet) add(key byte) {
	keys[key/64] |= uint64(1) << (key % 64)
}

func (keys keySet) has(key byte) bool {
	return keys[key/64]&(uint64(1)<<(key%64)) != 0
}

type controlPose struct {
	keys    keySet
	buttons mouseButtons
	wheel   int8
	letter  byte
}

type heldControl struct {
	pulseUntil time.Time
	holdUntil  time.Time
}

func (c *heldControl) press(now time.Time) {
	c.pulseUntil = now.Add(180 * time.Millisecond)
	// Recover from a missing release when the user switches desktops.
	c.holdUntil = now.Add(10 * time.Second)
}

func (c *heldControl) release() { c.holdUntil = time.Time{} }

func (c heldControl) visible(now time.Time) bool {
	return now.Before(c.holdUntil) || now.Before(c.pulseUntil)
}

type controls struct {
	keys        [256]heldControl
	mouse       [mouseButtonCount]heldControl
	letter      byte
	letterUntil time.Time
	wheel       int8
	wheelUntil  time.Time
}

func (c *controls) input(now time.Time, event inputEvent) {
	if event.key != 0 {
		if event.keyUp {
			c.keys[event.key].release()
		} else {
			c.keys[event.key].press(now)
			if 'A' <= event.key && event.key <= 'Z' || '0' <= event.key && event.key <= '9' {
				c.letter, c.letterUntil = event.key, now.Add(1250*time.Millisecond)
			}
		}
	}
	for button := range mouseButtonCount {
		if event.mouseUp.has(button) {
			c.mouse[button].release()
		}
		if event.mouseDown.has(button) {
			c.mouse[button].press(now)
		}
	}
	switch {
	case event.pulse&scrollUpPulse != 0:
		c.wheel, c.wheelUntil = -1, now.Add(240*time.Millisecond)
	case event.pulse&scrollDownPulse != 0:
		c.wheel, c.wheelUntil = 1, now.Add(240*time.Millisecond)
	}
}

func (c *controls) frame(now time.Time) controlPose {
	var out controlPose
	for _, key := range displayedKeys {
		if c.keys[key].visible(now) {
			out.keys.add(key)
		}
	}
	for button := range mouseButtonCount {
		if c.mouse[button].visible(now) {
			out.buttons |= 1 << button
		}
	}
	if now.Before(c.wheelUntil) {
		out.wheel = c.wheel
	} else {
		c.wheel = 0
	}
	if now.Before(c.letterUntil) {
		out.letter = c.letter
	} else {
		c.letter = 0
	}
	return out
}
