package main

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"golang.org/x/sync/errgroup"
)

// errgroup.Group manages a collection of goroutines that return errors.
// If any goroutine returns an error, the group's Wait() returns that first error.
// With errgroup.WithContext, it also cancels the derived context on first error.

func fetchURL(ctx context.Context, url string) error {
	// Simulate variable latency
	delay := time.Duration(rand.Intn(100)) * time.Millisecond

	select {
	case <-time.After(delay):
		if url == "https://fail.example.com" {
			return fmt.Errorf("fetch %s: connection refused", url)
		}
		fmt.Printf("  fetched %s (%v)\n", url, delay)
		return nil
	case <-ctx.Done():
		return fmt.Errorf("fetch %s: %w", url, ctx.Err())
	}
}

func main() {
	urls := []string{
		"https://api.example.com/users",
		"https://api.example.com/posts",
		"https://fail.example.com",
		"https://api.example.com/comments",
	}

	// ─── Basic errgroup ───
	fmt.Println("Basic errgroup:")
	g := new(errgroup.Group)

	for _, url := range urls {
		g.Go(func() error {
			return fetchURL(context.Background(), url)
		})
	}

	if err := g.Wait(); err != nil {
		fmt.Println("  Group error:", err)
	}

	fmt.Println()

	// ─── errgroup with context (cancels other goroutines on first error) ───
	fmt.Println("errgroup with context cancellation:")
	g2, ctx := errgroup.WithContext(context.Background())

	for _, url := range urls {
		g2.Go(func() error {
			return fetchURL(ctx, url)
		})
	}

	if err := g2.Wait(); err != nil {
		fmt.Println("  Group error:", err)
	}

	fmt.Println()

	// ─── errgroup with concurrency limit ───
	fmt.Println("errgroup with limit (2 concurrent):")
	g3 := new(errgroup.Group)
	g3.SetLimit(2)

	for _, url := range urls[:3] { // only first 3 (no fail)
		g3.Go(func() error {
			return fetchURL(context.Background(), url)
		})
	}

	if err := g3.Wait(); err != nil {
		fmt.Println("  Group error:", err)
	} else {
		fmt.Println("  All succeeded")
	}
}
