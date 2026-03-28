# Go Hello World Guide

This page provides a step-by-step explanation of two very common Go programs:
1. Console output (`fmt.Println`)
2. Simple HTTP server (`net/http`)

We also cover practical usage patterns, how to run them, and the difference between `go run` and `go build`.

---

## 1. Basic "Hello, World!" Program

### Program code

```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```

### Explanation
- `package main`: Defines an executable package. A package named `main` is required for the Go command to build an executable.
- `import "fmt"`: Imports the standard library `fmt` package, which provides formatted I/O.
- `func main()`: The entry point of every Go executable. When you run the program, this function executes automatically.
- `fmt.Println("Hello, World!")`: Prints a line to standard output and appends a newline.

### Notes
- You can compile this into a binary with `go build hello.go` and run `./hello`.
- Use `go run hello.go` for quick iteration (compiles to a temp binary and executes immediately).

---

## 2. Basic HTTP handler and HTTP server

### Program code

```go
package main

import (
    "fmt"
    "log"
    "net/http"
)

// hello is the HTTP handler for the root path.
func hello(w http.ResponseWriter, r *http.Request) {
    // Write a plain-text response body.
    fmt.Fprintln(w, "Hello, World!")
}

func main() {
    // Register the hello handler for the root route.
    http.HandleFunc("/", hello)

    log.Println("Server is starting on http://localhost:8080...")

    // Start the HTTP server on port 8080.
    // The second argument is nil, so DefaultServeMux is used.
    if err := http.ListenAndServe(":8080", nil); err != nil {
        log.Fatalf("Server failed to start: %v", err)
    }
}
```

### Explanation
- `package main`: Again this is an executable package.
- `import ("fmt" "log" "net/http")`: Importing `fmt` for output formatting, `log` for structured log messages, and `net/http` for HTTP server features.
- `func hello(w http.ResponseWriter, r *http.Request)`: This is a request handler. `w` writes HTTP status/body and `r` contains request details.
- `http.HandleFunc("/", hello)`: Registers the `hello` handler for requests to `/`.
- `http.ListenAndServe(":8080", nil)`: Starts a server on port 8080 and uses the default request multiplexer.
- `log.Fatalf(...)`: Logs errors and exits if the server fails.

### Key behavior
- A GET request to `http://localhost:8080/` returns `Hello, World!` in a plain response body.
- Any other route not explicitly handled returns `404 page not found`.

---

## 3. How to run

### Option A: `go run`

```bash
go run hello.go
# or
go run hello_server.go
```

- Convenience command for development.
- Internally compiles and executes the binary in one step.

### Option B: `go build`

```bash
go build -o hello hello.go
./hello

go build -o hello_server hello_server.go
./hello_server
```

- Generates a binary in the current folder.
- Useful for production deployments or benchmarking.

### Quick test

```bash
curl http://localhost:8080/
# Expected
Hello, World!
```

---

## 4. Difference between `go run` and `go build`

- `go run`:
  - Build then execute in one step.
  - Temporary binary placed in a temp directory and deleted after run exits.
  - Great for quick prototyping.

- `go build`:
  - Produces an executable binary (`./hello`, `./hello_server`).
  - You can inspect and ship this binary.
  - Ideal for production.

Additional tip: `go test` is not needed for these simple examples but should be used for package/unit tests in real projects.
