package main

import (
	"errors"
	"fmt"
)

// errors.New creates a simple error with a static message.
// Use when the error message is fixed and needs no dynamic data.

func connect(host string) error {
	if host == "" {
		return errors.New("host cannot be empty")
	}
	return nil
}

func main() {
	err := connect("")
	if err != nil {
		fmt.Println(err)
	}

	err = connect("localhost")
	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("connected successfully")
	}
}
