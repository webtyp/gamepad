---
PLAN: "feat: gamepad.Watch — one call per physical button press, and whether a gamepad is connected"
TAG: v0.1.0
EXECUTOR: jules
REVIEWER: none
---

> Read AGENTS.md at the repo root before any change.
> **Finish by yourself:** when the delivery check passes, commit, push and open the pull request. Never ask whether to
> proceed or finalize — nobody answers, and a session that waits ends without your work. Commit after every stage.
> Never run `git reset`, `git restore`, `git checkout -- <file>` or `git stash` on your own work.
> Never write `go.sum`/`go.mod` lines by hand: only `go get` and `go mod tidy` write them.

# Plan: `webtyp/gamepad`

Origin: `mjosefa-cms` FICHA_CLINICA_DOCUMENTOS master, D6 (F1). The endoscope's *Capture* button reaches the PC as a
USB gamepad button (a contact closure on a USB encoder); pressing it must take a photo, once per press. The old system
did it in JavaScript (`module_photo/js_module/gamepad.js`): any button, polling, no edge detection.

## Tools
```bash
go install webtyp.com/devflow/cmd/gotest@latest
export PATH="$PATH:$(go env GOPATH)/bin"
```
No dependency: the package uses only `syscall/js` (browser) and nothing outside it.

## Ecosystem search
`grep -rli 'gamepad\|getGamepads\|joystick' ~/Dev/Project/webtyp ~/Dev/Project/veltylabs --include=*.go` → nothing.
Closest pieces: `webtyp/dom` (DOM events: a gamepad button fires no DOM event, so it cannot live there) and
`webtyp/media` (camera streams: a different device and concern). **New repo**: one concern, input from gamepads.

