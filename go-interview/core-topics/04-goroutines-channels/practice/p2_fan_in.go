package practice

// P2. Fan-out / fan-in
//
// Write a Merge function that merges multiple read-only int channels
// into one output channel.
// All values from every input channel must appear on the output.
// The output channel must be closed when all inputs are exhausted.
//
// Signature:
//   Merge(channels ...<-chan int) <-chan int

func Merge(channels ...<-chan int) <-chan int {
	// TODO: implement
	return nil
}
