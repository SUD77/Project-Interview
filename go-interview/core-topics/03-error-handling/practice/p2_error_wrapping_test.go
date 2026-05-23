package practice

import (
	"errors"
	"testing"
)

func TestFetchUser(t *testing.T) {
	err := fetchUser(42)
	if err == nil {
		t.Fatal("fetchUser should always return an error")
	}
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("errors.Is(err, ErrNotFound) = false, want true; err = %v", err)
	}
}

func TestCheckUser(t *testing.T) {
	if !checkUser(1) {
		t.Error("checkUser should return true when fetchUser wraps ErrNotFound")
	}
}
