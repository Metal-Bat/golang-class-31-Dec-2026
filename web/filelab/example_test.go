package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"testing"
)

// ExampleGreet gives Greet one writer that sends the same bytes to two places.
func ExampleGreet() {
	var copyForTest bytes.Buffer
	dst := io.MultiWriter(os.Stdout, &copyForTest)
	if err := Greet(dst, "Go"); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("Captured %d bytes\n", copyForTest.Len())
	// Output:
	// Hello, Go!
	// Captured 11 bytes
}

// A failure stops this write. Bytes already accepted by the first writer remain.
func TestMultiWriterStopsOnError(t *testing.T) {
	var first, last bytes.Buffer
	dst := io.MultiWriter(&first, brokenWriter{}, &last)
	err := Greet(dst, "Go")
	if !errors.Is(err, errClosed) {
		t.Fatalf("want the original write error, got %v", err)
	}
	if first.String() != "Hello, Go!\n" || last.Len() != 0 {
		t.Fatalf("first writer got %q, last got %q", first.String(), last.String())
	}
}
