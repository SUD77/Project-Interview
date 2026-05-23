package practice

import "testing"

func TestStack(t *testing.T) {
	s := &Stack{}

	v, ok := s.Pop()
	if ok {
		t.Fatalf("Pop() on empty stack returned ok=true, val=%d", v)
	}

	s.Push(10)
	s.Push(20)
	s.Push(30)

	if v, ok := s.Pop(); !ok || v != 30 {
		t.Errorf("Pop() = %d, %v; want 30, true", v, ok)
	}
	if v, ok := s.Pop(); !ok || v != 20 {
		t.Errorf("Pop() = %d, %v; want 20, true", v, ok)
	}
	if v, ok := s.Pop(); !ok || v != 10 {
		t.Errorf("Pop() = %d, %v; want 10, true", v, ok)
	}
	if _, ok := s.Pop(); ok {
		t.Error("Pop() on empty stack should return ok=false")
	}
}
