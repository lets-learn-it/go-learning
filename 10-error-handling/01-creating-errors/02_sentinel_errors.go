package main

import (
	"errors"
	"fmt"
)

// Sentinel errors are package-level variables that represent specific error conditions.
// They allow callers to check for specific errors using == or errors.Is().
// Convention: name them ErrXxx.

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrRateLimit    = errors.New("rate limit exceeded")
)

func getResource(id int, authorized bool) (string, error) {
	if !authorized {
		return "", ErrUnauthorized
	}
	if id == 99 {
		return "", ErrRateLimit
	}
	if id > 10 {
		return "", ErrNotFound
	}
	return fmt.Sprintf("resource_%d", id), nil
}

func main() {
	cases := []struct {
		id         int
		authorized bool
	}{
		{5, true},
		{15, true},
		{3, false},
		{99, true},
	}

	for _, c := range cases {
		res, err := getResource(c.id, c.authorized)
		switch {
		case err == nil:
			fmt.Printf("id=%d -> %s\n", c.id, res)
		case errors.Is(err, ErrUnauthorized):
			fmt.Printf("id=%d -> access denied\n", c.id)
		case errors.Is(err, ErrNotFound):
			fmt.Printf("id=%d -> resource does not exist\n", c.id)
		case errors.Is(err, ErrRateLimit):
			fmt.Printf("id=%d -> slow down, too many requests\n", c.id)
		}
	}
}
