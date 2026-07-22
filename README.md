# goref

A CLI tool for looking up Go symbols — inspired by [`zigdoc`](https://github.com/rockorager/zigdoc). Given a `<package>.<Symbol>` address, `goref` shows the documentation, file location, category, signature, and full source for any symbol in the standard library or in the current module's dependencies.

## Usage

```
goref [options] <symbol>
```

Symbols are addressed as `<packageName>.<SymbolName>`, where `packageName` is the short name declared in the source files (e.g. `http`, not `net/http`).

```sh
goref fmt.Println
goref http.Server
goref json.Decoder
goref cli.App
```

## Example output

```
Symbol:        net/http.Server
Location:      /usr/local/go/src/net/http/server.go:2964
Category:      struct
Signature:     type Server struct
Documentation:
    A Server defines parameters for running an HTTP server.
    The zero value for Server is a valid configuration.
Source:
    type Server struct {
        Addr    string
        Handler Handler
        ...
    }
```

## How it works

1. Walks up from the current directory to find the nearest `go.mod`.
2. Loads all available packages (`std` + module dependencies) using `golang.org/x/tools/go/packages` to build a `packageName → importPath` index.
3. Resolves the short package name to a full import path, then loads the package AST with `go/doc` to find the symbol.
4. Re-parses the source file from disk to display the complete declaration including function bodies.

**Ambiguity:** if two packages share the same name _and_ both contain the requested symbol, `goref` reports an error listing the full import paths so you can narrow your query.

## Prerequisites

- Go 1.22+

## Install

```sh
go install github.com/brodo/goref@latest
```

Or build from source:

```sh
git clone https://github.com/brodo/goref.git
cd goref
go build -o goref .
```

## Development

```sh
task build   # build binary
task test    # run tests (runs lint first)
task format  # gofmt all source files
```

Dev tools are pinned in `tools/go.mod`. Install them once with:

```sh
go -C tools mod download
```

