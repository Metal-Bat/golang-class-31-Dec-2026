package main

import (
	"bytes"
	"fmt"
	"testing"
)

func TestShout(t *testing.T) {
	var out bytes.Buffer
	fmt.Fprintln(Shout{&out}, "Hello, Go!")
	if got := out.String(); got != "HELLO, GO!\n" {
		t.Errorf("got %q", got)
	}
}
