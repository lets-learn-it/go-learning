package main
package main

import "fmt"

// panic stops normal execution of the current goroutine.
// The program unwinds the stack, running deferred functions, then crashes.
//
// When to use panic:
// - Unrecoverable programmer errors (e.g., nil map access, index out of range)
// - During initialization when the program cannot possibly proceed
// - Never for expected/handled conditions — use errors for those

func mustEnv(key, value string) string {
	if value == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return value
}

func accessSlice(s []int, i int) int {
	// This would panic naturally, but we can panic with better context
	if i >= len(s) || i < 0 {
		panic(fmt.Sprintf("index %d out of bounds for slice of length %d", i, len(s)))
	}
	return s[i]
}

func main() {
	// Deferred functions still run during a panic
	defer fmt.Println("(this runs even during panic)")

	// This works fine
	dbHost := mustEnv("DB_HOST", "localhost")
	fmt.Println("DB_HOST =", dbHost)

	// This will panic
	nums := []int{1, 2, 3}
	fmt.Println(accessSlice(nums, 1)) // ok

	fmt.Println(accessSlice(nums, 10)) // panics
}
