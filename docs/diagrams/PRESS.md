# One poll of the gamepads

Context: `Watcher.poll`, run once per animation frame while the page is visible.

```mermaid
flowchart TD
  A[animation frame] --> B[navigator.getGamepads]
  B --> C{gamepad in slot?}
  C -- no --> D[Forget slot]
  C -- yes --> E[read buttons]
  E --> F{button down now and up before?}
  F -- yes --> G[ButtonPressed with the button index]
  F -- no --> H[nothing]
  D --> I{any gamepad visible changed?}
  G --> I
  H --> I
  I -- yes --> J[ConnectionChanged]
```

1. Each animation frame starts a poll.
2. `navigator.getGamepads()` returns one slot per gamepad the browser knows.
3. An empty slot is forgotten, so a gamepad plugged in again starts clean.
4. A gamepad's buttons are read into a reused slice.
5. A button down now and up on the previous poll is a press: `ButtonPressed` runs once for it, with that button's index.
6. A held button is not a new press.
7. When «any gamepad visible» differs from the previous poll, `ConnectionChanged` runs with the new value.
