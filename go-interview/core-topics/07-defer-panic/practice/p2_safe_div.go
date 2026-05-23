package practice

// P2. Safe division
//
// Write SafeDiv(a, b int) (result int, err error) that uses recover
// to catch a division-by-zero panic and return it as an error instead.
//
// SafeDiv(10, 2)  → 5, nil
// SafeDiv(10, 0)  → 0, error("division by zero")

func SafeDiv(a, b int) (result int, err error) {
	// TODO: implement using defer + recover
	return a / b, nil
}