## Design gate
1. **Prior art.** The browser has no button event; every library polls `navigator.getGamepads()` once per animation
   frame and compares with the previous frame ([MDN Gamepad API](https://developer.mozilla.org/en-US/docs/Web/API/Gamepad_API/Using_the_Gamepad_API),
   [W3C Gamepad](https://w3c.github.io/gamepad/)). Phaser exposes `pad.on('down', …)` per press
   ([Phaser Gamepad](https://docs.phaser.io/api-documentation/class/input-gamepad-gamepad)); Babylon.js
   `onButtonDownObservable` ([Babylon](https://doc.babylonjs.com/features/featuresDeepDive/input/gamepads)). All three
   turn polling into "pressed once" (Phaser and Babylon links not opened in this session: unverified). We do the same, with one callback for any button: the device here has one button
   and the caller does not care which.
2. **Names.** `gamepad.Watch(gamepad.Handlers{ButtonPressed: …, ConnectionChanged: …})`, `w.Stop()`, `w.Connected()`:
   read aloud, each says what it does.
3. **Ledger.** Concepts +3 (`Watch`, `Handlers`, `Watcher`); files to touch to react to a button: 1; ways to do it: +1
   from zero (none existed).
4. **Where.** Its own repo: no existing repo owns physical input devices.
5. **Deletes.** Nothing in Go (new capability); it replaces `module_photo/js_module/gamepad.js` of the old system.

## Stage 1 — the press detector and its tests

File `gamepad.go` (replace the file `gonew` wrote) — exactly:
```go
// Package gamepad tells a page when a physical button is pressed on a gamepad or on a device the
// browser sees as one (a USB foot switch, the capture button of an endoscope wired to a USB
// encoder): once per press, never while the button is held.
//
//	w := gamepad.Watch(gamepad.Handlers{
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

// presses remembers which buttons were down on the previous poll, one slice per gamepad slot.
type presses struct {
	down [][]bool
}

// update records the buttons of the gamepad in slot and returns how many went from up to down.
// A gamepad seen for the first time counts every button it has down as a press.
func (p *presses) update(slot int, pressed []bool) int {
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

// forget drops what slot remembered, so a gamepad plugged in again starts clean.
func (p *presses) forget(slot int) {
	if slot < len(p.down) {
		p.down[slot] = nil
	}
}
```

File `presses_test.go` (package `gamepad`: it tests an unexported type, never export it for the test) — exactly:
```go
package gamepad

import "testing"

func TestPresses_OncePerPress(t *testing.T) {
	var p presses
	if n := p.update(0, []bool{false, false}); n != 0 {
		t.Fatalf("all released: got %d presses, want 0", n)
	}
	if n := p.update(0, []bool{true, false}); n != 1 {
		t.Fatalf("button 0 down: got %d, want 1", n)
	}
	if n := p.update(0, []bool{true, false}); n != 0 {
		t.Fatalf("button 0 held: got %d, want 0", n)
	}
	if n := p.update(0, []bool{false, false}); n != 0 {
		t.Fatalf("button 0 released: got %d, want 0", n)
	}
	if n := p.update(0, []bool{true, true}); n != 2 {
		t.Fatalf("two buttons down at once: got %d, want 2", n)
	}
}

func TestPresses_FirstSightCountsHeldButton(t *testing.T) {
	var p presses
	if n := p.update(2, []bool{true}); n != 1 {
		t.Fatalf("gamepad first seen with its button down: got %d, want 1", n)
	}
}

func TestPresses_SlotsAreIndependent(t *testing.T) {
	var p presses
	p.update(0, []bool{true})
	if n := p.update(1, []bool{true}); n != 1 {
		t.Fatalf("second gamepad press: got %d, want 1", n)
	}
}

func TestPresses_ForgetStartsClean(t *testing.T) {
	var p presses
	p.update(0, []bool{true})
	p.forget(0)
	if n := p.update(0, []bool{true}); n != 1 {
		t.Fatalf("plugged in again with button down: got %d, want 1", n)
	}
}
```

## Stage 2 — the browser watcher and the server stub
File `gamepad_wasm.go` — exactly:
```go
//go:build wasm

package gamepad

import "syscall/js"

// Watcher polls the gamepads once per animation frame until Stop.
type Watcher struct {
	h         Handlers
	presses   presses
	pressed   []bool // reused every poll: no allocation per frame
	connected bool
	stopped   bool
	frame     js.Func
	frameID   js.Value
}

// Watch starts watching every gamepad. Browsers have no event for a button, so the state is read
// once per animation frame (about 60 times a second, paused while the tab is hidden).
func Watch(h Handlers) *Watcher {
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
			w.presses.forget(slot)
			continue
		}
		visible++
		buttons := pad.Get("buttons")
		w.pressed = w.pressed[:0]
		for i := 0; i < buttons.Length(); i++ {
			w.pressed = append(w.pressed, buttons.Index(i).Get("pressed").Bool())
		}
		for n := w.presses.update(slot, w.pressed); n > 0; n-- {
			if w.h.ButtonPressed != nil {
				w.h.ButtonPressed()
			}
		}
	}
	if now := visible > 0; now != w.connected {
		w.connected = now
		if w.h.ConnectionChanged != nil {
			w.h.ConnectionChanged(now)
		}
	}
}
```

File `gamepad_nowasm.go` — exactly:
```go
//go:build !wasm

package gamepad

// Watcher outside the browser never sees a gamepad: there is nothing to poll.
type Watcher struct{}

// Watch outside the browser returns a Watcher that never calls its handlers.
func Watch(h Handlers) *Watcher { return &Watcher{} }

// Connected is always false outside the browser.
func (w *Watcher) Connected() bool { return false }

// Stop does nothing outside the browser.
func (w *Watcher) Stop() {}
```

File `gamepad_wasm_test.go` — a fake `navigator.getGamepads` that the test drives, one poll per call:
```go
//go:build wasm

package gamepad

import (
	"syscall/js"
	"testing"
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

	presses, connections := 0, []bool{}
	w := &Watcher{h: Handlers{
		ButtonPressed:     func() { presses++ },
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

	if presses != 2 {
		t.Fatalf("presses = %d, want 2", presses)
	}
	if len(connections) != 2 || connections[0] != true || connections[1] != false {
		t.Fatalf("connections = %v, want [true false]", connections)
	}
	if w.Connected() {
		t.Fatal("Connected() after unplugging = true, want false")
	}
}
```
The test calls `poll` directly (no `Watch`): it never waits for an animation frame.

## Stage 3 — documentation
`README.md` (replace the one `gonew` wrote), these four sections in this order:
- **Why This Exists** — a gamepad button fires no browser event; the page must poll and compare. Without: a
  `requestAnimationFrame` loop, `navigator.getGamepads()`, a previous-state table and edge detection in every app.
  With: `gamepad.Watch(gamepad.Handlers{ButtonPressed: takePhoto})`. Link [MDN Gamepad API](https://developer.mozilla.org/en-US/docs/Web/API/Gamepad_API/Using_the_Gamepad_API).
- **Before You Start** — browser only (outside it `Watch` never calls back); the browser shows a gamepad only after
  one of its buttons is pressed on the page, so "connected" appears on the first press, which also counts as a press.
- **Step-by-Step Guide** — the example of the package comment in `gamepad.go`, complete; link to [gamepad.go](../gamepad.go).
- **Documentation Map** — table: `docs/ARCHITECTURE.md` | how polling and edge detection work; `docs/diagrams/PRESS.md` | the flow.

`docs/ARCHITECTURE.md` (4 sections: Purpose, Components — `presses`, `Watcher` —, Flow — one poll per frame, compare,
call —, Decisions — polling because there is no event; any button because the devices served have one; connection
from polling, not from the `gamepadconnected` event, so there is one source of truth).

`docs/diagrams/PRESS.md`: context line, then
```mermaid
flowchart TD
  A[animation frame] --> B[navigator.getGamepads]
  B --> C{gamepad in slot?}
  C -- no --> D[forget slot]
  C -- yes --> E[read buttons]
  E --> F{button down now and up before?}
  F -- yes --> G[ButtonPressed]
  F -- no --> H[nothing]
  D --> I{any gamepad visible changed?}
  G --> I
  H --> I
  I -- yes --> J[ConnectionChanged]
```
and a numbered walkthrough of the nodes.

`docs/TESTS.md`:
```
| Test | Rule |
|---|---|
| [TestPresses_OncePerPress](../presses_test.go) | a held button counts once |
| [TestPresses_FirstSightCountsHeldButton](../presses_test.go) | a gamepad first seen with a button down counts it |
| [TestPresses_SlotsAreIndependent](../presses_test.go) | two gamepads do not mix |
| [TestPresses_ForgetStartsClean](../presses_test.go) | a gamepad plugged in again starts clean |
| [TestWatcher_PressAndConnection](../gamepad_wasm_test.go) | presses and connect/disconnect through the browser API |
```

## Delivery check
```bash
gotest
```
It must pass (it builds, vets and runs the native and the browser tests). A PR that does not compile, or whose tests
could not run, is a failed delivery.

| Stage | Files |
|---|---|
| 1 | `gamepad.go`, `presses_test.go` |
| 2 | `gamepad_wasm.go`, `gamepad_nowasm.go`, `gamepad_wasm_test.go` |
| 3 | `README.md`, `docs/ARCHITECTURE.md`, `docs/diagrams/PRESS.md`, `docs/TESTS.md` |
