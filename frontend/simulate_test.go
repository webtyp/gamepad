package frontend

import (
	"syscall/js"
	"testing"

	"webtyp.com/gamepad"
)

// pressKey sends keydown or keyup of key from target, as the keyboard does.
func pressKey(target js.Value, kind, key string) {
	opts := js.Global().Get("Object").New()
	opts.Set("key", key)
	opts.Set("bubbles", true)
	target.Call("dispatchEvent", js.Global().Get("KeyboardEvent").New(kind, opts))
}

// With SimulateJoystick the J key is a joystick button: the page sees a joystick after the first press and each press
// is one button press; a J typed in a text field is a letter, not a press.
func TestSimulateJoystick_TheJKeyPressesAButton(t *testing.T) {
	nav := js.Global().Get("navigator")
	realPads := nav.Get("getGamepads")
	none := js.FuncOf(func(js.Value, []js.Value) any { return js.Global().Get("Array").New() })
	nav.Set("getGamepads", none)
	defer func() { nav.Set("getGamepads", realPads); none.Release(); simulatedJoystick = nil }()

	SimulateJoystick()
	var presses []int
	w := &Watcher{h: gamepad.Handlers{ButtonPressed: func(b int) { presses = append(presses, b) }}}

	doc := js.Global().Get("document")
	w.poll()
	if w.Connected() {
		t.Fatal("no joystick is seen before its first press")
	}
	pressKey(doc, "keydown", "j")
	w.poll()
	w.poll() // held: still one press
	pressKey(doc, "keyup", "j")
	w.poll()
	if !w.Connected() || len(presses) != 1 || presses[0] != 0 {
		t.Fatalf("after one J: connected=%v presses=%v, want connected and [0]", w.Connected(), presses)
	}

	field := doc.Call("createElement", "input")
	doc.Get("body").Call("appendChild", field)
	defer field.Call("remove")
	pressKey(field, "keydown", "j")
	w.poll()
	pressKey(field, "keyup", "j")
	if len(presses) != 1 {
		t.Fatalf("a J typed in a field pressed the joystick: presses=%v", presses)
	}
}
