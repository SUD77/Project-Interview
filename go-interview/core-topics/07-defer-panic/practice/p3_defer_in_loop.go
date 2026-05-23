package practice

import "strings"

// P3. Defer in loop — fix it
//
// The buggy version calls defer inside a loop, so files are only closed
// when the function returns — not after each iteration. Under load this
// exhausts file descriptors.
//
// Buggy version (understand the problem first):
//
//   func processFiles(names []string) error {
//       for _, name := range names {
//           f, err := os.Open(name)
//           if err != nil { return err }
//           defer f.Close()           // ← wrong: deferred until function returns
//           process(f)
//       }
//       return nil
//   }
//
// Fix: extract the per-file work into a helper function so defer fires
// at the end of each call, not at the end of the outer function.
//
// For testability, this version works on strings instead of real files.

func processLine(line string) string {
	return strings.ToUpper(line)
}

// ProcessLines is the fixed version.
// It processes each line by calling the helper, closing resources per iteration.
func ProcessLines(lines []string) []string {
	// TODO: implement correctly — no defer inside the loop
	return nil
}
