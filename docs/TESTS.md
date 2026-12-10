| Test | Rule |
|---|---|
| [TestPresses_OncePerPressNamingTheButton](../presses_test.go) | a held button counts once; each press names its button (`[false, true]` → 1; `[true, true]` from all up → 0 then 1) |
| [TestPresses_FirstSightCountsHeldButton](../presses_test.go) | a gamepad first seen with a button down counts it |
| [TestPresses_SlotsAreIndependent](../presses_test.go) | two gamepads do not mix |
| [TestPresses_ForgetStartsClean](../presses_test.go) | a gamepad plugged in again starts clean |
| [TestWatcher_PressAndConnection](../frontend/watch_test.go) | presses and connect/disconnect through the browser API |
| [TestSimulateJoystick_TheJKeyPressesAButton](../frontend/simulate_test.go) | `SimulateJoystick()` with no real pad: no joystick before the first J; J down, held, up → connected and one press of button 0; a J typed in an `<input>` presses nothing |
