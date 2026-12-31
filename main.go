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

type Request struct {
	Method string
	Path   string
}

type Response struct {
	Status string
	Kind   string
	Body   string
}

type StatusCode string

var mux = map[string]func(Request) Response{
	"GET /":         home,
	"GET /about-me": aboutMe,
}

func main() {
	ln, err := net.Listen("tcp", "127.0.0.1:8000")
	if err != nil {
		log.Fatal(err)
		return
	}

	fmt.Println("server is up :))")

	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Fatal(err)
			return
		}

		handle(conn)

	}
}

func handle(conn net.Conn) {
	defer conn.Close()

	r, err := read(conn)

	if err != nil {
		return
	}

	page, ok := mux[r.Method+" "+r.Path]
	if !ok {
		send(conn, Response{Status: "404 Not Found", Kind: "text/plain", Body: "nothing here guys"})

		return
	}
	send(conn, page(r))

}

func home(r Request) Response {
	page, err := os.ReadFile("site/home.html")
	if err != nil {
		log.Fatal("no file found")
	}
	return Response{
		Status: "200 OK",
		Kind:   "text/html",
		Body:   string(page),
	}
}

func aboutMe(r Request) Response {
	page, err := os.ReadFile("site/about-me.html")
	if err != nil {
		log.Fatal("no file found")
	}
	return Response{
		Status: "200 OK",
		Kind:   "text/html",
		Body:   string(page),
	}
}

func send(conn net.Conn, r Response) {
	fmt.Fprintf(conn, "HTTP/1.1 %s\r\n", r.Status)
	fmt.Fprintf(conn, "Content-Type: %s; charset=utf-8\r\n", r.Kind)
	fmt.Fprintf(conn, "Content-Length: %d\r\n", len(r.Body))
	fmt.Fprint(conn, "Connection: close\r\n")
	fmt.Fprint(conn, "\r\n")
	fmt.Fprint(conn, r.Body)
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
			break
		}
	}
	parts := strings.Fields(first)
	if len(parts) != 3 {
		return Request{}, errors.New("this is not HTTP")
	}
	path, _, _ := strings.Cut(parts[1], "?")
	return Request{Method: parts[0], Path: path}, nil
}
