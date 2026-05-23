package practice

// P1. Worker pool
//
// Implement a worker pool: spawn n goroutines that each read from a jobs
// channel and send results to a results channel.
// Each job is an int; each result is job * job (square it).
//
// Signature:
//   WorkerPool(n int, jobs <-chan int, results chan<- int)
//
// The caller is responsible for closing the jobs channel when done.
// WorkerPool must close the results channel when all workers finish.

func WorkerPool(n int, jobs <-chan int, results chan<- int) {
	// TODO: implement
}
