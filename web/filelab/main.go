// Command filelab sends the same bytes to a file, memory and the terminal.
package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

// Greet writes one greeting to any destination that accepts bytes.
func Greet(dst io.Writer, name string) error {
	_, err := fmt.Fprintf(dst, "Hello, %s!\n", name)
	if err != nil {
		return fmt.Errorf("write greeting: %w", err)
	}
	return nil
}

func run() error {
	// A new temporary file is open for reading and writing.
	f, err := os.CreateTemp("", "greeting-*.txt")
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if err := Greet(f, "Go"); err != nil {
		return err
	}

	// Reopening starts at byte zero. This new handle is read-only.
	src, err := os.Open(f.Name())
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer src.Close()
	var buf bytes.Buffer
	n, err := io.Copy(&buf, src)
	if err != nil {
		return fmt.Errorf("read greeting: %w", err)
	}
	fmt.Printf("Read %d bytes: %q\n", n, buf.String())

	// Same method set, different permission. Expect a real write error.
	if err := Greet(src, "Go"); err != nil {
		fmt.Println("Expected failure:", err)
	} else {
		return fmt.Errorf("read-only write unexpectedly succeeded")
	}
	return Greet(os.Stdout, "Go")
}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
