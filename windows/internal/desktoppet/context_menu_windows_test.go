package desktoppet

import "testing"

func TestContextMenuDispatchIgnoresNestedOpeningsAndDragging(t *testing.T) {
	const hwnd = ^uintptr(0)
	w := &Window{}
	petWindows[hwnd] = w
	defer delete(petWindows, hwnd)
	calls := 0
	w.SetOnContextMenu(func() {
		calls++
		if calls == 1 {
			petWindowProc(hwnd, wmContextMenu, hwnd, 0)
		}
	})

	petWindowProc(hwnd, wmContextMenu, hwnd, 0)
	if calls != 1 || w.contextMenuOpen {
		t.Fatalf("context menu opened %d times, active=%v", calls, w.contextMenuOpen)
	}
	w.press = pointerPress{key: vkLeftButton, dragged: true}
	petWindowProc(hwnd, wmContextMenu, hwnd, 0)
	if calls != 1 {
		t.Fatal("context menu should not open during a drag")
	}
	w.press = pointerPress{}
	petWindowProc(hwnd, wmContextMenu, hwnd, 0)
	if calls != 2 {
		t.Fatal("context menu should reopen for the next right-click")
	}
}
