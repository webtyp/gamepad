// Package gamepad tells a page when a physical button is pressed on a gamepad or on a device the
// browser sees as one (a USB foot switch, the capture button of an endoscope wired to a USB
// encoder): once per press, never while the button is held. This root is shared (the handlers and
// the press counting); the browser side, which reads the gamepads, is gamepad/frontend.
//
//	w := frontend.Watch(gamepad.Handlers{
//		ButtonPressed:     func() { takePhoto() },
//		ConnectionChanged: func(connected bool) { joystickOn.Set(connected) },
//	})
//	defer w.Stop()
package gamepad

// Handlers receives what the gamepads do. A nil handler is not called.
type Handlers struct {
	// ButtonPressed runs once for each button that goes from released to pressed, on any gamepad.
	ButtonPressed func()
	// ConnectionChanged runs with true when the first gamepad becomes visible and with false when
	// the last one goes away. Browsers show a gamepad only after one of its buttons is pressed on
	// the page, so the first press also reports the connection.
	ConnectionChanged func(connected bool)
}

// ButtonPresses remembers which buttons were down on the previous poll, one slice per gamepad
// slot, so a held button counts once. The zero value is ready.
//
//	var p gamepad.ButtonPresses
//	n := p.Update(0, []bool{true, false}) // 1: button 0 went down
type ButtonPresses struct {
	down [][]bool
}

// Update records the buttons of the gamepad in slot and returns how many went from up to down.
// A gamepad seen for the first time counts every button it has down as a press.
func (p *ButtonPresses) Update(slot int, pressed []bool) int {
	for len(p.down) <= slot {
		p.down = append(p.down, nil)
	}
	before := p.down[slot]
	n := 0
	for i, isDown := range pressed {
		wasDown := i < len(before) && before[i]
		if isDown && !wasDown {
			n++
		}
	}
	p.down[slot] = append(before[:0], pressed...)
	return n
}

// Forget drops what slot remembered, so a gamepad plugged in again starts clean.
func (p *ButtonPresses) Forget(slot int) {
	if slot < len(p.down) {
		p.down[slot] = nil
	}
}
