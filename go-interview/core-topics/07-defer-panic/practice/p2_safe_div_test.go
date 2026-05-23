package practice

import "testing"

func TestSafeDiv(t *testing.T) {
	v, err := SafeDiv(10, 2)
	if err != nil || v != 5 {
		t.Errorf("SafeDiv(10,2) = %d, %v; want 5, nil", v, err)
	}

	v, err = SafeDiv(10, 0)
	if err == nil {
		t.Errorf("SafeDiv(10,0) should return an error, got val=%d", v)
	}
}
