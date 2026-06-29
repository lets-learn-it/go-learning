package main

import (
	"errors"
	"fmt"
)

// Wrapping errors with %w verb in fmt.Errorf adds context while preserving
// the original error for inspection via errors.Is() and errors.As().

var ErrDatabase = errors.New("database error")

func queryDB(query string) error {
	if query == "" {
		return ErrDatabase
	}
	return nil
}

func getUser(id int) error {
	err := queryDB("")
	if err != nil {
		// %w wraps the error — the original is still accessible
		return fmt.Errorf("getUser(id=%d): %w", id, err)
	}
	return nil
}

func handleRequest(userID int) error {
	err := getUser(userID)
	if err != nil {
		// Multiple layers of wrapping build a chain
		return fmt.Errorf("handleRequest: %w", err)
	}
	return nil
}

func main() {
	err := handleRequest(42)
	fmt.Println("Error:", err)
	// Output: handleRequest: getUser(id=42): database error

	// The wrapped sentinel error is still reachable
	fmt.Println("Is ErrDatabase?", errors.Is(err, ErrDatabase))
}
