package practice

import "testing"

func TestStack(t *testing.T) {
	s := &Stack{}

	if !s.IsEmpty() {
		t.Fatal("new stack should be empty")
	}

	s.Push(1)
	s.Push(2)
	s.Push(3)

	if v, ok := s.Peek(); !ok || v != 3 {
		t.Fatalf("Peek() = %v, %v, want 3, true", v, ok)
	}

	if v, ok := s.Pop(); !ok || v != 3 {
		t.Fatalf("Pop() = %v, %v, want 3, true", v, ok)
	}
	if v, ok := s.Pop(); !ok || v != 2 {
		t.Fatalf("Pop() = %v, %v, want 2, true", v, ok)
	}
	if v, ok := s.Pop(); !ok || v != 1 {
		t.Fatalf("Pop() = %v, %v, want 1, true", v, ok)
	}

	if !s.IsEmpty() {
		t.Fatal("stack should be empty after all pops")
	}

	if _, ok := s.Pop(); ok {
		t.Fatal("Pop() on empty stack should return ok=false")
	}
}
