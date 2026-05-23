package practice

// P3. Pipeline
//
// Implement a two-stage pipeline:
//
//   Generate(nums ...int) <-chan int
//     — sends each number onto a channel, then closes it.
//
//   Square(in <-chan int) <-chan int
//     — reads from in, sends n*n onto a new channel, closes when in closes.
//
// Example:
//   ch := Square(Generate(1, 2, 3))
//   // ch produces: 1, 4, 9

func Generate(nums ...int) <-chan int {
	// TODO: implement
	return nil
}

func Square(in <-chan int) <-chan int {
	// TODO: implement
	return nil
}
