package main

import (
	"bufio"
	"errors"
	"fmt"
	"html"
	"io"
	"log"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
)

// Request is what the browser asked for.
type Request struct {
	Method string
	Path   string
	Host   string
	Body   string
	Raw    string
}

// Response is what we send back.
type Response struct {
	Status   string
	Type     string
	Location string
	Body     string
}

var mux = map[string]func(Request) Response{
	"GET /":          home,
	"GET /style.css": style,
	"GET /app.js":    script,
	"GET /coffee":    coffee,
	"POST /say":      say,
	"POST /clap":     clap,
}

var (
	mu    sync.Mutex // one visitor at a time
	wall  string     // the messages, as HTML
	last  string     // the last form we received
	claps int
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
	r, err := read(conn)
	if err != nil {
		return
	}
	fmt.Println(r.Method, r.Path)

	if r.Host == "" {
		send(conn, Response{Status: "400 Bad Request", Type: "text/plain", Body: "Host is missing"})
		return
	}

	page, ok := mux[r.Method+" "+r.Path]
	if !ok {
		send(conn, Response{Status: "404 Not Found", Type: "text/plain", Body: "Nothing here 👻"})
		return
	}
	mu.Lock()
	defer mu.Unlock()
	send(conn, page(r))
}

func home(r Request) Response {
	page := file("index.html", "text/html")
	page.Body = strings.Replace(page.Body, "<!--WALL-->", wall, 1)
	page.Body = strings.Replace(page.Body, "<!--RAW-->", html.EscapeString(last), 1)
	page.Body = strings.Replace(page.Body, ">0<", fmt.Sprintf(">%d<", claps), 1)
	return page
}

func say(r Request) Response {
	form, err := url.ParseQuery(r.Body)
	if err != nil {
		return Response{Status: "400 Bad Request", Type: "text/plain", Body: "I cannot read this form"}
	}
	name := html.EscapeString(form.Get("name"))
	message := html.EscapeString(form.Get("message"))
	wall = "<li><b>" + name + "</b>: " + message + "</li>\n" + wall
	last = r.Raw
	return Response{Status: "303 See Other", Type: "text/plain", Location: "/"}
}

func clap(r Request) Response {
	claps++
	return Response{Status: "200 OK", Type: "application/json", Body: fmt.Sprintf(`{"claps": %d}`, claps)}
}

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
	raw, size, host := first, 0, ""
	for {
		line, err := in.ReadString('\n')
		if err != nil {
			return Request{}, err
		}
		raw += line
		if line == "\r\n" {
			break // the empty line: no more headers
		}
		name, value, _ := strings.Cut(line, ":")
		switch strings.ToLower(name) {
		case "content-length":
			size, _ = strconv.Atoi(strings.TrimSpace(value))
		case "host":
			host = strings.TrimSpace(value)
		}
	}
	parts := strings.Fields(first)
	if len(parts) != 3 || size < 0 || size > 10000 {
		return Request{}, errors.New("this is not HTTP we accept")
	}
	body := make([]byte, size)
	if _, err := io.ReadFull(in, body); err != nil {
		return Request{}, err
	}
	path, _, _ := strings.Cut(parts[1], "?")
	return Request{Method: parts[0], Path: path, Host: host, Body: string(body), Raw: raw + string(body)}, nil
}

func send(conn net.Conn, a Response) {
	fmt.Fprintf(conn, "HTTP/1.1 %s\r\n", a.Status)
	fmt.Fprintf(conn, "Content-Type: %s; charset=utf-8\r\n", a.Type)
	fmt.Fprintf(conn, "Content-Length: %d\r\n", len(a.Body))
	if a.Location != "" {
		fmt.Fprintf(conn, "Location: %s\r\n", a.Location)
	}
	fmt.Fprint(conn, "Connection: close\r\n\r\n")
	fmt.Fprint(conn, a.Body)
}
