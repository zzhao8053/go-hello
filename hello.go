package hello

import "fmt"

func Hello(value string) string {
	if value == "" {
		value = "World"
	}

	return fmt.Sprintf("Hello %s!", value)
}
