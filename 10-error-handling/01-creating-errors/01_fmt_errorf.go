package main

import "fmt"

// fmt.Errorf creates a formatted error message with dynamic values.
// Use when you need to include variable data in the error message.

func fetchUser(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("invalid user id: %d", id)
	}
	if id > 1000 {
		return "", fmt.Errorf("user id %d exceeds maximum allowed (1000)", id)
	}
	return fmt.Sprintf("user_%d", id), nil
}

func main() {
	cases := []int{5, -1, 2000}

	for _, id := range cases {
		user, err := fetchUser(id)
		if err != nil {
			fmt.Printf("id=%d -> error: %s\n", id, err)
		} else {
			fmt.Printf("id=%d -> found: %s\n", id, user)
		}
	}
}
