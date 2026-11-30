package desktoppet

import (
	"encoding/binary"
	"fmt"
	"unsafe"
)

const (
	wmInput      = 0x00ff
	rawInputData = 0x10000003
	rawInputSink = 0x00000100
	rawRemove    = 0x00000001
	rawMouse     = 0
	rawKeyboard  = 1

	rawKeyBreak       = 0x0001
	rawMouseLeftDown  = 0x0001
	rawMouseOtherDown = 0x0004 | 0x0010 | 0x0040 | 0x0100
	rawMouseWheel     = 0x0400
)

var (
	registerRawInputDevices = user32.NewProc("RegisterRawInputDevices")
	getRawInputData         = user32.NewProc("GetRawInputData")
)

type rawInputDevice struct {
	usagePage, usage uint16
	flags            uint32
	target           uintptr
}

type rawInputHeader struct {
	kind, size        uint32
	device, parameter uintptr
}

func setInputTarget(hwnd uintptr) error {
	const genericDesktop, mouse, keyboard = 0x01, 0x02, 0x06
	flags := uint32(rawInputSink)
	if hwnd == 0 {
		flags = rawRemove
	}
	devices := [...]rawInputDevice{
		{genericDesktop, mouse, flags, hwnd},
		{genericDesktop, keyboard, flags, hwnd},
	}
	ok, _, err := registerRawInputDevices.Call(uintptr(unsafe.Pointer(&devices[0])),
		uintptr(len(devices)), unsafe.Sizeof(devices[0]))
	if ok == 0 {
		return fmt.Errorf("RegisterRawInputDevices: %w", err)
	}
	return nil
}

func readInputPulse(handle uintptr) inputPulse {
	var event struct {
		header rawInputHeader
		data   [24]byte // RAWMOUSE is the larger of the two registered payloads.
	}
	const headerSize = unsafe.Sizeof(rawInputHeader{})
	size := uint32(unsafe.Sizeof(event))
	n, _, _ := getRawInputData.Call(handle, rawInputData, uintptr(unsafe.Pointer(&event)),
		uintptr(unsafe.Pointer(&size)), headerSize)
	if n < headerSize || n-headerSize > uintptr(len(event.data)) {
		return 0
	}
	return classifyInput(event.header.kind, event.data[:n-headerSize])
}

// Reduce each message to an animation pulse before it leaves this callback.
// Scan codes, virtual key codes, device handles and raw movement are unused.
func classifyInput(kind uint32, data []byte) inputPulse {
	switch kind {
	case rawKeyboard:
		if len(data) >= 16 && binary.LittleEndian.Uint16(data[2:4])&rawKeyBreak == 0 {
			return keyPulse
		}
	case rawMouse:
		if len(data) < 24 {
			return 0
		}
		flags := binary.LittleEndian.Uint16(data[4:6])
		var pulse inputPulse
		if flags&rawMouseLeftDown != 0 {
			pulse |= leftButtonPulse
		}
		if flags&rawMouseOtherDown != 0 {
			pulse |= rightButtonPulse
		}
		if flags&rawMouseWheel != 0 {
			switch wheel := int16(binary.LittleEndian.Uint16(data[6:8])); {
			case wheel > 0:
				pulse |= scrollUpPulse
			case wheel < 0:
				pulse |= scrollDownPulse
			}
		}
		return pulse
	}
	return 0
}
