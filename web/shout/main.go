package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net"
)

// Shout turns everything into capital letters.
type Shout struct{ next io.Writer }

func (s Shout) Write(p []byte) (int, error) {
	return s.next.Write(bytes.ToUpper(p))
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
	conn.Read(make([]byte, 4096))
	fmt.Fprint(conn, "HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nConnection: close\r\n\r\n")
	fmt.Fprintln(Shout{conn}, "Hello, Go!")
}
