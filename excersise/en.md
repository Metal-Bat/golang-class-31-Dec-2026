# Exercise · Finish the project as a full CRUD API

[فارسی](fa.md) · [API contract](openapi.json)

In class we built the Party Wall in [`web/`](../web), with almost everything in one `main.go`. Now finish it: add a **users API** that can create, read, update and delete, split the code into packages, and test it.

## Rules

1. **Do not use AI to write your code.** You may use it only to search and learn.
2. **Ask for help** anywhere you need it.
3. **Do not be afraid to ask questions.** No question is too small.
4. **Learn Go and Git.** That is the real goal, more than finishing every task.

## Start

You need [Go](https://go.dev/dl/) 1.22 or newer and [Git](https://git-scm.com/downloads). You do the whole exercise in **your own repository**.

1. Create a free account on [GitHub](https://github.com/signup) or [GitLab](https://gitlab.com/users/sign_up), if you do not have one.
2. Create a new, **empty** repository named `users-api`. Do not add a README, license or `.gitignore` there.
3. Set up sign-in for Git. Your account password does not work for `git push`; use an SSH key or an access token ([GitHub](https://docs.github.com/en/authentication), [GitLab](https://docs.gitlab.com/user/ssh/)). Never put a token or password in your code or in a commit.
4. Tell Git who you are. This name and email are visible in every commit.

```bash
git config --global user.name "YOUR NAME"
git config --global user.email "YOUR_EMAIL"
```

5. Copy the class code and push it to your repository. On GitLab, use `gitlab.com` in the address. With an SSH key, use the SSH address that your repository page shows.

```bash
git clone https://github.com/Metal-Bat/golang-class-31-Dec-2026.git users-api
cd users-api
git remote rename origin class
git remote add origin https://github.com/YOUR_ACCOUNT/users-api.git
git remote -v
git push -u origin main
```

Now `origin` is your repository and `class` is the class code. Open your repository in the browser and check that the files are there. Then run the project:

```bash
cd web
go test ./...
go run .
```

Work inside `web/`. Leave `web/steps/` as it is, so you can look back at each step. After every small part that works, commit and push:

```bash
git status
git add FILE_NAME
git commit -m "Add user validation"
git push
```

## Required tasks

### 1. Split the code into packages

Today everything is in package `main`. Give each package one job. This is one possible layout; you may choose another if you can explain it:

```text
web/
  main.go              only reads settings, connects the parts and starts the server
  internal/wall/       the Party Wall pages from class
  internal/user/       the User type, validation and the Store interface
  internal/memory/     a Store that keeps users in memory
  internal/httpapi/    routes, handlers and JSON
```

- [ ] Use `net/http` instead of our handmade server. Compare what it does for you with what we wrote.
- [ ] The Party Wall still works: `/`, `/style.css`, `/app.js`, `/coffee`, `/say` and `/clap`.
- [ ] `main` contains no validation, storage or handler code.
- [ ] Handlers use the `Store` interface, not one specific store.
- [ ] No user data in global variables. Pass the store to the code that needs it.

The class tests call `handle(conn)` directly, so they will stop compiling when you move to `net/http`. Rewrite them with `httptest` and keep checking the same behaviour.

### 2. Build the CRUD

Start with a store in memory. Many requests can arrive together, so protect it with a mutex.

| Request | Success | Details |
|---|---|---|
| `POST /users` | 201 and the user | Set `Location` to `/users/{id}` |
| `GET /users` | 200 and an array | Sort by ID. An empty list is `[]`, not `null` |
| `GET /users/{id}` | 200 and the user | |
| `PUT /users/{id}` | 200 and the new user | Replaces both fields. The ID stays the same |
| `DELETE /users/{id}` | 204 and no body | Deleting again returns 404 |

A request body looks like this. The server chooses the `id`.

```json
{"name": "Ada", "email": "ada@example.test"}
```

- `name`: trim the spaces around it. It must have 1 to 80 characters (Unicode, not bytes) and no NUL character.
- `email`: at most 254 characters and must match the pattern in [openapi.json](openapi.json). It must be unique, and `ADA@example.test` equals `ada@example.test`.
- Both fields are required. Reject unknown fields.
- A rejected `PUT` must not change the saved user.

Every error is JSON with one field, for example `{"error":"user not found"}`. Write internal details to the server log, not to the response.

| Problem | Status |
|---|---|
| Bad ID, broken JSON, extra JSON, or a missing, unknown or invalid field | 400 |
| User does not exist | 404 |
| Email is already used | 409 |
| Body is larger than 16 KiB | 413 |
| `Content-Type` is not `application/json` | 415 |
| Unexpected storage error | 500 |

Try it by hand:

```bash
base=http://127.0.0.1:8080
curl -i "$base/users"
curl -i -H 'Content-Type: application/json' -d '{"name":"Ada","email":"ada@example.test"}' "$base/users"
curl -i "$base/users/1"
curl -i -X PUT -H 'Content-Type: application/json' -d '{"name":"Ada L","email":"ada.l@example.test"}' "$base/users/1"
curl -i -X DELETE "$base/users/1"
```

### 3. Write tests

Tests are the most important part. An API that works but has no tests is not finished.

- [ ] **Validation:** table-driven tests for good and bad names and emails. Include a name with an apostrophe and a Persian name.
- [ ] **Store:** test create, read, list, replace, delete, duplicate email and missing user.
- [ ] **Handlers:** use `httptest` for all five operations. Check the status, headers and body.
- [ ] **Errors:** at least one test for every row of the error table. For 500, write a fake store that always fails.
- [ ] **After a change:** read the user again after `PUT`, `DELETE` and a rejected `PUT`.
- [ ] **Many requests together:** create users from several goroutines and run with `-race`.
- [ ] **A bug you found:** write a test that fails, fix the bug, and see the test pass.

Each test creates its own data and must pass alone, in any order. Run these before every push:

```bash
gofmt -l .
go vet ./...
go test -count=1 ./...
go test -race ./...
go test -cover ./...
```

`gofmt -l .` should print nothing. `-race` needs a C compiler such as `gcc`. Use the coverage number to find code you forgot to test, not as a score.

## Bonus tasks

Do these in any order, after the required tasks work.

### Bonus 1 · SQLite database

- [ ] Write a second `Store` that saves users in a SQLite file. If your interface is good, the handlers do not change.
- [ ] Create the table at startup without deleting old data.
- [ ] Use placeholders (`?`) for all user data. Never build SQL by joining strings.
- [ ] Let a database constraint reject duplicate emails.
- [ ] Close `rows` and check `rows.Err()`.
- [ ] Run the same store tests against both stores. Use a real SQLite file in `t.TempDir()`.
- [ ] Test that a user is still there after closing and reopening the database.
- [ ] Add the database file to `.gitignore`.

Two common drivers are [mattn/go-sqlite3](https://pkg.go.dev/github.com/mattn/go-sqlite3), which needs a C compiler, and [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite), which does not. Check which Go version your driver needs.

### Bonus 2 · Documentation with Go tools

- [ ] Write a comment for every package and every exported name. Start the comment with the name: `// Store saves users.`
- [ ] Add at least one `Example` function with an `// Output:` comment, so `go test` checks it. See [`web/filelab/example_test.go`](../web/filelab/example_test.go).
- [ ] Read your documentation as a stranger would. Is anything unclear?

```bash
go doc ./internal/user
go doc -all ./internal/user
go doc -http ./internal/user   # opens a browser; needs Go 1.25 or newer
```

### Bonus 3 · Swagger

- [ ] Serve [openapi.json](openapi.json) at `GET /openapi.json`.
- [ ] Serve Swagger UI at `GET /docs` from the same Go program. Put the files from [swagger-ui-dist](https://www.npmjs.com/package/swagger-ui-dist) in the project and include them with `go:embed`, so it works offline.
- [ ] Try all five operations with the "Try it out" button.
- [ ] Test that both routes work. If your API and the contract differ, fix one of them.

### Bonus 4 · Report: why is this not secure?

Write `web/SECURITY.md`, about one or two pages. Find **at least five** problems in your finished project. For each one, explain:

1. **What** is the problem, and where is it in the code?
2. **How** could someone abuse it? Show it on your own computer if you can, for example with `curl`.
3. **What harm** could it do?
4. **How** would you fix it?

Questions to help you start:

- Who is allowed to delete a user?
- Who can read the traffic between the browser and the server?
- What happens if a client sends one byte per minute, or a million requests?
- Can another website make your browser send a form to this server?
- What personal data do we store, and who can list it?
- What does the wall show to everyone after someone sends a form?

Also name two things the project already does well, and say what they protect against. Test only your own server on your own computer.

## Hand in

Finish the project, push it to your own repository and send me the link. If the repository is private, give me access too.

- [ ] All required tasks are done and all tests pass.
- [ ] `git status` shows nothing left to commit, and your latest code is visible on GitHub or GitLab.
- [ ] The history has small commits with clear messages.
- [ ] There are no passwords, tokens, compiled programs or database files in Git.
- [ ] `web/README.md` explains how to run and test the project, and which bonus tasks you did.
- [ ] It also has a short note: one design decision and why, one bug a test found, and one thing you learned.

Last check: clone your repository into a new folder and run the tests there. If they pass, it will work for me too.

Not finished? Push what you have and write where you got stuck.

## Documentation you may need

You do not need to read everything. Open the row for the task you are working on.

| Topic | Read |
|---|---|
| Learn Go | [Tour of Go](https://go.dev/tour/) · [Go by Example](https://gobyexample.com/) · [Effective Go](https://go.dev/doc/effective_go) · [Standard library](https://pkg.go.dev/std) |
| Learn Git | [Pro Git book](https://git-scm.com/book/en/v2) · [GitHub: Hello World](https://docs.github.com/en/get-started/start-your-journey/hello-world) · [GitLab: Learn Git](https://docs.gitlab.com/topics/git/) |
| Packages | [How to write Go code](https://go.dev/doc/code) · [Organizing a module](https://go.dev/doc/modules/layout) |
| HTTP and routes | [net/http](https://pkg.go.dev/net/http) · [Routing](https://go.dev/blog/routing-enhancements) · [HTTP on MDN](https://developer.mozilla.org/en-US/docs/Web/HTTP) · [Status codes](https://developer.mozilla.org/en-US/docs/Web/HTTP/Reference/Status) |
| JSON | [encoding/json](https://pkg.go.dev/encoding/json) · [JSON and Go](https://go.dev/blog/json) |
| Errors | [Working with errors](https://go.dev/blog/go1.13-errors) |
| Mutex and races | [sync](https://pkg.go.dev/sync) · [Race detector](https://go.dev/doc/articles/race_detector) |
| Tests | [Add a test](https://go.dev/doc/tutorial/add-a-test) · [testing](https://pkg.go.dev/testing) · [httptest](https://pkg.go.dev/net/http/httptest) · [Table-driven tests](https://go.dev/wiki/TableDrivenTests) |
| SQLite | [Databases in Go](https://go.dev/doc/database/) · [database/sql](https://pkg.go.dev/database/sql) · [SQL in SQLite](https://www.sqlite.org/lang.html) · [SQL injection](https://go.dev/doc/database/sql-injection) |
| Go documentation | [Doc comments](https://go.dev/doc/comment) · [Testable examples](https://go.dev/blog/examples) |
| Swagger | [OpenAPI guide](https://learn.openapis.org/) · [Install Swagger UI](https://swagger.io/docs/open-source-tools/swagger-ui/usage/installation/) · [embed](https://pkg.go.dev/embed) |
| Security | [OWASP API Security](https://owasp.org/API-Security/) · [OWASP Cheat Sheets](https://cheatsheetseries.owasp.org/) · [Go security](https://go.dev/doc/security/best-practices) |

If a page does not open, `go doc` also works offline for the standard library, for example `go doc net/http.ServeMux`.
