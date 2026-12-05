package gamepad

import "testing"

func TestPresses_OncePerPress(t *testing.T) {
	var p ButtonPresses
	if n := p.Update(0, []bool{false, false}); n != 0 {
		t.Fatalf("all released: got %d presses, want 0", n)
	}
	if n := p.Update(0, []bool{true, false}); n != 1 {
		t.Fatalf("button 0 down: got %d, want 1", n)
	}
	if n := p.Update(0, []bool{true, false}); n != 0 {
		t.Fatalf("button 0 held: got %d, want 0", n)
	}
	if n := p.Update(0, []bool{false, false}); n != 0 {
		t.Fatalf("button 0 released: got %d, want 0", n)
	}
	if n := p.Update(0, []bool{true, true}); n != 2 {
		t.Fatalf("two buttons down at once: got %d, want 2", n)
	}
}

func TestPresses_FirstSightCountsHeldButton(t *testing.T) {
	var p ButtonPresses
	if n := p.Update(2, []bool{true}); n != 1 {
		t.Fatalf("gamepad first seen with its button down: got %d, want 1", n)
	}
}

func TestPresses_SlotsAreIndependent(t *testing.T) {
	var p ButtonPresses
	p.Update(0, []bool{true})
	if n := p.Update(1, []bool{true}); n != 1 {
		t.Fatalf("second gamepad press: got %d, want 1", n)
	}
}

func TestPresses_ForgetStartsClean(t *testing.T) {
	var p ButtonPresses
	p.Update(0, []bool{true})
	p.Forget(0)
	if n := p.Update(0, []bool{true}); n != 1 {
		t.Fatalf("plugged in again with button down: got %d, want 1", n)
	}
}
