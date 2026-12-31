package main

import (
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
)

// ask sends plain text to our server, just like a browser, and returns the answer.
func ask(t *testing.T, text string) string {
	t.Helper()
	browser, server := net.Pipe()
	defer browser.Close()
	go handle(server)
	fmt.Fprint(browser, text)
	answer, err := io.ReadAll(browser)
	if err != nil {
		t.Fatal(err)
	}
	return string(answer)
}

func TestRoutes(t *testing.T) {
	form := "name=Ada&message=%3Cb%3EHi%3C%2Fb%3E"
	for _, tc := range []struct{ name, text, want string }{
		{"page", "GET / HTTP/1.1\r\nHost: x\r\n\r\n", "HTTP/1.1 200 OK\r\nContent-Type: text/html"},
		{"css", "GET /style.css HTTP/1.1\r\nHost: x\r\n\r\n", "Content-Type: text/css"},
		{"teapot", "GET /coffee HTTP/1.1\r\nHost: x\r\n\r\n", "HTTP/1.1 418 "},
		{"missing", "GET /lost HTTP/1.1\r\nHost: x\r\n\r\n", "HTTP/1.1 404 "},
		{"no host", "GET / HTTP/1.1\r\n\r\n", "HTTP/1.1 400 "},
		{"form", fmt.Sprintf("POST /say HTTP/1.1\r\nHost: x\r\nContent-Length: %d\r\n\r\n%s", len(form), form), "HTTP/1.1 303 See Other\r\n"},
		{"message is safe", "GET / HTTP/1.1\r\nHost: x\r\n\r\n", "<b>Ada</b>: &lt;b&gt;Hi&lt;/b&gt;"},
		{"clap", "POST /clap HTTP/1.1\r\nHost: x\r\n\r\n", `{"claps": 1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ask(t, tc.text); !strings.Contains(got, tc.want) {
				t.Errorf("want %q in the answer, got:\n%s", tc.want, got)
			}
		})
	}
}
