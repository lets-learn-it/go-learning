package main

import (
	"errors"
	"fmt"
	"io/fs"
)

// errors.AsType[T] (Go 1.26+) is the generic version of errors.As.
// Instead of declaring a variable and passing a pointer, it returns (T, bool).
//
// Old way (errors.As):
//   var pe *fs.PathError
//   if errors.As(err, &pe) { ... }
//
// New way (errors.AsType):
//   if pe, ok := errors.AsType[*fs.PathError](err); ok { ... }
//
// Benefits:
// - No need to pre-declare a typed variable
// - Cleaner one-liner, especially in if-statements
// - Type-safe at compile time via generics

type NetworkError struct {
	Host    string
	Port    int
	Message string
}

func (e *NetworkError) Error() string {
	return fmt.Sprintf("network: %s:%d - %s", e.Host, e.Port, e.Message)
}

type TimeoutError struct {
	DurationMs int
	Operation  string
}

func (e *TimeoutError) Error() string {
	return fmt.Sprintf("timeout: %s after %dms", e.Operation, e.DurationMs)
}

func connectToService() error {
	inner := &TimeoutError{DurationMs: 5000, Operation: "TCP handshake"}
	return fmt.Errorf("connectToService: %w",
		fmt.Errorf("dial %s:%d: %w", "api.example.com", 443, inner))
}

func main() {
	err := connectToService()
	fmt.Println("Error:", err)

	// ─── Using errors.AsType (Go 1.26) ───

	// Extract TimeoutError from the chain — single clean expression
	if te, ok := errors.AsType[*TimeoutError](err); ok {
		fmt.Printf("\n[AsType] Timeout detected:\n")
		fmt.Printf("  Operation: %s\n", te.Operation)
		fmt.Printf("  Duration:  %dms\n", te.DurationMs)
	}

	// When the type is NOT in the chain, ok is false
	if _, ok := errors.AsType[*NetworkError](err); !ok {
		fmt.Println("\n[AsType] No NetworkError in chain (expected)")
	}

	// ─── Comparison with errors.As (old way) ───

	// Same check with errors.As requires pre-declaring the variable
	var te2 *TimeoutError
	if errors.As(err, &te2) {
		fmt.Printf("\n[As] Timeout detected: %s (%dms)\n", te2.Operation, te2.DurationMs)
	}

	// ─── Works with stdlib types too ───

	fsErr := fmt.Errorf("config: %w", &fs.PathError{
		Op:   "open",
		Path: "/etc/app.yaml",
		Err:  fs.ErrNotExist,
	})

	if pe, ok := errors.AsType[*fs.PathError](fsErr); ok {
		fmt.Printf("\n[AsType] PathError -> Op: %s, Path: %s\n", pe.Op, pe.Path)
	}

	// ─── Using in switch-like pattern ───

	fmt.Println("\n[AsType] Classifying error:")
	classifyError(err)
	classifyError(fsErr)
	classifyError(errors.New("unknown issue"))
}

func classifyError(err error) {
	switch {
	case func() bool { _, ok := errors.AsType[*TimeoutError](err); return ok }():
		te, _ := errors.AsType[*TimeoutError](err)
		fmt.Printf("  -> Timeout (%s)\n", te.Operation)
	case func() bool { _, ok := errors.AsType[*fs.PathError](err); return ok }():
		pe, _ := errors.AsType[*fs.PathError](err)
		fmt.Printf("  -> File error (%s)\n", pe.Path)
	default:
		fmt.Printf("  -> Unclassified: %s\n", err)
	}
}
