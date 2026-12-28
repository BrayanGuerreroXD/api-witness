package services

import "testing"

func TestWindowHoldsTheCloseWhileThereAreUnsavedChanges(t *testing.T) {
	quits := 0
	w := NewWindow(func() { quits++ })
	if w.HoldsClose() {
		t.Error("nothing is unsaved yet")
	}
	w.SetDirty(true)
	if !w.HoldsClose() {
		t.Error("unsaved changes must hold the close")
	}
	w.Quit()
	if w.HoldsClose() || quits != 1 {
		t.Errorf("quit must close: holds %v, quits %d", w.HoldsClose(), quits)
	}
}
