package main

import "fmt"

// The built-in error interface in Go:
//
//	type error interface {
//	    Error() string
//	}
//
// Any type that implements the Error() string method satisfies the error interface.

// ValidationError is a custom type that implements the error interface.
type ValidationError struct {
	Field   string
	Message string
}

func (v *ValidationError) Error() string {
	return fmt.Sprintf("validation failed on field %q: %s", v.Field, v.Message)
}

func validateAge(age int) error {
	if age < 0 {
		return &ValidationError{Field: "age", Message: "cannot be negative"}
	}
	if age > 150 {
		return &ValidationError{Field: "age", Message: "unrealistic value"}
	}
	return nil
}

func main() {
	ages := []int{25, -3, 200}

	for _, age := range ages {
		if err := validateAge(age); err != nil {
			fmt.Printf("age=%d -> %s\n", age, err)
		} else {
			fmt.Printf("age=%d -> valid\n", age)
		}
	}
}
