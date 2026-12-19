package gamepad

import "webtyp.com/js"

// The key that presses the simulated joystick's only button, in either case, and the name the page sees.
const (
	simulatedKeyLower = "j"
	simulatedKeyUpper = "J"
	simulatedPadID    = "Simulated joystick (J key)"
)

// simulatedPad is the simulated joystick: seen is set by the first press (browsers show a gamepad only after one of
// its buttons is pressed), down while the key is held.
type simulatedPad struct {
	seen, down bool
}

// simulatedJoystick is set once SimulateJoystick has replaced navigator.getGamepads.
var simulatedJoystick *simulatedPad

// SimulateJoystick makes the J key a joystick's button: navigator.getGamepads lists a «Simulated joystick (J key)»
// after the first press, besides the real ones. A J typed in a text field stays a letter. A demo calls it once; a
// second call does nothing.
//
//	frontend.SimulateJoystick() // the gastroscopy case of a demo works without a foot switch
func SimulateJoystick() {
	nav := js.Global().Get("navigator")
	if simulatedJoystick != nil || !nav.Get("getGamepads").Truthy() {
		return
	}
	pad := &simulatedPad{}
	simulatedJoystick = pad
	realPads := nav.Get("getGamepads").Call("bind", nav)

	key := func(down bool) js.Func {
		return js.FuncOf(func(_ js.Value, args []js.Value) any {
			e := args[0]
			k := e.Get("key").String()
			if (k != simulatedKeyLower && k != simulatedKeyUpper) || typing(e.Get("target")) {
				return nil
			}
			pad.down = down
			if down {
				pad.seen = true
			}
			return nil
		})
	}
	doc := js.Global().Get("document")
	doc.Call("addEventListener", "keydown", key(true))
	doc.Call("addEventListener", "keyup", key(false))

	nav.Set("getGamepads", js.FuncOf(func(js.Value, []js.Value) any {
		pads := js.Global().Get("Array").Call("from", realPads.Invoke())
		if !pad.seen {
			return pads
		}
		button := js.Global().Get("Object").New()
		button.Set("pressed", pad.down)
		simulated := js.Global().Get("Object").New()
		simulated.Set("id", simulatedPadID)
		simulated.Set("connected", true)
		simulated.Set("buttons", js.Global().Get("Array").New(button))
		pads.Call("push", simulated)
		return pads
	}))
}

// typing says whether target takes text (an input, a text area, an editable element): a key there is a letter.
func typing(target js.Value) bool {
	if !target.Truthy() || target.Get("tagName").IsUndefined() {
		return false
	}
	tag := target.Get("tagName").String()
	return tag == "INPUT" || tag == "TEXTAREA" || tag == "SELECT" || target.Get("isContentEditable").Bool()
}
