# Architecture — gamepad

## Purpose

Turn the state of every gamepad, read by polling, into one call per press of any button and one call when the first
gamepad appears or the last one leaves.

## Components

The repo has the three places of every webtyp repo (BUILD_DESTINATIONS D25): the root is shared, `frontend/` runs only
in the browser; there is no `backend/` (nothing to do on a server). No build tag.

- `ButtonPresses` (`gamepad.go`, root): remembers which buttons were down on the previous poll, per gamepad slot, and
  counts the buttons that went from up to down. Pure Go, tested natively.
- `Watcher` (`frontend/watch.go`): polls `navigator.getGamepads()` once per animation frame, feeds `ButtonPresses`,
  calls the handlers. Reuses one slice for the buttons: no allocation per frame. Tested in the browser.

## Flow

See [diagrams/PRESS.md](diagrams/PRESS.md): frame → read every slot → find each button that went down → call `ButtonPressed(button)` →
compare «any gamepad visible» with the last poll → call `ConnectionChanged` when it changed.

## Decisions

- **Polling**, because the Gamepad API has no button event (W3C Gamepad).
- **Any button**: the devices served (foot switch, endoscope button) have one.
- **Connection from polling**, not from `gamepadconnected`: one source of truth for «connected».
