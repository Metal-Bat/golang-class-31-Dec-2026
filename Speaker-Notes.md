# Reinventing the wheel with Go

**Presenter cues for a two-hour live build**

> This looks like magic. Today we build it, and you will see it is only a few contracts.

## The idea

- Students build the Party Wall: a TCP server, HTTP by hand, a mux, a form with a redirect and a JavaScript button. Every step ends in the browser.
- After each step ask one question. Which contract did we just use?
- We open a TCP server and write the HTTP text by hand. net/http appears only at the end, as the ready-made version.

## Before the session

- Open Go-Workshop.html in a desktop browser. Press P for a separate notes window and keep it on your private screen.
- Arrow keys navigate, R reveals, C shows the code, G shows Git, I opens the index, Q jumps to the quiz, F is fullscreen and L switches between English and Persian.
- Open an editor, one terminal inside web/ and a browser window side by side. Use Go 1.22 or newer. Run `go test ./...` once to warm the cache.
- Run `mkdir lab` once inside web/ and edit lab/main.go. After each edit run `gofmt -w lab/main.go` and `go run ./lab`, then reload the page. Stop with Ctrl+C before the next run.
- Part 1 (slides 1 to 15) is teaching only. Part 2 (slides 16 to 27) is hands-on code only.
- Slides 12 to 15 and 26 to 27 are optional. Skipping both blocks saves 14 minutes. Use the index (I) to jump. Slides 31 to 33 are extra material without a time slot. Slide 34 lists links to read.
- Every coding step below has the complete file and what the browser should show. The same code is in the Notes panel (N) and the presenter window (P).
- The IETF and RFC pages need a connection. Open both tabs before class.

## Git setup before class

- Use the fresh web/ directory outside any existing Git checkout and a new empty repository. Set your Git identity and test authentication privately. Keep access tokens out of URLs.

```bash
REMOTE_URL='git@github.com:YOUR_ACCOUNT/YOUR_EMPTY_REPO.git'
git init -b main
git remote add origin "$REMOTE_URL"
git remote -v
```

## Live checkpoints

| Minute | Step | Show in the browser |
|---|---|---|
| 49 | 01-tcp | The browser refuses: ERR_INVALID_HTTP_RESPONSE |
| 55 | 02-http | Hello, Go! works, because now it is HTTP |
| 61 | 03-file | The Party Wall, plain and ugly |
| 66 | 04-mux | The Party Wall in colour, /coffee and a 404 |
| 76 | 05-form | A message on the wall, and the raw POST under it |
| 86 | 06-js | The clap button, without a reload |

## Speaking points by slide

### 01 · 00–02 min · Reinventing the wheel with Go

- The wheel turns by itself. Click it to stop it, click again to go on.
- Open a normal website in the browser. Say “This looks like magic. Today we build it, and you will see it is only a few contracts.”
- Point to the eleven bytes. Ask which one the audience cannot see when a terminal prints the greeting.
- Every step today ends in the browser. Write a little code, reload, look.

