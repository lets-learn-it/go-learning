package main

import (
	"errors"
	"fmt"
	"io/fs"
)

// errors.Is checks whether any error in the chain matches a target value.
// It traverses the Unwrap chain automatically.
// Use errors.Is for sentinel error comparison (instead of ==).

var (
	ErrPermission = errors.New("permission denied")
	ErrTimeout    = errors.New("operation timed out")
)

func readConfig() error {
	return fmt.Errorf("readConfig: %w", openFile())
}

func openFile() error {
	return fmt.Errorf("openFile(/etc/app.conf): %w", ErrPermission)
}

func main() {
	err := readConfig()
	fmt.Println("Error:", err)

	// errors.Is traverses the chain
	if errors.Is(err, ErrPermission) {
		fmt.Println("-> matched ErrPermission (even through wrapping)")
	}

	if !errors.Is(err, ErrTimeout) {
		fmt.Println("-> not a timeout error")
	}

	// Works with stdlib sentinel errors too
	var pathErr error = &fs.PathError{
		Op:   "open",
		Path: "/etc/shadow",
		Err:  fs.ErrPermission,
	}
	wrapped := fmt.Errorf("config load: %w", pathErr)

	if errors.Is(wrapped, fs.ErrPermission) {
		fmt.Println("-> stdlib: matched fs.ErrPermission through PathError")
	}
}
