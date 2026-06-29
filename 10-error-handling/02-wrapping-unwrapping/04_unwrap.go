package main

import (
	"errors"
	"fmt"
)

// errors.Unwrap returns the result of calling the Unwrap method on err.
// If err does not implement Unwrap, it returns nil.
// Usually you don't call Unwrap directly — use errors.Is/As instead.
// But it's useful to understand how the chain works.

var ErrBase = errors.New("base error")

func layer1() error {
	return fmt.Errorf("layer1: %w", ErrBase)
}

func layer2() error {
	return fmt.Errorf("layer2: %w", layer1())
}

func layer3() error {
	return fmt.Errorf("layer3: %w", layer2())
}

func main() {
	err := layer3()
	fmt.Println("Full error:", err)

	// Manually unwrap each layer
	fmt.Println("\nUnwrapping layer by layer:")
	current := err
	for current != nil {
		fmt.Printf("  -> %s\n", current)
		current = errors.Unwrap(current)
	}

	// The deepest unwrapped error is the sentinel
	fmt.Println("\nerrors.Is still works across all layers:")
	fmt.Println("  Is ErrBase?", errors.Is(err, ErrBase))
}
