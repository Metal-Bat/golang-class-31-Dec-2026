package main

import (
	"bytes"
	"errors"
	"testing"
)

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, errClosed }

var errClosed = errors.New("closed destination")

func TestGreet(t *testing.T) {
	var buf bytes.Buffer
	if err := Greet(&buf, "Go"); err != nil {
		t.Fatal(err)
	}
	if buf.String() != "Hello, Go!\n" {
		t.Errorf("got %q", buf.String())
	}
	if !errors.Is(Greet(brokenWriter{}, "Go"), errClosed) {
		t.Error("original error was lost")
	}
}
