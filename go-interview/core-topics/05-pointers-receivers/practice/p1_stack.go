package practice

// P1. Stack with pointer receiver
//
// Implement a Stack backed by []int with Push and Pop using pointer receivers.
//
// Key point: a value receiver gets a copy of the struct, so mutations
// (like appending to the slice field) are not visible to the caller.
// Pointer receivers fix this.
//
// Methods:
//   Push(val int)
//   Pop() (int, bool)  — returns value and ok=false if empty

type Stack struct {
	// TODO: add fields
}

func (s *Stack) Push(val int) {
	// TODO: implement
}

func (s *Stack) Pop() (int, bool) {
	// TODO: implement
	return 0, false
}
