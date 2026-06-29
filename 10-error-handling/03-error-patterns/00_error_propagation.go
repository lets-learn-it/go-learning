package main

import (
	"errors"
	"fmt"
)

// Idiomatic Go: propagate errors up the call stack with added context.
// Each layer adds its own context using fmt.Errorf with %w.

var ErrInvalidConfig = errors.New("invalid configuration")

func loadConfig() error {
	return ErrInvalidConfig
}

func initService() error {
	if err := loadConfig(); err != nil {
		return fmt.Errorf("initService: %w", err)
	}
	return nil
}

func startApp() error {
	if err := initService(); err != nil {
		return fmt.Errorf("startApp: %w", err)
	}
	return nil
}

func main() {
	if err := startApp(); err != nil {
		// The full chain of context is visible
		fmt.Println(err)
		// startApp: initService: invalid configuration

		// But you can still match the root cause
		if errors.Is(err, ErrInvalidConfig) {
			fmt.Println("Root cause: bad config — check your config file")
		}
	}
}
