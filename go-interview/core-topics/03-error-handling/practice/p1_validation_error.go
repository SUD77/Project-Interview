package practice

// P1. Custom error type
//
// Create a ValidationError struct with Field and Message fields.
// Implement the error interface on it.
// Write a validate(age int) error function that returns a ValidationError
// when age < 0, and nil otherwise.

type ValidationError struct {
	// TODO: add Field and Message fields
}

func (e *ValidationError) Error() string {
	// TODO: implement
	return ""
}

func validate(age int) error {
	// TODO: implement
	return nil
}
