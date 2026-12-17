// Package frontend reads the gamepads in the browser and calls gamepad.Handlers once per press.
//
//	w := frontend.Watch(gamepad.Handlers{ButtonPressed: func(int) { takePhoto() }})
//	defer w.Stop()
package frontend

import (
	"syscall/js"

	"webtyp.com/gamepad"
)

// Watcher polls the gamepads once per animation frame until Stop.
type Watcher struct {
	h         gamepad.Handlers
	presses   gamepad.ButtonPresses
	pressed   []bool // reused every poll: no allocation per frame
	connected bool
	stopped   bool
	frame     js.Func
	frameID   js.Value
}

// Watch starts watching every gamepad. Browsers have no event for a button, so the state is read
// once per animation frame (about 60 times a second, paused while the tab is hidden).
func Watch(h gamepad.Handlers) *Watcher {
	w := &Watcher{h: h}
	w.frame = js.FuncOf(func(js.Value, []js.Value) any {
		if w.stopped {
			return nil
		}
		w.poll()
		w.frameID = js.Global().Call("requestAnimationFrame", w.frame)
		return nil
	})
	w.frameID = js.Global().Call("requestAnimationFrame", w.frame)
	return w
}

// Connected reports whether any gamepad is visible to the page now.
func (w *Watcher) Connected() bool { return w.connected }

// Stop ends the polling and releases the callback. Safe to call twice.
func (w *Watcher) Stop() {
	if w.stopped {
		return
	}
	w.stopped = true
	js.Global().Call("cancelAnimationFrame", w.frameID)
	w.frame.Release()
}

// userActivityEvent matches webtyp/dom's presence event so gamepad presses reset idle timers
// without adding a dependency on dom.
const userActivityEvent = "webtyp:activity"

// buttonPressed reports human presence to the document and hands one press to the handler, when there is one.
func (w *Watcher) buttonPressed(button int) {
	if doc := js.Global().Get("document"); doc.Truthy() {
		if evCtor := js.Global().Get("Event"); evCtor.Truthy() {
			doc.Call("dispatchEvent", evCtor.New(userActivityEvent))
		}
	}
	if w.h.ButtonPressed != nil {
		w.h.ButtonPressed(button)
	}
}

func (w *Watcher) poll() {
	nav := js.Global().Get("navigator")
	if !nav.Get("getGamepads").Truthy() {
		return
	}
	pads := nav.Call("getGamepads")
	visible := 0
	for slot := 0; slot < pads.Length(); slot++ {
		pad := pads.Index(slot)
		if !pad.Truthy() {
			w.presses.Forget(slot)
			continue
		}
		visible++
		buttons := pad.Get("buttons")
		w.pressed = w.pressed[:0]
		for i := 0; i < buttons.Length(); i++ {
			w.pressed = append(w.pressed, buttons.Index(i).Get("pressed").Bool())
		}
		w.presses.Update(slot, w.pressed, w.buttonPressed)
	}
	if now := visible > 0; now != w.connected {
		w.connected = now
		if w.h.ConnectionChanged != nil {
			w.h.ConnectionChanged(now)
		}
	}
}
