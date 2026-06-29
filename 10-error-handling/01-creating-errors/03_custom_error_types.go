package main

import (
	"fmt"
	"time"
)

// Custom error types carry structured data beyond a simple message.
// Implement the error interface by adding an Error() string method.

// HTTPError carries HTTP-specific error information.
type HTTPError struct {
	StatusCode int
	URL        string
	Method     string
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("%s %s returned status %d", e.Method, e.URL, e.StatusCode)
}

// RetryableError indicates the operation can be retried after a delay.
type RetryableError struct {
	Err       error
	RetryAt   time.Time
	Attempted int
}

func (e *RetryableError) Error() string {
	return fmt.Sprintf("retryable: %s (attempt %d, retry after %s)",
		e.Err, e.Attempted, e.RetryAt.Format(time.Kitchen))
}

// Unwrap allows errors.Is/As to look at the wrapped error.
func (e *RetryableError) Unwrap() error {
	return e.Err
}

func callAPI(url string) error {
	return &HTTPError{
		StatusCode: 503,
		URL:        url,
		Method:     "GET",
	}
}

func callWithRetry(url string) error {
	err := callAPI(url)
	if err != nil {
		return &RetryableError{
			Err:       err,
			RetryAt:   time.Now().Add(5 * time.Second),
			Attempted: 3,
		}
	}
	return nil
}

func main() {
	err := callWithRetry("https://api.example.com/data")
	if err != nil {
		fmt.Println(err)
	}

	// You can type-assert to access structured fields
	var httpErr *HTTPError
	// Using fmt for demonstration; errors.As is covered in 02-wrapping-unwrapping
	if re, ok := err.(*RetryableError); ok {
		fmt.Printf("Attempts made: %d\n", re.Attempted)
		if inner, ok := re.Err.(*HTTPError); ok {
			httpErr = inner
			fmt.Printf("Status code: %d\n", httpErr.StatusCode)
		}
	}
}
