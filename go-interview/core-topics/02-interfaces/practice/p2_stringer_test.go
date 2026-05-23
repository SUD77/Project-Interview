package practice

import (
	"fmt"
	"testing"
)

type testStringer struct{ val string }

func (t testStringer) String() string { return t.val }

func TestPrintAll(t *testing.T) {
	items := []fmt.Stringer{
		testStringer{"hello"},
		testStringer{"world"},
	}
	// PrintAll should not panic
	PrintAll(items)
	PrintAll([]fmt.Stringer{})
}
