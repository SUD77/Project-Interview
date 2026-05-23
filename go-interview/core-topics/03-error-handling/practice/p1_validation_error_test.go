package practice

import (
	"errors"
	"testing"
)

func TestValidationError(t *testing.T) {
	err := validate(-1)
	if err == nil {
		t.Fatal("validate(-1) should return an error")
	}

	var ve *ValidationError
	if !errors.As(err, &ve) {
		t.Fatalf("expected *ValidationError, got %T", err)
	}
	if ve.Field == "" {
		t.Error("ValidationError.Field should not be empty")
	}
	if ve.Message == "" {
		t.Error("ValidationError.Message should not be empty")
	}

	if err := validate(25); err != nil {
		t.Errorf("validate(25) should return nil, got %v", err)
	}
}
