package practice

import (
	"errors"
	"time"
)

// P4. Timeout on channel
//
// Write ReceiveWithTimeout(ch <-chan int, d time.Duration) (int, error)
// that returns the value from ch if one arrives within d,
// or returns 0 and ErrTimeout if the duration elapses first.

var ErrTimeout = errors.New("timeout")

func ReceiveWithTimeout(ch <-chan int, d time.Duration) (int, error) {
	// TODO: implement using select + time.After
	return 0, nil
}
