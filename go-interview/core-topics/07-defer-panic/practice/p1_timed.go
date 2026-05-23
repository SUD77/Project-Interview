package practice

import "time"

// P1. Timed function
//
// Write Timed(name string, fn func()) that prints how long fn took using defer.
// The defer must capture the start time before fn runs.
//
// Example output:
//   "fetchData took 120ms"
//
// Hint: defer executes a function call — use an immediately-invoked closure
// to capture time.Now() at the point of the defer statement.

func Timed(name string, fn func()) {
	// TODO: implement using defer
	_ = time.Now() // hint: capture start here
	fn()
}
