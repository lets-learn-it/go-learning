package main

import (
	"errors"
	"fmt"
)

// errors.Join (Go 1.20+) combines multiple errors into a single error.
// The joined error's Error() method concatenates messages with newlines.
// errors.Is and errors.As traverse ALL joined errors.
//
// fmt.Errorf with multiple %w also creates a multi-error (Go 1.20+).

var (
	ErrNameRequired  = errors.New("name is required")
	ErrEmailRequired = errors.New("email is required")
	ErrNameTooLong   = errors.New("name too long (max 50)")
	ErrAuth          = errors.New("auth failed")
	ErrNetwork       = errors.New("network unreachable")
)

// ─── errors.Join: combining a slice of errors ───

func validateForm(name, email string) error {
	var errs []error

	if name == "" {
		errs = append(errs, ErrNameRequired)
	}
	if email == "" {
		errs = append(errs, ErrEmailRequired)
	}
	if len(name) > 50 {
		errs = append(errs, ErrNameTooLong)
	}

	// errors.Join returns nil if all elements are nil or slice is empty
	return errors.Join(errs...)
}

// ─── Multiple %w in a single fmt.Errorf (Go 1.20+) ───

func failBoth() error {
	return fmt.Errorf("service down: %w and %w", ErrAuth, ErrNetwork)
}

func main() {
	// ─── errors.Join ───
	fmt.Println("=== errors.Join ===")
	err := validateForm("", "")
	if err != nil {
		fmt.Println("Joined error message:")
		fmt.Println(err)
		// Output is newline-separated:
		//   name is required
		//   email is required

		fmt.Println()

		// errors.Is works on each individual error in the join
		fmt.Println("Is ErrNameRequired?", errors.Is(err, ErrNameRequired))   // true
		fmt.Println("Is ErrEmailRequired?", errors.Is(err, ErrEmailRequired)) // true
		fmt.Println("Is ErrNameTooLong?", errors.Is(err, ErrNameTooLong))     // false (name was empty, not too long)
	}

	fmt.Println()

	// Join with nil errors — they are filtered out
	fmt.Println("=== errors.Join with nils ===")
	mixed := errors.Join(nil, ErrAuth, nil, ErrNetwork, nil)
	fmt.Println("Joined (nils filtered):", mixed)

	// Join of all nils returns nil
	allNil := errors.Join(nil, nil, nil)
	fmt.Println("All nils:", allNil) // <nil>

	fmt.Println()

	// ─── Multiple %w wrapping ───
	fmt.Println("=== Multiple %w in fmt.Errorf ===")
	err = failBoth()
	fmt.Println("Error:", err)
	fmt.Println("Is ErrAuth?", errors.Is(err, ErrAuth))       // true
	fmt.Println("Is ErrNetwork?", errors.Is(err, ErrNetwork)) // true
}
