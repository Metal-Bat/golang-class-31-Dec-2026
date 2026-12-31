# Build a web server by hand · live lab

Run commands from this directory. Use Go 1.22 or newer and a browser. Create `lab/main.go` for your own code and run it with `go run ./lab`.

Every folder in `steps` is one complete program.

| Step | Run | Open in the browser |
|---|---|---|
| 01 | `go run ./steps/01-tcp` | http://127.0.0.1:8080/ shows an error. That is the lesson |
| 02 | `go run ./steps/02-http` | The same address now works |
| 03 | `go run ./steps/03-file` | The Party Wall without colours |
| 04 | `go run ./steps/04-mux` | With CSS. Also try `/coffee` and `/lost` |
| 05 | `go run ./steps/05-form` | Send a message with the form |
| 06 | `go run ./steps/06-js` | Click the clap button |

The page itself is in `site/`: index.html, style.css and app.js. Change them and reload, no restart needed.

Stop each server with Ctrl+C before starting another. `go run .` starts the finished version. `go run ./filelab` runs the io.Writer exercise. `go run ./shout` shows a page through our own writer. `go test ./...` checks the supplied code.

For local learning only. The server listens on 127.0.0.1, so other computers cannot reach it. It is a small teaching server, so do not put it on a public site.
