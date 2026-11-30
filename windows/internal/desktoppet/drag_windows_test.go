package desktoppet

import (
	"testing"
	"time"
)

func TestDragSamplingCoalescesInputAndStopsOnRelease(t *testing.T) {
	start := time.Unix(100, 0)
	press := pointerPress{key: vkLeftButton}
	if !press.sampleDue(start) {
		t.Fatal("a press should accept its first pointer sample immediately")
	}
	press.sampled = start
	if press.sampleDue(start.Add(4 * time.Millisecond)) {
		t.Fatal("a burst of raw input should share a single position update")
	}
	if !press.sampleDue(start.Add(9 * time.Millisecond)) {
		t.Fatal("drag positioning should accept a new sample before the next display frame")
	}
	press = pointerPress{}
	if press.sampleDue(start.Add(time.Second)) {
		t.Fatal("idle pointer samples should not move the window")
	}
}
