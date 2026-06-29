package main

import (
	"errors"
	"fmt"
	"strconv"
)

// Go functions return (result, error). The caller must handle both.
// This pattern makes error handling explicit — no hidden exceptions.

func parseInt(s string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("parseInt(%q): %w", s, err)
	}
	return n, nil
}

// Multiple named returns can simplify error handling
func divide(a, b string) (result float64, err error) {
	x, err := parseInt(a)
	if err != nil {
		return 0, err
	}

	y, err := parseInt(b)
	if err != nil {
		return 0, err
	}

	if y == 0 {
		return 0, errors.New("division by zero")
	}

	return float64(x) / float64(y), nil
}

func main() {
	cases := []struct{ a, b string }{
		{"10", "3"},
		{"abc", "2"},
		{"10", "0"},
		{"7", "xyz"},
	}

	for _, c := range cases {
		result, err := divide(c.a, c.b)
		if err != nil {
			fmt.Printf("divide(%q, %q) -> error: %s\n", c.a, c.b, err)
		} else {
			fmt.Printf("divide(%q, %q) -> %.2f\n", c.a, c.b, result)
		}
	}
}
