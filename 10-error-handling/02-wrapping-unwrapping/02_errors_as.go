package main

import (
	"errors"
	"fmt"
	"io/fs"
)

// errors.As finds the first error in the chain that matches the target type,
// and sets the target pointer to that error value.
// Use errors.As when you need to access fields/methods of a specific error type.

type QueryError struct {
	Query   string
	Message string
}

func (e *QueryError) Error() string {
	return fmt.Sprintf("query %q: %s", e.Query, e.Message)
}

func executeQuery(q string) error {
	return &QueryError{Query: q, Message: "syntax error near SELECT"}
}

func runReport() error {
	err := executeQuery("SELCT * FROM users")
	if err != nil {
		return fmt.Errorf("runReport: %w", err)
	}
	return nil
}

func main() {
	err := runReport()
	fmt.Println("Error:", err)

	// errors.As extracts the typed error from the chain
	var qe *QueryError
	if errors.As(err, &qe) {
		fmt.Printf("-> Query that failed: %q\n", qe.Query)
		fmt.Printf("-> Message: %s\n", qe.Message)
	}

	// Works with stdlib types
	pathErr := &fs.PathError{Op: "read", Path: "/tmp/data.csv", Err: fs.ErrNotExist}
	wrapped := fmt.Errorf("load data: %w", pathErr)

	var pe *fs.PathError
	if errors.As(wrapped, &pe) {
		fmt.Printf("-> Path: %s, Op: %s\n", pe.Path, pe.Op)
	}
}
