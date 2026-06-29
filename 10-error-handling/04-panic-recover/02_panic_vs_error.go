package main

import (
	"errors"
	"fmt"
	"net/http"
)

// Panic vs Error — when to use which:
//
// Use ERROR when:
//   - The condition is expected and recoverable (file not found, bad input, network timeout)
//   - The caller can/should decide how to handle it
//   - It's part of the normal control flow
//
// Use PANIC when:
//   - The program is in an unrecoverable state (bug, violated invariant)
//   - During init if a required dependency is missing
//   - In Must* helper functions that wrap fallible constructors for startup

// MustParsePort panics if port is invalid — use only during init
func MustParsePort(port int) int {
	if port < 1 || port > 65535 {
		panic(fmt.Sprintf("invalid port: %d", port))
	}
	return port
}

// parsePort returns an error — safe for runtime use
func parsePort(port int) (int, error) {
	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid port: %d (must be 1-65535)", port)
	}
	return port, nil
}

// HTTP handler using recover as safety net (common pattern in servers)
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				fmt.Printf("PANIC in %s %s: %v\n", r.Method, r.URL.Path, rec)
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func main() {
	// ─── Error path: graceful handling ───
	port, err := parsePort(99999)
	if err != nil {
		fmt.Println("Error:", err)
	}

	port, err = parsePort(8080)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Port:", port)
	}

	// ─── Panic path: program startup ───
	// MustParsePort is fine at init time — fail fast if config is wrong
	serverPort := MustParsePort(3000)
	fmt.Println("Server port:", serverPort)

	// ─── Anti-pattern: don't use panic for expected conditions ───
	// BAD: panic("user not found")
	// GOOD:
	err = errors.New("user not found")
	fmt.Println("Proper error:", err)

	// Uncomment to see panic:
	// MustParsePort(-1)
}
