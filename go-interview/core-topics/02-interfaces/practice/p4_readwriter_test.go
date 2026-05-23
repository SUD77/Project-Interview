package practice

import "testing"

func TestBuffer(t *testing.T) {
	var rw ReadWriter = &Buffer{}

	rw.Write("hello")
	rw.Write(" world")

	got := rw.Read()
	if got == "" {
		t.Error("Read() returned empty string after two Writes")
	}
}
