# gamepad
<img src="docs/img/badges.svg">

A physical button press — a gamepad, a USB foot switch, the capture button of an endoscope wired to a USB
encoder — reaches the page once per press, never while the button is held.

## Why This Exists

The browser fires no event for a gamepad button: a page has to poll
[`navigator.getGamepads()`](https://developer.mozilla.org/en-US/docs/Web/API/Gamepad_API/Using_the_Gamepad_API)
and compare with the previous state.

| Without | With |
|---|---|
| a `requestAnimationFrame` loop, `navigator.getGamepads()`, a table of previous states and edge detection in every app | `frontend.Watch(gamepad.Handlers{ButtonPressed: func(int) { takePhoto() }})` |

## Before You Start

- Browser only: outside it `Watch` returns a `Watcher` that never calls back.
- The browser shows a gamepad only after one of its buttons is pressed on the page, so «connected» appears on the
  first press, which also counts as a press.

## Step-by-Step Guide

```go
w := frontend.Watch(gamepad.Handlers{ // import "webtyp.com/gamepad/frontend"
	ButtonPressed:     func(button int) { takePhoto() },          // once per press, any button; button is its index
	ConnectionChanged: func(connected bool) { joystickOn.Set(connected) },
})
defer w.Stop()

frontend.SimulateJoystick() // a demo: the J key is a joystick button (frontend/simulate.go)
```

Source: [gamepad.go](gamepad.go) (shared), [frontend/watch.go](frontend/watch.go) (browser).

## Documentation Map

| Document | What it explains |
|---|---|
| [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) | how polling and edge detection work |
| [docs/diagrams/PRESS.md](docs/diagrams/PRESS.md) | the flow of one poll |
| [docs/TESTS.md](docs/TESTS.md) | what each test proves |
