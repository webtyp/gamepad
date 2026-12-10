package gamepad

import "testing"

// update runs p.Update and returns the buttons it reported as gone down, in order.
func update(p *ButtonPresses, slot int, pressed []bool) []int {
	var down []int
	p.Update(slot, pressed, func(button int) { down = append(down, button) })
	return down
}

func same(got, want []int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func TestPresses_OncePerPressNamingTheButton(t *testing.T) {
	var p ButtonPresses
	if got := update(&p, 0, []bool{false, false}); len(got) != 0 {
		t.Fatalf("all released: got presses %v, want none", got)
	}
	if got := update(&p, 0, []bool{false, true}); !same(got, []int{1}) {
		t.Fatalf("button 1 down: got %v, want [1]", got)
	}
	if got := update(&p, 0, []bool{false, true}); len(got) != 0 {
		t.Fatalf("button 1 held: got %v, want none", got)
	}
	if got := update(&p, 0, []bool{false, false}); len(got) != 0 {
		t.Fatalf("button 1 released: got %v, want none", got)
	}
	if got := update(&p, 0, []bool{true, true}); !same(got, []int{0, 1}) {
		t.Fatalf("two buttons down at once: got %v, want [0 1]", got)
	}
}

func TestPresses_FirstSightCountsHeldButton(t *testing.T) {
	var p ButtonPresses
	if got := update(&p, 2, []bool{true}); !same(got, []int{0}) {
		t.Fatalf("gamepad first seen with its button down: got %v, want [0]", got)
	}
}

func TestPresses_SlotsAreIndependent(t *testing.T) {
	var p ButtonPresses
	update(&p, 0, []bool{true})
	if got := update(&p, 1, []bool{true}); !same(got, []int{0}) {
		t.Fatalf("second gamepad press: got %v, want [0]", got)
	}
}

func TestPresses_ForgetStartsClean(t *testing.T) {
	var p ButtonPresses
	update(&p, 0, []bool{true})
	p.Forget(0)
	if got := update(&p, 0, []bool{true}); !same(got, []int{0}) {
		t.Fatalf("plugged in again with button down: got %v, want [0]", got)
	}
}