[Go’s design goals](https://go.dev/talks/2012/splash.article) · [Content-Length](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.6)

### 02 · 02–04 min · What we’ll build

- Follow one request through the whole session. Students need to explain the trip, even if they cannot remember every function name.
- Keep the editor, one terminal and the browser side by side. Use the menu to jump forward if time runs short.

[Go’s design goals](https://go.dev/talks/2012/splash.article) · [IETF introduction](https://www.ietf.org/about/introduction/)

### 03 · 04–08 min · Why was Go made?

- Tell it as a story. Big programs, slow builds, many people. The designers wanted working on large code to be pleasant again.
- Go left many features out on purpose. Fewer choices mean less to argue about.
- The Go 1 promise is also a contract. Programs written for Go 1 are meant to keep working with later Go 1 versions.

```bash
go version
gofmt -d lab/main.go
```

[Go origins](https://go.dev/doc/faq#Origins) · [Go’s design goals](https://go.dev/talks/2012/splash.article) · [Go 1 promise](https://go.dev/doc/go1compat)

### 04 · 08–12 min · How does Go want us to think?

- Read one proverb aloud and ask what it could mean. Then show where we meet it today.
- Come back to this slide when we write the mux. It is about ten lines and has no dependency.
- The proverbs come from a 2015 talk by Rob Pike, one of the designers of Go. They are advice, not rules.

[Go proverbs](https://go-proverbs.github.io/) · [Go’s design goals](https://go.dev/talks/2012/splash.article)

### 05 · 12–14 min · Types: what kind of value is it?

- Say it and move on, two minutes. Read the left column aloud and give one example from daily life for each.
- With age := 20, Go knows it is an int. Later age = "twenty" does not compile.
- Lists, maps and structs come back on the next slide with examples you can open.

[Types in the Go Tour](https://go.dev/tour/basics/11) · [Go language rules](https://go.dev/ref/spec#Types)

### 06 · 14–17 min · Go on one page

- Every box opens an example. Use the arrow keys to move through them.
- Go quickly through Start and Flow. Spend your time on the green rows, structs and references.
- Open b := a and then p := &a. Ask what each one prints before you show it. This is the most important pair.
- A struct inside a struct is called composition. Go uses it where other languages use inheritance.
- Channels are not part of this workshop. Interfaces come later, on their own slide.

**`package main`** · Every program starts in func main.

```go
package main

import "fmt"

func main() {
	fmt.Println("The program starts in main")
}
```

What it prints:

```text
The program starts in main
```

**`import "fmt"`** · Use code that is already written.

```go
package main

import (
	"fmt"
	"strings"
)

func main() {
	fmt.Println(strings.ToUpper("hello"))
}
```

What it prints:

```text
HELLO
```

**`func add(a, b int) int`** · A function. Two numbers in, one number out.

```go
package main

import "fmt"

func add(a, b int) int {
	return a + b
}

func main() {
	fmt.Println(add(2, 3))
}
```

What it prints:

```text
5
```

**`name := "Ada"`** · Make a variable. Go finds its type.

```go
package main

import "fmt"

func main() {
	name := "Ada" // := makes a new variable
	name = "Sara" // = changes it
	fmt.Println(name)
}
```

What it prints:

```text
Sara
```

**`for _, u := range users`** · Do this once for every user.

```go
package main

import "fmt"

func main() {
	users := []string{"Ada", "Sara"}
	for _, u := range users {
		fmt.Println("Hello,", u)
	}
}
```

What it prints:

```text
Hello, Ada
Hello, Sara
```

**`if err != nil { }`** · Was there a problem? Handle it here.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, err := strconv.Atoi("ten")
	if err != nil {
		fmt.Println("Problem:", err)
		return
	}
	fmt.Println(n)
}
```

What it prints:

```text
Problem: strconv.Atoi: parsing "ten": invalid syntax
```

**`switch path { }`** · Many choices, only one runs.

```go
package main

import "fmt"

func main() {
	path := "/text"
	switch path {
	case "/":
		fmt.Println("home page")
	case "/text":
		fmt.Println("text page")
	default:
		fmt.Println("404")
	}
}
```

What it prints:

```text
text page
```

**`defer file.Close()`** · Do this last, when the function ends.

```go
package main

import "fmt"

func main() {
	fmt.Println("1. open the file")
	defer fmt.Println("3. close the file")

	fmt.Println("2. read the file")
}
```

What it prints:

```text
1. open the file
2. read the file
3. close the file
```

**`type User struct { }`** · A struct keeps related data together.

```go
package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	u := User{Name: "Ada", Age: 20}
	u.Age = 21
	fmt.Println(u.Name, u.Age)
}
```

What it prints:

```text
Ada 21
```

**`func (u User) Hello()`** · A struct function. We call it a method.

```go
package main

import "fmt"

type User struct {
	Name string
}

func (u User) Hello() string {
	return "Hello, " + u.Name
}

func main() {
	u := User{Name: "Ada"}
	fmt.Println(u.Hello())
}
```

What it prints:

```text
Hello, Ada
```

**`func (u *User) Rename()`** · With * the method can change the user.

```go
package main

import "fmt"

type User struct {
	Name string
}

func (u *User) Rename(name string) {
	u.Name = name
}

func main() {
	u := User{Name: "Ada"}
	u.Rename("Sara")
	fmt.Println(u.Name)
}
```

What it prints:

```text
Sara
```

**`struct { User }`** · Put one struct inside another.

```go
package main

import "fmt"

type User struct{ Name string }

func (u User) Hello() string { return "Hello, " + u.Name }

type Admin struct {
	User  // everything a User has
	Level int
}

func main() {
	a := Admin{User: User{Name: "Ada"}, Level: 1}
	fmt.Println(a.Hello(), a.Level)
}
```

What it prints:

```text
Hello, Ada 1
```

**`b := a`** · Now there are two. Changing b leaves a alone.

```go
package main

import "fmt"

type User struct{ Name string }

func main() {
	a := User{Name: "Ada"}
	b := a // b is a new, separate User
	b.Name = "Sara"
	fmt.Println(a.Name, b.Name)
}
```

What it prints:

```text
Ada Sara
```

**`p := &a`** · p points to a. Changing p changes a.

```go
package main

import "fmt"

type User struct{ Name string }

func main() {
	a := User{Name: "Ada"}
	p := &a // p points to a
	p.Name = "Sara"
	fmt.Println(a.Name, p.Name)
}
```

What it prints:

```text
Sara Sara
```

**`[]string{"Ada"}`** · A slice is a list that can grow.

```go
package main

import "fmt"

func main() {
	names := []string{"Ada", "Sara"}
	names = append(names, "Reza")
	fmt.Println(len(names), names[0], names)
}
```

What it prints:

```text
3 Ada [Ada Sara Reza]
```

**`map[string]int`** · A map finds a value by its key.

```go
package main

import "fmt"

func main() {
	ages := map[string]int{"Ada": 20}
	ages["Sara"] = 25

	age, ok := ages["Reza"]
	fmt.Println(ages["Ada"], age, ok)
}
```

What it prints:

```text
20 0 false
```

[Go Tour](https://go.dev/tour/) · [Go language rules](https://go.dev/ref/spec)

### 07 · 17–20 min · Important rules in Go

- Every box opens an example. Use the arrow keys to move through them.
- Go is strict on purpose. Many mistakes are stopped before the program even starts.
- Open the unused import first. Everybody meets this error today, so show it before it surprises them.
- Read the error aloud: file, line, column, then the reason.
- Two packages may not import each other. If that happens, move the shared part to a third package.

**`import "os"`** · Import only what you use.

```go
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Println("Hello")
}
```

Go refuses to run it and says:

```text
./main.go:5:2: "os" imported and not used
```

**`import "net/url"`** · In the code, use the last word: url.

```go
package main

import (
	"fmt"
	"net/url"
)

func main() {
	fmt.Println(url.QueryEscape("Hi & bye"))
}
```

What it prints:

```text
Hi+%26+bye
```

**`import "shop/cart"`** · Your own folder: module name, then folder name.

```go
// go.mod
module shop

go 1.22

// cart/cart.go
package cart

func Total(a, b int) int {
	return a + b
}

// main.go
package main

import (
	"fmt"
	"shop/cart"
)

func main() {
	fmt.Println(cart.Total(2, 3))
}
```

What it prints:

```text
5
```

**`fmt.println("Hi")`** · Other packages see only names with a capital letter.

```go
package main

import "fmt"

func main() {
	fmt.println("Hi")
}
```

Go refuses to run it and says:

```text
./main.go:6:6: undefined: fmt.println (but have Println)
```

**`age := 20`** · Every variable inside a function must be used.

```go
package main

import "fmt"

func main() {
	age := 20
	fmt.Println("Hello")
}
```

Go refuses to run it and says:

```text
./main.go:6:2: declared and not used: age
```

**`var n int`** · An empty variable is not garbage. It is 0, "" or false.

```go
package main

import "fmt"

func main() {
	var n int
	var s string
	var ok bool
	fmt.Printf("%d %q %t\n", n, s, ok)
}
```

What it prints:

```text
0 "" false
```

**`name := "Ada"`** · Use := only inside a function. Outside, write var.

```go
package main

import "fmt"

name := "Ada"

func main() {
	fmt.Println(name)
}
```

Go refuses to run it and says:

```text
./main.go:5:1: syntax error: non-declaration statement outside function body
```

**`price * count`** · Go does not mix number types for you.

```go
package main

import "fmt"

func main() {
	price := 2.5
	count := 4
	fmt.Println(price * count)
}
```

Go refuses to run it and says:

```text
./main.go:8:14: invalid operation: price * count (mismatched types float64 and int)
```

**`func main() {`** · The { stays on the same line.

```go
package main

import "fmt"

func main()
{
	fmt.Println("Hello")
}
```

Go refuses to run it and says:

```text
./main.go:6:1: syntax error: unexpected semicolon or newline before {
```

**`for n < 3 { }`** · There is no while. for does every loop.

```go
package main

import "fmt"

func main() {
	n := 0
	for n < 3 {
		fmt.Println(n)
		n++
	}
}
```

What it prints:

```text
0
1
2
```

**`n, _ := Atoi("ten")`** · _ throws a value away. Never do it to an error.

```go
package main

import (
	"fmt"
	"strconv"
)

func main() {
	n, _ := strconv.Atoi("ten")
	fmt.Println("Number:", n)
}
```

What it prints:

```text
Number: 0
```

**`gofmt -w main.go`** · Do not argue about style. gofmt fixes it.

```go
package main
import "fmt"
func main(){
name:="Ada"
    fmt.Println( name )
}
```

After gofmt:

```text
package main

import "fmt"

func main() {
	name := "Ada"
	fmt.Println(name)
}
```

[How to write Go code](https://go.dev/doc/code) · [Effective Go](https://go.dev/doc/effective_go)

### 08 · 20–24 min · Who writes the rules of the Internet?

- Open the IETF introduction page in the browser. Read the mission sentence together.
- Then open RFC 9112, section 3.2, and find the word MUST. Later we break exactly this rule in the browser.
- MUST is a hard rule. SHOULD means do it unless you have a good reason. MAY means it is your choice.
- The IETF does not control the Internet. The standards are voluntary, and they work because people choose to follow them.
- Next we read a real request and its answer line by line. Every line there has one of these three words.
- **Ask** · Who forces a server to follow an RFC?
- **Reveal** · Nobody is forced. But a browser and a server that follow the same RFC can talk without ever having met.

[IETF introduction](https://www.ietf.org/about/introduction/) · [Take part in the IETF](https://www.ietf.org/participate/) · [HTTP/1.1 messages](https://www.rfc-editor.org/rfc/rfc9112.html#section-2.1) · [What MUST means](https://www.rfc-editor.org/rfc/rfc2119.html)

### 09 · 24–28 min · What does the browser send?

- Press R or “Next line” and read one line at a time. Do not explain the next line before you reach it.
- Read the rule of each line too. MUST has no exceptions, SHOULD means do it unless you have a good reason, MAY is your choice.
- Say it plainly. A contract means both sides agreed on a shape. Nobody checks for magic, only for the shape.
- Come back to these four contracts after every step and name the one we just used.
- HTTP/1.1 is readable text. Newer versions pack the same messages in binary form.

1. `GET / HTTP/1.1` What I want. GET means “give me”. / is the first page. HTTP/1.1 is the language we speak.
   **Rule, MUST:** Method, one space, path, one space, version. (RFC 9112, section 3)
2. `Host: 127.0.0.1:8080` Which site. One server can hold many sites. This line says which one. It must always be there.
   **Rule, MUST:** Always send Host, or the server must answer 400. Write name, colon, value, with no space before the colon. (RFC 9112, section 3.2)
3. `User-Agent: Mozilla/5.0` Who I am. The browser introduces itself. A real one is longer.
   **Rule, SHOULD:** A browser should send this line, but the server still answers without it. (RFC 9110, section 10.1.5)
4. `Accept: text/html` What I can read. I would like a web page, please.
   **Rule, MAY:** You can leave it out. Capital or small letters in the name do not matter. (RFC 9110, section 12.5.1)
5. `(empty line)` Empty line. I am done. Now it is your turn, server.
   **Rule, MUST:** Every line above ends with \r\n. One empty line ends the headers. (RFC 9112, section 2.1)

[HTTP/1.1 messages](https://www.rfc-editor.org/rfc/rfc9112.html#section-2.1) · [http.Handler](https://pkg.go.dev/net/http#Handler)

### 10 · 28–32 min · What does the server send back?

- Open any website, then developer tools and Network. Reload and click the first request. Show the same kind of lines there.
- Open developer tools, choose Network, reload and click the request. Show the same lines there.
- Reveal the status line first. Ask which part tells the client what to do with the body.
- Point to the blank line. The final newline is part of the greeting. The CRLF pair ending the headers is outside the body.
- In our server we write every one of these lines ourselves.

1. `HTTP/1.1 200 OK` How it went. We speak the same language, and everything is OK.
   **Rule, MUST:** Version, one space, a number with three digits, one space. The words after it are optional. (RFC 9112, section 4)
2. `Content-Type: text/plain; charset=utf-8` What I am sending. Plain text. For a web page we write text/html here.
   **Rule, SHOULD:** If you send content, say what type it is. (RFC 9110, section 8.3)
3. `Content-Length: 11` How long it is. The text after the empty line has 11 bytes. The end of the last line counts too.
   **Rule, SHOULD:** Send it when you know the size. Count bytes, not letters, and never send a wrong number. (RFC 9110, section 8.6)
4. `Connection: close` What happens next. I will hang up after this answer.
   **Rule, MUST:** A server that always hangs up after its answer has to say so. (RFC 9112, section 9.6)
5. `(empty line)` Empty line. No more headers. The real content starts now.
   **Rule, MUST:** One empty line between the headers and the content. (RFC 9112, section 2.1)
6. `Hello, Go!` The content. This is the only part people see on the page.
   **Rule, MAY:** Some answers have no content at all, for example 204. (RFC 9112, section 6)

[HTTP/1.1 messages](https://www.rfc-editor.org/rfc/rfc9112.html#section-2.1) · [Content-Length](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.6) · [Content-Type](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.3)

### 11 · 32–37 min · Two structs are the whole website

- This is why structs matter. The browser sends text, we put it in a struct, and the rest of the code is easy.
- In the class code the structs have a few more fields, such as Location for redirects.
- Go has its own versions of these two, http.Request and http.ResponseWriter. The idea is the same.
- **Ask** · What does the home function need to know about TCP?
- **Reveal** · Nothing. It gets a Request and returns a Response. That also makes it easy to test.

[Structs in the Go Tour](https://go.dev/tour/moretypes/2) · [Go maps](https://go.dev/blog/maps)

### 12 · 37–39 min · What is an interface?

- Start with the socket in the wall, not with code. Then point to Speak and say “this is the plug”.
- Nowhere do we write that Cat is a Speaker. Go sees the method and accepts it.
- Open the full example and run it. Then delete the Dog method and show the error.
- **Ask** · Can we give talk a Fish?
- **Reveal** · Only if Fish has a Speak method. Without it, Go refuses to build the program.

**`talk(s Speaker)`** · Cat and Dog are different types. Both can Speak, so both fit.

```go
package main

import "fmt"

type Speaker interface {
	Speak() string
}

type Cat struct{}
type Dog struct{}

func (c Cat) Speak() string { return "Meow" }
func (d Dog) Speak() string { return "Woof" }

func talk(s Speaker) {
	fmt.Println(s.Speak())
}

func main() {
	talk(Cat{})
	talk(Dog{})
}
```

What it prints:

```text
Meow
Woof
```

[Interfaces in the Go Tour](https://go.dev/tour/methods/9) · [io.Writer](https://pkg.go.dev/io#Writer)

### 13 · 39–41 min · io.Writer is a place to write

- Say it like this: “w is a place to write. hello does not care which place.”
- Open the three boxes one after another. Only the last line changes. hello stays the same.
- The third one is conn, the line to the browser. Everything our server sends today is written to conn.
- Skip p, n and err unless someone asks. p is the text as bytes, n is how many were written, err is the problem.
- **Ask** · What must change in hello to write to a file?
- **Reveal** · Nothing. We only give it a different place to write.

**`hello(os.Stdout)`** · The text goes to the terminal.

```go
package main

import (
	"fmt"
	"io"
	"os"
)

func hello(w io.Writer) {
	fmt.Fprintln(w, "Hello!")
}

func main() {
	hello(os.Stdout)
}
```

What you see:

```text
Hello!
```

**`hello(file)`** · The text goes into a file.

```go
package main

import (
	"fmt"
	"io"
	"os"
)

func hello(w io.Writer) {
	fmt.Fprintln(w, "Hello!")
}

func main() {
	file, err := os.Create("hello.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()

	hello(file)
}
```

What you see:

```text
cat hello.txt
Hello!
```

**`hello(conn)`** · The text goes to the browser.

```go
package main

import (
	"fmt"
	"io"
	"net"
)

func hello(w io.Writer) {
	fmt.Fprintln(w, "Hello!")
}

func main() {
	ln, _ := net.Listen("tcp", "127.0.0.1:8080")
	conn, _ := ln.Accept()
	conn.Read(make([]byte, 4096))

	fmt.Fprint(conn, "HTTP/1.1 200 OK\r\n\r\n")
	hello(conn)
	conn.Close()
}
```

What you see:

```text
Hello!
```

[io.Writer](https://pkg.go.dev/io#Writer)

### 14 · 41–43 min · What does each HTTP method do?

- The table follows MDN. There “only reads” is called safe, and “safe to repeat” is called idempotent.
- Our users API uses four of them: GET, POST, PUT and DELETE. CONNECT, TRACE and the new QUERY are rare, so they are left out.
- Go does not check this for you. A GET handler can delete data. Keeping the promise is our job.
- **Ask** · What is wrong with GET /delete-all?
- **Reveal** · Search engines and browsers open links on their own. One visit could delete everything.

[HTTP methods on MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Methods) · [Microsoft API design guide](https://learn.microsoft.com/en-us/azure/architecture/best-practices/api-design) · [Safe methods](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.1) · [Idempotent methods](https://www.rfc-editor.org/rfc/rfc9110.html#section-9.2.2)

### 15 · 43–45 min · What does each status code say?

- Every box opens an example. Use the arrow keys to move through them.
- Teach only the first digit, then open 200, 404 and 500. The other boxes are for reading at home.
- 401 means we do not know who you are. 403 means we know you, but you may not enter.
- Set the status before writing the page. After the first Write, Go has already sent 200.
- Codes starting with 1 are rare and not shown. MDN has the full list. Some names on the boxes are shortened.
- This ends Part 1. From here on, everybody types.
- **Ask** · What is wrong with 200 and the text “error”?
- **Reveal** · Programs, monitoring and search engines read the number and think everything is fine.

- `200 OK` Here is your answer.
- `201 Created` I made a new one.
- `204 No Content` Done. Nothing to send.
- `206 Partial Content` Here is one part of it.
- `301 Moved Permanently` It moved for good.
- `302 Found` Go there, just for now.
- `303 See Other` Done. Now open that page.
- `304 Not Modified` Use the copy you have.
- `400 Bad Request` I cannot understand this.
- `401 Unauthorized` Log in first.
- `403 Forbidden` You may not see this.
- `404 Not Found` There is nothing here.
- `405 Not Allowed` Wrong method for this page.
- `409 Conflict` This clashes with what I have.
- `413 Too Large` You sent too much.
- `429 Too Many` Slow down.
- `500 Server Error` Our code broke.
- `502 Bad Gateway` The server behind me failed.
- `503 Unavailable` Busy or closed. Try later.
- `504 Gateway Timeout` The server behind me is slow.

[Status codes on MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status) · [Microsoft API design guide](https://learn.microsoft.com/en-us/azure/architecture/best-practices/api-design) · [Status codes](https://www.rfc-editor.org/rfc/rfc9110.html#section-15) · [ResponseWriter](https://pkg.go.dev/net/http#ResponseWriter)

### 16 · 45–47 min · The tools we’ll use today

- Part 2 starts here. No more theory. Type, save, run, reload.
- Start with go version. The terminal should be inside web/. Keep the browser open next to it.
- Use the supplied go.mod. Create lab/main.go for live edits. In an empty project, go mod init example.com/firstserver would create a new module.
- Show one command now and return to the others as you need them. The file names lab/main.go and steps/01-tcp refer to separate copies.

```bash
go version
go env GOROOT
```

[Go commands](https://pkg.go.dev/cmd/go) · [gofmt](https://pkg.go.dev/cmd/gofmt) · [Go formatting](https://go.dev/doc/effective_go#formatting)

### 17 · 47–49 min · How will we share each checkpoint?

- Prepare a new empty remote and authenticate before class. Set REMOTE_URL to its clone URL. Initialize the fresh web folder once. Confirm origin before the first push.
- No credentials belong on the projector. The first commit holds go.mod, the site folder and lab/main.go. Leave the ready-made steps out.
- At each checkpoint, run and inspect the behavior before committing. A build check alone does not test behavior. If offline, keep committing and push when connected.
- **Reveal** · Commit records a local snapshot. Push sends commits to the configured remote. Students can check out each commit to replay the build.

```bash
git init -b main
git remote add origin "$REMOTE_URL"
git remote -v
```

[Git setup](https://git-scm.com/docs/git-init) · [Remote URLs](https://git-scm.com/docs/git-remote) · [Staging files](https://git-scm.com/docs/git-add) · [Git diff](https://git-scm.com/docs/git-diff) · [Commit](https://git-scm.com/docs/git-commit) · [Git push](https://git-scm.com/docs/git-push)

### 18 · 49–55 min · Open a TCP server. The browser says no.

- Let everyone copy the program, run it and open the browser. The error is what we want.
- Now look at the terminal. The browser already sent us lines of text. Read the first line aloud: GET / HTTP/1.1.
- go handle(conn) serves each visitor separately, so one slow visitor does not stop the others.
- This is the error in Chrome. Another browser may show something else. If the port is busy, an old copy is still running.
- After the live check, open Git and commit checkpoint 01. Show the staged diff before pushing. Use q to exit the pager.
- **Ask** · The text arrived. Why is the browser unhappy?
- **Reveal** · Our text is not in HTTP format. There is no status line and there are no headers.

**Type this in lab/main.go**

```go
package main

import (
	"fmt"
	"log"
	"net"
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

	fmt.Fprint(conn, "Hello, Go!\n")
}
```

```bash
go run ./lab
# Ready-made copy
go run ./steps/01-tcp
```

**You should see**

- http://127.0.0.1:8080/ → `ERR_INVALID_HTTP_RESPONSE`

**Git checkpoint**

```bash
gofmt -w lab/main.go
go test ./lab
git status -sb
git add go.mod site lab/main.go
git diff --cached
git commit -m "Open a TCP server"
git push -u origin main
```

[net.Listen](https://pkg.go.dev/net#Listen) · [net.Conn](https://pkg.go.dev/net#Conn)

### 19 · 55–61 min · Add a few lines and it is HTTP

- This is the big moment. Same server, same text. Say “hey, now it is HTTP”.
- In the class code these lines live in one function called send. Every later step uses it.
- Go does not add anything here. We typed every byte the browser receives.
- After the live check, open Git and commit checkpoint 02. Show the staged diff before pushing. Use q to exit the pager.
- **Ask** · What happens if we delete the empty line?
- **Reveal** · The browser waits for the end of the headers and shows an empty page. Try it.

**Type this in lab/main.go**

```go
package main

import (
	"fmt"
	"log"
	"net"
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

	send(conn, "200 OK", "text/plain", "Hello, Go!\n")
}

func send(conn net.Conn, status, kind, body string) {
	fmt.Fprintf(conn, "HTTP/1.1 %s\r\n", status)
	fmt.Fprintf(conn, "Content-Type: %s; charset=utf-8\r\n", kind)
	fmt.Fprintf(conn, "Content-Length: %d\r\n", len(body))
	fmt.Fprint(conn, "Connection: close\r\n")
	fmt.Fprint(conn, "\r\n")
	fmt.Fprint(conn, body)
}
```

These old lines are gone:

```go
	fmt.Fprint(conn, "Hello, Go!\n")
```

```bash
go run ./steps/02-http
```

**You should see**

- http://127.0.0.1:8080/ → `Hello, Go!`

**Git checkpoint**

```bash
gofmt -w lab/main.go
go test ./lab
git status -sb
git add lab/main.go
git diff --cached
git commit -m "Speak HTTP"
git push
```

[HTTP/1.1 messages](https://www.rfc-editor.org/rfc/rfc9112.html#section-2.1) · [Content-Length](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.6)

### 20 · 61–66 min · Hey, we send this file. It is HTTP.

- Open site/index.html in the editor first. It is normal HTML with a form and a button.
- Change text/html to text/plain and reload. The same file now shows its tags.
- Yes, the page is ugly. Let people laugh. The next step fixes it.
- After the live check, open Git and commit checkpoint 03. Show the staged diff before pushing. Use q to exit the pager.
- **Ask** · The page asks for a CSS file. Why is it still ugly?
- **Reveal** · The browser asks for style.css and app.js too, but our server answers everything with index.html.

**Type this in lab/main.go**

```go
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
```

These old lines are gone:

```go
	send(conn, "200 OK", "text/plain", "Hello, Go!\n")
```

```bash
go run ./steps/03-file
```

**You should see**

- http://127.0.0.1:8080/ → `Party Wall, black and white`

**Git checkpoint**

```bash
gofmt -w lab/main.go
go test ./lab
git status -sb
git add lab/main.go
git diff --cached
git commit -m "Send an HTML file"
git push
```

[os.ReadFile](https://pkg.go.dev/os#ReadFile) · [Content-Type](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.3)

### 21 · 66–76 min · Our mux: one page, three requests

- Reload and enjoy the colours. Then show the terminal: GET /, GET /style.css, GET /app.js. One page was three requests.
- Open /coffee. The server answers 418 I’m a teapot. It is a real joke from an old RFC.
- This is the largest step. Let people copy the file and type only the mux and one page of their own.
- The function read turns the browser’s text into a Request struct. Walk through it once.
- After the live check, open Git and commit checkpoint 04. Show the staged diff before pushing. Use q to exit the pager.
- **Ask** · How do we add /about?
- **Reveal** · Write one small function that returns a Response and add one line to the map.

**Type this in lab/main.go**

```go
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
```

These old lines are gone:

```go
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	fmt.Println(string(buf[:n]))
	home(conn)
func home(conn net.Conn) {
	page, err := os.ReadFile("site/index.html")
	if err != nil {
		send(conn, "500 Internal Server Error", "text/plain", "Cannot read the file\n")
		return
	}
	send(conn, "200 OK", "text/html", string(page))
func send(conn net.Conn, status, kind, body string) {
	fmt.Fprintf(conn, "HTTP/1.1 %s\r\n", status)
	fmt.Fprintf(conn, "Content-Type: %s; charset=utf-8\r\n", kind)
	fmt.Fprintf(conn, "Content-Length: %d\r\n", len(body))
	fmt.Fprint(conn, "Connection: close\r\n")
	fmt.Fprint(conn, "\r\n")
	fmt.Fprint(conn, body)
```

```bash
go run ./steps/04-mux
```

**You should see**

- http://127.0.0.1:8080/ → `Party Wall in colour`
- http://127.0.0.1:8080/coffee → `I only make tea 🫖`
- http://127.0.0.1:8080/lost → `Nothing here 👻`

**Git checkpoint**

```bash
gofmt -w lab/main.go
go test ./lab
git status -sb
git add lab/main.go
git diff --cached
git commit -m "Build our own mux"
git push
```

[Go maps](https://go.dev/blog/maps) · [Content-Type](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.3) · [418 I'm a teapot](https://www.rfc-editor.org/rfc/rfc2324.html#section-2.3.2)

### 22 · 76–86 min · A form sends POST. We answer “go there”.

- Send a message, then read the dark box on the page. It is exactly what the browser sent, letter by letter.
- There is no JavaScript here. A plain HTML form knows how to speak HTTP.
- Type <b>Hi</b> as a message. html.EscapeString shows it as text, so nobody can put code on our wall.
- Messages live in memory. Restart the server and the wall is empty. The assignment stores data in SQLite.
- After the live check, open Git and commit checkpoint 05. Show the staged diff before pushing. Use q to exit the pager.
- **Ask** · Why not answer the POST with the page itself?
- **Reveal** · Then a reload would send the message again. After a redirect, reload only repeats a harmless GET.

**Type this in lab/main.go**

```go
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
}

var (
	mu   sync.Mutex // one visitor at a time
	wall string     // the messages, as HTML
	last string     // the last form we received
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
	raw, size := first, 0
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
		if strings.ToLower(name) == "content-length" {
			size, _ = strconv.Atoi(strings.TrimSpace(value))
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
	return Request{Method: parts[0], Path: path, Body: string(body), Raw: raw + string(body)}, nil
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
```

These old lines are gone:

```go
	Status string
	Type   string
	Body   string
func home(r Request) Response   { return file("index.html", "text/html") }
	if len(parts) != 3 {
		return Request{}, errors.New("this is not HTTP")
	return Request{Method: parts[0], Path: path}, nil
```

```bash
go run ./steps/05-form
```

**You should see**

- http://127.0.0.1:8080/ → `Send a message: it appears on the wall`

**Git checkpoint**

```bash
gofmt -w lab/main.go
go test ./lab
git status -sb
git add lab/main.go
git diff --cached
git commit -m "Accept a form"
git push
```

[HTML forms on MDN](https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Forms/Sending_and_retrieving_form_data) · [303 See Other](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/303) · [url.ParseQuery](https://pkg.go.dev/net/url#ParseQuery)

### 23 · 86–94 min · JavaScript speaks HTTP too

- Let everybody clap. Open developer tools, Network, and watch one POST /clap for every click.
- Then clap from the terminal with curl. The server cannot tell the difference.
- The reply is JSON, not a page. JavaScript reads it and changes one number.
- This step also checks Host and answers 400 without it. That is the MUST rule from the RFC.
- After the live check, open Git and commit checkpoint 06. Show the staged diff before pushing. Use q to exit the pager.
- **Ask** · Did the page reload?
- **Reveal** · No. JavaScript sent the request itself and changed only the number on the page.

**Type this in lab/main.go**

```go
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
```

These old lines are gone:

```go
	mu   sync.Mutex // one visitor at a time
	wall string     // the messages, as HTML
	last string     // the last form we received
	raw, size := first, 0
		if strings.ToLower(name) == "content-length" {
	return Request{Method: parts[0], Path: path, Body: string(body), Raw: raw + string(body)}, nil
```

```bash
go run ./steps/06-js
# Another terminal
curl -i -X POST http://127.0.0.1:8080/clap
```

**You should see**

- http://127.0.0.1:8080/ → `Click 👏: the number grows and an emoji flies`

**Git checkpoint**

```bash
gofmt -w lab/main.go
go test ./lab
git status -sb
git add lab/main.go
git diff --cached
git commit -m "Count claps"
git push
```

[fetch on MDN](https://developer.mozilla.org/en-US/docs/Web/API/Fetch_API/Using_Fetch) · [Host in RFC 9112](https://www.rfc-editor.org/rfc/rfc9112.html#section-3.2)

### 24 · 94–97 min · Be the browser

- Ask for a prediction first. Choose a method and a path, then press Send.
- Send POST /say. You get a 303 and no page. Press “Follow Location”, because that is what a browser does next.
- Remove Host. The answer is 400, exactly as the RFC sentence with MUST said in Part 1.
- Try a Persian name and look at the request body. This is how a browser sends letters that are not English.

```bash
curl -i -H "Host:" http://127.0.0.1:8080/
```

[Host in RFC 9112](https://www.rfc-editor.org/rfc/rfc9112.html#section-3.2) · [303 See Other](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status/303) · [Content-Length](https://www.rfc-editor.org/rfc/rfc9110.html#section-8.6)

### 25 · 97–100 min · Test the server without a browser

- Until now our eyes in front of the browser were the test. Now the computer does it.
- Run the ready test from web/. It checks the finished program there. To break something, edit web/main.go.
- Show go vet and go build at the end.
- **Ask** · Why does this work without a browser?
- **Reveal** · HTTP is only text. Whoever sends the right text is a browser for our server.

**Complete code**

```go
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
```

```bash
go test -v -run TestRoutes .
go test ./...
go vet ./...
go build -o workshop-server .
```

[net.Pipe](https://pkg.go.dev/net#Pipe) · [Go testing](https://pkg.go.dev/testing#pkg-overview) · [Go commands](https://pkg.go.dev/cmd/go)

### 26 · 100–103 min · Make your own writer

- Fprintln does not know what Shout is. It only needs a Write method.
- Shout holds the next writer and passes the bytes on. Writers can be stacked like pipes.
- This version is for English letters. Some other letters change their byte length in capitals, and then the returned count would be wrong.
- **Ask** · What is the next writer here?
- **Reveal** · conn, the connection to the browser. Shout makes the letters big and passes them on.

**Complete code**

```go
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
```

```bash
go run ./shout
```

**You should see**

- http://127.0.0.1:8080/ → `HELLO, GO!`

[io.Writer](https://pkg.go.dev/io#Writer) · [net.Conn](https://pkg.go.dev/net#Conn)

### 27 · 103–106 min · What did our small server leave out?

- We wrote HTTP by hand to understand it. For real work, use net/http.
- Our server refuses form bodies over 10000 bytes, but it has no time limit and does not limit the headers.
- The assignment starter uses net/http with these limits. Let students find them in main.go.
- **Ask** · What if a client sends one byte per minute?
- **Reveal** · It holds a connection open. Many such clients can use up the server, so we set a time limit.

[net.Conn deadlines](https://pkg.go.dev/net#Conn) · [http.Server](https://pkg.go.dev/net/http#Server) · [Escaping HTML](https://pkg.go.dev/html#EscapeString)

### 28 · 106–110 min · What does a framework do for us?

- Start with our own server. Switch to net/http, then Fiber. Now everybody knows what they do for us.
- Many Go routers keep the http.Handler contract, so they can be mixed. Fiber uses fasthttp and has its own contract.
- The examples show the shape of handlers. Your application still chooses validation, business rules and meaningful status codes.

```bash
go doc net/http.ServeMux
go doc net/http.ResponseWriter
```

[http.Handler](https://pkg.go.dev/net/http#Handler) · [Go routing](https://go.dev/blog/routing-enhancements) · [ResponseWriter](https://pkg.go.dev/net/http#ResponseWriter) · [Fiber routing](https://docs.gofiber.io/guide/routing/)

### 29 · 110–115 min · What do you remember?

- Take four quick questions by default. Let the room vote before you choose. Students can also open the HTML locally.
- A wrong selection immediately shows the correct option and the reason. No names or scores are recorded.
- Use All 24 for independent practice. It includes the optional topics. Jump to the assignment at minute 115.

[http.Handler](https://pkg.go.dev/net/http#Handler) · [http.ServeMux](https://pkg.go.dev/net/http#ServeMux) · [io.Writer](https://pkg.go.dev/io#Writer) · [HTTP/1.1 messages](https://www.rfc-editor.org/rfc/rfc9112.html#section-2.1) · [httptest](https://pkg.go.dev/net/http/httptest)

### 30 · 115–120 min · Build a users API with SQLite

- The live build is complete. Hand out the starter. It uses net/http, so students can compare it with the server we wrote by hand.
- openapi.json is one more contract. This time a person and a computer can both read it.
- Show openapi.json. Demonstrate the intentionally failing challenge tests. Each submission needs additional student-written tests and real SQLite persistence.
- Bonus only. Serve Swagger UI at /docs on the same origin. Try all five operations. End by asking what the framework handles and what remains the author’s job.

```bash
cd ../starter
go list -mod=vendor .
go test ./...
go test -tags challenge ./...
```

[OpenAPI paths](https://spec.openapis.org/oas/v3.1.1.html#paths-object) · [JSON encoding](https://pkg.go.dev/encoding/json#Marshal) · [Go and SQL](https://go.dev/doc/database/) · [SQLite tables](https://www.sqlite.org/lang_createtable.html) · [httptest](https://pkg.go.dev/net/http/httptest) · [Swagger UI](https://swagger.io/docs/open-source-tools/swagger-ui/usage/installation/)

### 31 · Extra · One greeting can reach two places

- Return to the initial vote. Nothing in Greet changes. This is the practical payoff of composition.
- Run the example. Go checks the output comment. A matching example reports PASS.
- Optional depth only if time permits. Ask what happens if the middle of three writers fails.
- **Reveal** · MultiWriter stops at the first error. Earlier writers keep their bytes. There is no rollback.

```bash
go test -v -count=1 ./filelab
```

[io.MultiWriter](https://pkg.go.dev/io#MultiWriter) · [Testable examples](https://go.dev/blog/examples)

### 32 · Extra · Can we write to a read-only file?

- Open the file lab. Show CreateTemp and the first Greet call. Reopen for reading to start at byte zero.
- Trace io.Copy(&buf, src). The destination comes first. The file lab handles errors and cleans up its temporary file.
- Let the class vote on compiler error, runtime error, or success.
- **Reveal** · It compiles. The file has a Write method, but this handle cannot write. The operating system rejects the operation and Go returns an error.

```bash
go run ./filelab
go doc -src io.Copy
```

[os.Open](https://pkg.go.dev/os#Open) · [File.Write](https://pkg.go.dev/os#File.Write) · [io.Copy](https://pkg.go.dev/io#Copy) · [os.CreateTemp](https://pkg.go.dev/os#CreateTemp)

### 33 · Extra · The documentation lives in the code

- Run the first two commands side by side. A function body is easier to show with os.File.Write.
- Open the installed source in the editor under GOROOT/src/io/io.go. The internal directory has a separate import rule.
- Change only the comment above Greet in the supplied file lab. Ask what promise that comment makes.
- **Reveal** · The Go tool reads documentation comments from source. The installed version can differ from the current website.

```bash
go env GOROOT
go doc -src io.Reader
go doc net.Conn
less "$(go env GOROOT)/src/io/io.go"
```

[Go source for io](https://go.dev/src/io/io.go) · [go doc](https://pkg.go.dev/cmd/doc) · [Doc comments](https://go.dev/doc/comment) · [Go source for os](https://go.dev/src/os/file.go) · [Internal packages](https://go.dev/doc/go1.4#internalpackages)

### 34 · Reference · Open these and read more

- Show this page at the end and leave it open while people copy the addresses.
- For beginners, suggest only two. Go Tour first, then Go by Example.

**How the web works**

- What the IETF is: https://www.ietf.org/about/introduction/
- HTTP/1.1, the messages: https://www.rfc-editor.org/rfc/rfc9112.html
- All HTTP methods: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Methods
- All status codes: https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status

**Start with Go**

- Go Tour, learn in the browser: https://go.dev/tour/
- Go by Example, short samples: https://gobyexample.com/
- Why Go was made: https://go.dev/doc/faq
- Go proverbs, the short rules: https://go-proverbs.github.io/

**Server and mux**

- TCP in Go: https://pkg.go.dev/net
- Everything in net/http: https://pkg.go.dev/net/http
- HTML forms and HTTP: https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Forms
- Writing good Go code: https://go.dev/doc/effective_go

**Git**

- Pro Git book in Persian: https://git-scm.com/book/fa/v2
- Pro Git book in English: https://git-scm.com/book/en/v2

### 35 · Reference · Git cheat sheet

- Use the fresh web directory. Configure an empty remote before class. Never force-push to resolve a rejected update.
- Students can use git log --oneline, then git show COMMIT to inspect a checkpoint. To run it in a clean clone, use git switch --detach COMMIT, then go run ./lab. Return with git switch main.

[Git setup](https://git-scm.com/docs/git-init) · [Remote URLs](https://git-scm.com/docs/git-remote) · [Staging files](https://git-scm.com/docs/git-add) · [Git diff](https://git-scm.com/docs/git-diff) · [Commit](https://git-scm.com/docs/git-commit) · [Git push](https://git-scm.com/docs/git-push) · [Working tree](https://git-scm.com/docs/git-status) · [History](https://git-scm.com/docs/git-log)

### 36 · Reference · Go cheat sheet

- All commands run inside web/. go test ./lab compiles the live package and runs any tests there. The reference tests live at the module root.
- The supplied tests check web/main.go, the finished Party Wall. They read the files in site/, so run them from web/.

[Go commands](https://pkg.go.dev/cmd/go) · [gofmt](https://pkg.go.dev/cmd/gofmt) · [go doc](https://pkg.go.dev/cmd/doc) · [Go testing](https://pkg.go.dev/testing#pkg-overview)
