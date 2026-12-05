| Test | Rule |
|---|---|
| [TestPresses_OncePerPress](../presses_test.go) | a held button counts once |
| [TestPresses_FirstSightCountsHeldButton](../presses_test.go) | a gamepad first seen with a button down counts it |
| [TestPresses_SlotsAreIndependent](../presses_test.go) | two gamepads do not mix |
| [TestPresses_ForgetStartsClean](../presses_test.go) | a gamepad plugged in again starts clean |
| [TestWatcher_PressAndConnection](../frontend/watch_test.go) | presses and connect/disconnect through the browser API |
