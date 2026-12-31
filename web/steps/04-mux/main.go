package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
)

// Request is what the browser asked for.
type Request struct {
	Method string
	Path   string
}

// Response is what we send back.
type Response struct {
	Status string
	Type   string
	Body   string
}

var mux = map[string]func(Request) Response{
	"GET /":          home,
	"GET /style.css": style,
	"GET /app.js":    script,
	"GET /coffee":    coffee,
}

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Open http://127.0.0.1:8080")
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
		}
		go handle(conn)
	}
}

func handle(conn net.Conn) {
	defer conn.Close()
	r, err := read(conn)
	if err != nil {
		return
	}
	fmt.Println(r.Method, r.Path)

	page, ok := mux[r.Method+" "+r.Path]
	if !ok {
		send(conn, Response{Status: "404 Not Found", Type: "text/plain", Body: "Nothing here 👻"})
		return
	}
	send(conn, page(r))
}

func home(r Request) Response   { return file("index.html", "text/html") }
func style(r Request) Response  { return file("style.css", "text/css") }
func script(r Request) Response { return file("app.js", "text/javascript") }

func coffee(r Request) Response {
	return Response{Status: "418 I'm a teapot", Type: "text/plain", Body: "I only make tea 🫖"}
}

func file(name, kind string) Response {
	data, err := os.ReadFile("site/" + name)
	if err != nil {
		return Response{Status: "500 Internal Server Error", Type: "text/plain", Body: "Cannot read " + name}
	}
	return Response{Status: "200 OK", Type: kind, Body: string(data)}
}

func read(conn net.Conn) (Request, error) {
	in := bufio.NewReader(conn)
	first, err := in.ReadString('\n')
	if err != nil {
		return Request{}, err
	}
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return Request{}, err
		}
		if line == "\r\n" {
			break // the empty line: no more headers
		}
	}
	parts := strings.Fields(first)
	if len(parts) != 3 {
		return Request{}, errors.New("this is not HTTP")
	}
	path, _, _ := strings.Cut(parts[1], "?")
	return Request{Method: parts[0], Path: path}, nil
}

func send(conn net.Conn, a Response) {
	fmt.Fprintf(conn, "HTTP/1.1 %s\r\n", a.Status)
	fmt.Fprintf(conn, "Content-Type: %s; charset=utf-8\r\n", a.Type)
	fmt.Fprintf(conn, "Content-Length: %d\r\n", len(a.Body))
	fmt.Fprint(conn, "Connection: close\r\n\r\n")
	fmt.Fprint(conn, a.Body)
}
