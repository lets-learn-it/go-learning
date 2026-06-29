package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// When using defer to close resources, the Close() call can also fail.
// Ignoring that error silently can hide bugs (e.g., incomplete writes).
// This file shows patterns to handle errors from deferred Close calls.

// Pattern 1: Assign close error to named return
func writeFile(path, content string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}

	defer func() {
		closeErr := f.Close()
		// Only overwrite err if the main operation succeeded
		if err == nil {
			err = closeErr
		}
	}()

	_, err = f.WriteString(content)
	if err != nil {
		return fmt.Errorf("write: %w", err)
	}
	return nil
}

// Pattern 2: Using io.Copy with a reader — close both
func copyContent(dst io.WriteCloser, src io.ReadCloser) (err error) {
	defer func() {
		if closeErr := src.Close(); err == nil {
			err = closeErr
		}
	}()
	defer func() {
		if closeErr := dst.Close(); err == nil {
			err = closeErr
		}
	}()

	_, err = io.Copy(dst, src)
	return err
}

func main() {
	// Demo: write a file and clean up
	err := writeFile("/tmp/go_error_demo.txt", "hello error handling")
	if err != nil {
		fmt.Println("writeFile error:", err)
	} else {
		fmt.Println("writeFile: success")
	}

	// Demo: copyContent with strings reader and stdout
	src := io.NopCloser(strings.NewReader("streamed content\n"))
	// os.Stdout doesn't really fail on close, but shows the pattern
	err = copyContent(os.Stdout, src)
	if err != nil {
		fmt.Println("copyContent error:", err)
	}

	// Cleanup
	os.Remove("/tmp/go_error_demo.txt")
}
