package hello

import (
	"fmt"
	"testing"
)

func TestHello(t *testing.T) {
	data := "frank"
	expected := fmt.Sprintf("Hello %s!", data)
	result := Hello(data)

	if result != expected {
		t.Fatalf("expected result %s, but got %s", expected, result)
	}
}
