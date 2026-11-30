package desktoppet

import (
	"encoding/binary"
	"testing"
)

func TestClassifyInputActivity(t *testing.T) {
	var keyboard [16]byte
	keyboard[0], keyboard[6] = 0x1e, 'A'
	if got := classifyInput(rawKeyboard, keyboard[:]); got != keyPulse {
		t.Fatalf("key down = %v, want an anonymous pulse", got)
	}
	keyboard[0], keyboard[6] = 0x30, 'B'
	if got := classifyInput(rawKeyboard, keyboard[:]); got != keyPulse {
		t.Fatalf("different key down = %v, want the same pulse", got)
	}
	keyboard[2] = rawKeyBreak
	if got := classifyInput(rawKeyboard, keyboard[:]); got != 0 {
		t.Fatalf("key release = %v, want no pulse", got)
	}
	if got := classifyInput(rawKeyboard, keyboard[:3]); got != 0 {
		t.Fatalf("incomplete keyboard packet = %v, want no pulse", got)
	}

	for _, test := range []struct {
		flags uint16
		wheel int16
		want  inputPulse
	}{
		{0, 0, 0},
		{0x0002 | 0x0008, 0, 0}, // button releases
		{0x0001, 0, leftButtonPulse},
		{0x0004, 0, rightButtonPulse},
		{0x0010 | 0x0001, 0, leftButtonPulse | rightButtonPulse},
		{0x0400 | 0x0004, 120, scrollUpPulse | rightButtonPulse},
		{0x0400, -120, scrollDownPulse},
	} {
		var mouse [24]byte
		binary.LittleEndian.PutUint16(mouse[4:6], test.flags)
		binary.LittleEndian.PutUint16(mouse[6:8], uint16(test.wheel))
		if got := classifyInput(rawMouse, mouse[:]); got != test.want {
			t.Errorf("mouse flags %#x, wheel %d = %v, want %v", test.flags, test.wheel, got, test.want)
		}
	}
}
