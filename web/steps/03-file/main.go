package main

import (
	"fmt"
	"log"
	"net"
	"os"
)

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
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		return
	}
	fmt.Println(string(buf[:n]))

	home(conn)
}

func home(conn net.Conn) {
	page, err := os.ReadFile("site/index.html")
	if err != nil {
		send(conn, "500 Internal Server Error", "text/plain", "Cannot read the file\n")
		return
	}
	send(conn, "200 OK", "text/html", string(page))
}

func send(conn net.Conn, status, kind, body string) {
	fmt.Fprintf(conn, "HTTP/1.1 %s\r\n", status)
	fmt.Fprintf(conn, "Content-Type: %s; charset=utf-8\r\n", kind)
	fmt.Fprintf(conn, "Content-Length: %d\r\n", len(body))
	fmt.Fprint(conn, "Connection: close\r\n")
	fmt.Fprint(conn, "\r\n")
	fmt.Fprint(conn, body)
}
