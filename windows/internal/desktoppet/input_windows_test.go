package desktoppet

import (
	"encoding/binary"
	"testing"
)

func TestDecodeKeyboardCaps(t *testing.T) {
	var keyboard [16]byte
	keyboard[0], keyboard[6] = 0x1e, 'A'
	if got := decodeInput(rawKeyboard, keyboard[:]); got != (inputEvent{pulse: keyPulse, key: 'A'}) {
		t.Fatalf("key down = %+v, want A and a strike pulse", got)
	}
	keyboard[0], keyboard[6] = 0x30, 'B'
	if got := decodeInput(rawKeyboard, keyboard[:]); got != (inputEvent{pulse: keyPulse, key: 'B'}) {
		t.Fatalf("different key down = %+v, want B and a strike pulse", got)
	}
	keyboard[2] = rawKeyBreak
	if got := decodeInput(rawKeyboard, keyboard[:]); got != (inputEvent{key: 'B', keyUp: true}) {
		t.Fatalf("key release = %+v, want B release and no pulse", got)
	}
	if got := decodeInput(rawKeyboard, keyboard[:3]); got != (inputEvent{}) {
		t.Fatalf("incomplete keyboard packet = %+v, want no event", got)
	}

	keyboard[2], keyboard[6] = 0, 0xa1
	if got := decodeInput(rawKeyboard, keyboard[:]); got.key != keyShift {
		t.Fatalf("right Shift should highlight the Shift cap: %+v", got)
	}
	keyboard[6] = 0xe7 // VK_PACKET is not a rendered cap.
	if got := decodeInput(rawKeyboard, keyboard[:]); got.key != 0 {
		t.Fatalf("unexpected key cap for VK_PACKET: %+v", got)
	}
}

func TestDecodeMouseControls(t *testing.T) {
	for _, test := range []struct {
		flags uint16
		wheel int16
		want  inputEvent
	}{
		{0, 0, inputEvent{}},
		{rawMouseLeftUp | rawMouseRightUp, 0, inputEvent{mouseUp: 1<<mouseLeft | 1<<mouseRight}},
		{rawMouseLeftDown, 0, inputEvent{pulse: leftButtonPulse, mouseDown: 1 << mouseLeft}},
		{rawMouseRightDown, 0, inputEvent{pulse: rightButtonPulse, mouseDown: 1 << mouseRight}},
		{rawMouseMiddleDown | rawMouseLeftDown, 0, inputEvent{pulse: leftButtonPulse | rightButtonPulse, mouseDown: 1<<mouseMiddle | 1<<mouseLeft}},
		{rawMouseWheel | rawMouseRightDown, 120, inputEvent{pulse: scrollUpPulse | rightButtonPulse, mouseDown: 1 << mouseRight}},
		{rawMouseWheel, -120, inputEvent{pulse: scrollDownPulse}},
	} {
		var mouse [24]byte
		binary.LittleEndian.PutUint16(mouse[4:6], test.flags)
		binary.LittleEndian.PutUint16(mouse[6:8], uint16(test.wheel))
		if got := decodeInput(rawMouse, mouse[:]); got != test.want {
			t.Errorf("mouse flags %#x, wheel %d = %+v, want %+v", test.flags, test.wheel, got, test.want)
		}
	}
}
