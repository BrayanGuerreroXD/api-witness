package services

import "sync/atomic"

// CloseRequestedEvent says the person tried to close the window while there
// were unsaved changes.
const CloseRequestedEvent = "close:requested"

// Window protects unsaved changes when the window is closed (DK-10).
type Window struct {
	dirty atomic.Bool
	quit  func()
}

// NewWindow returns the binding; quit ends the application.
func NewWindow(quit func()) *Window {
	return &Window{quit: quit}
}

// SetDirty says whether there are unsaved changes.
func (w *Window) SetDirty(dirty bool) { w.dirty.Store(dirty) }

// Quit closes the application without asking again.
func (w *Window) Quit() {
	w.dirty.Store(false)
	w.quit()
}

// HoldsClose reports whether closing must be confirmed first.
//
//wails:ignore
func (w *Window) HoldsClose() bool { return w.dirty.Load() }
