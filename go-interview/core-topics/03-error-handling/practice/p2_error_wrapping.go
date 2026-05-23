package practice

import "errors"

// P2. Error wrapping chain
//
// Write a function fetchUser(id int) error that wraps a sentinel error
// ErrNotFound with context (e.g. "fetchUser 42: not found").
// Use fmt.Errorf with %w to wrap.
//
// Then write checkUser(id int) that calls fetchUser and uses errors.Is
// to check if the underlying error is ErrNotFound.

var ErrNotFound = errors.New("not found")

func fetchUser(id int) error {
	// TODO: always return ErrNotFound wrapped with context
	return nil
}

func checkUser(id int) bool {
	// TODO: return true if fetchUser returns an ErrNotFound error
	return false
}
