# Reinventing the wheel with Go

Code and slides from the Go class on 31 December 2026.

We build a small web server by hand: open a TCP connection, read the HTTP request as text, and write the response ourselves, without `net/http`.

## What is here

| Path | What it is |
|---|---|
| `main.go`, `site/` | A minimal server with two pages |
| `web/` | The full workshop project, with every step as its own program |
| `Go-Workshop.html` | The slides, in English and Persian |
| `Speaker-Notes.md` | Notes and full code for each slide |
| [`excersise/`](excersise/README.md) | The exercise after class, in English and Persian |

## Get started

You need [Go](https://go.dev/dl/) and a browser. The root server needs Go 1.27.5 or newer; `web/` works with Go 1.22 or newer.

```bash
git clone https://github.com/Metal-Bat/golang-class-31-Dec-2026.git
cd golang-class-31-Dec-2026
```

**Minimal server:** open http://127.0.0.1:8000

```bash
go run .
```

**Workshop project:** open http://127.0.0.1:8080

```bash
cd web
go run .                 # the finished version
go run ./steps/01-tcp    # or one step at a time
go test ./...            # run the tests
```

Stop a server with Ctrl+C before starting another. All the steps are listed in [web/README.md](web/README.md).

**Slides:** download or clone the repository, then open `Go-Workshop.html` in a desktop browser. Use the arrow keys to move, `I` for the index and `L` to switch language.

These servers are for learning only. Do not use them on a public site.
