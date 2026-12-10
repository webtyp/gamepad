package frontend

import (
	"syscall/js"
	"testing"

	"webtyp.com/gamepad"
)

// fakePads replaces navigator.getGamepads with a function returning one gamepad whose first
// button is down when *down is true, or no gamepad when *present is false.
func fakePads(present, down *bool) (restore func()) {
	nav := js.Global().Get("navigator")
	old := nav.Get("getGamepads")
	fn := js.FuncOf(func(js.Value, []js.Value) any {
		arr := js.Global().Get("Array").New()
		if !*present {
			return arr
		}
		btn := js.Global().Get("Object").New()
		btn.Set("pressed", *down)
		pad := js.Global().Get("Object").New()
		pad.Set("buttons", js.Global().Get("Array").New(btn))
		arr.Call("push", pad)
		return arr
	})
	nav.Set("getGamepads", fn)
	return func() { nav.Set("getGamepads", old); fn.Release() }
}

func TestWatcher_PressAndConnection(t *testing.T) {
	present, down := false, false
	restore := fakePads(&present, &down)
	defer restore()

	presses, connections := []int{}, []bool{}
	w := &Watcher{h: gamepad.Handlers{
		ButtonPressed:     func(button int) { presses = append(presses, button) },
		ConnectionChanged: func(c bool) { connections = append(connections, c) },
	}}
	w.poll() // nothing plugged
	present, down = true, true
	w.poll() // appears with the button down: one press, connected
	w.poll() // held: no new press
	down = false
	w.poll()
	down = true
	w.poll() // second press
	present = false
	w.poll() // unplugged

	if len(presses) != 2 || presses[0] != 0 || presses[1] != 0 {
		t.Fatalf("presses = %v, want button 0 twice", presses)
	}
	if len(connections) != 2 || connections[0] != true || connections[1] != false {
		t.Fatalf("connections = %v, want [true false]", connections)
	}
	if w.Connected() {
		t.Fatal("Connected() after unplugging = true, want false")
	}
}
