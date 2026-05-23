package practice

// P4. Interface composition
//
// Define a ReadWriter interface by composing Reader and Writer interfaces.
// Implement a Buffer type that satisfies ReadWriter.
//
// Your Reader:  Read() string
// Your Writer:  Write(s string)
// ReadWriter:   embeds both

type Reader interface {
	// TODO: define Read method
}

type Writer interface {
	// TODO: define Write method
}

type ReadWriter interface {
	// TODO: embed Reader and Writer
}

type Buffer struct {
	// TODO: add fields
}

// TODO: implement Read and Write on Buffer
