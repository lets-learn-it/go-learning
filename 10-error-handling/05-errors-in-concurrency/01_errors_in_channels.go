package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// When goroutines need to report errors back, channels are the idiomatic way.
// Common patterns:
// 1. Dedicated error channel
// 2. Result struct with value + error

type Result struct {
	TaskID int
	Value  string
	Err    error
}

func worker(id int, results chan<- Result) {
	// Simulate work
	time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)

	if id%3 == 0 {
		results <- Result{TaskID: id, Err: fmt.Errorf("task %d: simulated failure", id)}
		return
	}
	results <- Result{TaskID: id, Value: fmt.Sprintf("result_%d", id)}
}

func main() {
	// ─── Pattern 1: Result channel with value + error ───
	fmt.Println("Pattern 1: Result channel")

	const numTasks = 6
	results := make(chan Result, numTasks)

	for i := 1; i <= numTasks; i++ {
		go worker(i, results)
	}

	var errs []error
	for i := 0; i < numTasks; i++ {
		r := <-results
		if r.Err != nil {
			errs = append(errs, r.Err)
			fmt.Printf("  task %d: ERROR - %s\n", r.TaskID, r.Err)
		} else {
			fmt.Printf("  task %d: OK - %s\n", r.TaskID, r.Value)
		}
	}
	fmt.Printf("  Total errors: %d/%d\n\n", len(errs), numTasks)

	// ─── Pattern 2: Separate error channel ───
	fmt.Println("Pattern 2: Dedicated error channel")

	errCh := make(chan error, numTasks)
	var wg sync.WaitGroup

	for i := 1; i <= numTasks; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(time.Duration(rand.Intn(30)) * time.Millisecond)
			if id%2 == 0 {
				errCh <- fmt.Errorf("worker %d failed", id)
			}
		}(i)
	}

	// Close error channel once all workers finish
	go func() {
		wg.Wait()
		close(errCh)
	}()

	// Collect all errors
	for err := range errCh {
		fmt.Println("  error:", err)
	}
	fmt.Println("  Done")
}
