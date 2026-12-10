// Package gamepad tells a page when a physical button is pressed on a gamepad or on a device the
// browser sees as one (a USB foot switch, the capture button of an endoscope wired to a USB
// encoder): once per press, never while the button is held. This root is shared (the handlers and
// the press counting); the browser side, which reads the gamepads, is gamepad/frontend.
//
//	w := frontend.Watch(gamepad.Handlers{
//		ButtonPressed:     func(button int) { takePhoto() },
//		ConnectionChanged: func(connected bool) { joystickOn.Set(connected) },
//	})
//	defer w.Stop()
package gamepad

// Handlers receives what the gamepads do. A nil handler is not called.
type Handlers struct {
	// ButtonPressed runs once for each button that goes from released to pressed, on any gamepad, with the
	// button's index in the browser's Gamepad.buttons (0 is the first).
	ButtonPressed func(button int)
	// ConnectionChanged runs with true when the first gamepad becomes visible and with false when
	// the last one goes away. Browsers show a gamepad only after one of its buttons is pressed on
	// the page, so the first press also reports the connection.
	ConnectionChanged func(connected bool)
}

// ButtonPresses remembers which buttons were down on the previous poll, one slice per gamepad
// slot, so a held button counts once. The zero value is ready.
//
//	var p gamepad.ButtonPresses
//	p.Update(0, []bool{true, false}, func(button int) { /* button 0 went down */ })
type ButtonPresses struct {
	down [][]bool
}

// Update records the buttons of the gamepad in slot and calls wentDown with each one that went from up to down, in
// order. A gamepad seen for the first time counts every button it has down as a press.
func (p *ButtonPresses) Update(slot int, pressed []bool, wentDown func(button int)) {
	for len(p.down) <= slot {
		p.down = append(p.down, nil)
	}
	before := p.down[slot]
	for i, isDown := range pressed {
		wasDown := i < len(before) && before[i]
		if isDown && !wasDown {
			wentDown(i)
		}
	}
	p.down[slot] = append(before[:0], pressed...)
}

// Forget drops what slot remembered, so a gamepad plugged in again starts clean.
func (p *ButtonPresses) Forget(slot int) {
	if slot < len(p.down) {
		p.down[slot] = nil
	}
}
