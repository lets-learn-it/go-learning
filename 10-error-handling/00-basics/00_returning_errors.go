package main

import (
	"errors"
	"fmt"
)

// In Go, errors are values. Functions return an error as the last return value.
// The caller is responsible for checking and handling the error.

func divide(a int, b int) (float64, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return float64(a) / float64(b), nil
}

func main() {
	// successful call
	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.2f\n", result)
	}

	// failing call
	result, err = divide(5, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("5 / 0 = %.2f\n", result)
	}
}
