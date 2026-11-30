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

	rawKeyBreak        = 0x0001
	rawMouseLeftDown   = 0x0001
	rawMouseLeftUp     = 0x0002
	rawMouseRightDown  = 0x0004
	rawMouseRightUp    = 0x0008
	rawMouseMiddleDown = 0x0010
	rawMouseMiddleUp   = 0x0020
	rawMouseAuxDown    = 0x0040 | 0x0100
	rawMouseWheel      = 0x0400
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

func readInputEvent(handle uintptr) (inputEvent, bool) {
	var event struct {
		header rawInputHeader
		data   [24]byte // RAWMOUSE is the larger of the two registered payloads.
	}
	const headerSize = unsafe.Sizeof(rawInputHeader{})
	size := uint32(unsafe.Sizeof(event))
	n, _, _ := getRawInputData.Call(handle, rawInputData, uintptr(unsafe.Pointer(&event)),
		uintptr(unsafe.Pointer(&size)), headerSize)
	if n < headerSize || n-headerSize > uintptr(len(event.data)) {
		return inputEvent{}, false
	}
	data := event.data[:n-headerSize]
	return decodeInput(event.header.kind, data), event.header.kind == rawMouse && len(data) == 24
}

// Keep only visible keycap IDs and button changes. The renderer uses a single
// expiring key label and does not translate keyboard data into text.
func decodeInput(kind uint32, data []byte) inputEvent {
	switch kind {
	case rawKeyboard:
		if len(data) < 16 {
			return inputEvent{}
		}
		vk := binary.LittleEndian.Uint16(data[6:8])
		if vk == 0 || vk >= 0xff {
			return inputEvent{}
		}
		event := inputEvent{
			key:   visibleKey(byte(vk)),
			keyUp: binary.LittleEndian.Uint16(data[2:4])&rawKeyBreak != 0,
		}
		if !event.keyUp {
			event.pulse = keyPulse
		}
		return event
	case rawMouse:
		if len(data) < 24 {
			return inputEvent{}
		}
		flags := binary.LittleEndian.Uint16(data[4:6])
		var event inputEvent
		if flags&rawMouseLeftDown != 0 {
			event.pulse |= leftButtonPulse
			event.mouseDown |= 1 << mouseLeft
		}
		if flags&rawMouseLeftUp != 0 {
			event.mouseUp |= 1 << mouseLeft
		}
		if flags&rawMouseRightDown != 0 {
			event.mouseDown |= 1 << mouseRight
		}
		if flags&rawMouseRightUp != 0 {
			event.mouseUp |= 1 << mouseRight
		}
		if flags&rawMouseMiddleDown != 0 {
			event.mouseDown |= 1 << mouseMiddle
		}
		if flags&rawMouseMiddleUp != 0 {
			event.mouseUp |= 1 << mouseMiddle
		}
		if event.mouseDown.has(mouseRight) || event.mouseDown.has(mouseMiddle) || flags&rawMouseAuxDown != 0 {
			event.pulse |= rightButtonPulse
		}
		if flags&rawMouseWheel != 0 {
			switch wheel := int16(binary.LittleEndian.Uint16(data[6:8])); {
			case wheel > 0:
				event.pulse |= scrollUpPulse
			case wheel < 0:
				event.pulse |= scrollDownPulse
			}
		}
		return event
	}
	return inputEvent{}
}
