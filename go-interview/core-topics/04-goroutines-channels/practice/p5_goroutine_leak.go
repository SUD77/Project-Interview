package practice

// P5. Goroutine leak — fix it
//
// The function below leaks a goroutine: if the caller never reads from
// the returned channel, the goroutine blocks forever on the send.
//
// Fix it so the goroutine exits cleanly even if nobody reads the result.
// Use a done channel (or context) to signal cancellation.
//
// Buggy version (do NOT change this comment — understand the problem first):
//
//   func fetchData() <-chan int {
//       ch := make(chan int)   // unbuffered — blocks until someone reads
//       go func() {
//           result := compute()
//           ch <- result       // leaks if caller ignores ch
//       }()
//       return ch
//   }

func compute() int {
	return 42
}

// FetchData is the fixed version. Add a done channel so the goroutine
// can exit if the caller is no longer interested.
func FetchData(done <-chan struct{}) <-chan int {
	// TODO: implement — send compute() result, but exit if done is closed
	return nil
}
