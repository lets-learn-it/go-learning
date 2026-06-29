package main

import "fmt"

// recover() stops a panic and returns the value passed to panic().
// It only works inside a deferred function.
// Use it to prevent a panicking goroutine from crashing the entire program.

func safeDiv(a, b int) (result int, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("recovered panic: %v", r)
		}
	}()

	// This will panic if b == 0 (integer division by zero)
	return a / b, nil
}

func riskyOperation() {
	panic("something went terribly wrong")
}

func safeCall(fn func()) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("caught panic: %v", r)
		}
	}()
	fn()
	return nil
}

func main() {
	// Recover from integer division by zero
	result, err := safeDiv(10, 0)
	if err != nil {
		fmt.Println("safeDiv error:", err)
	} else {
		fmt.Println("safeDiv result:", result)
	}

	// Normal case still works
	result, err = safeDiv(10, 2)
	fmt.Println("safeDiv(10, 2) =", result, "err:", err)

	// Recover from arbitrary panic
	err = safeCall(riskyOperation)
	fmt.Println("safeCall error:", err)

	// Program continues running after recovery
	fmt.Println("Program still alive!")
}
