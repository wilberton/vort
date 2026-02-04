# Vort

Vort is a small TypeScript-to-JavaScript transpiler with a lightweight type checker. It focuses on a practical subset of TS/JS features and is intended for fast iteration on scripts during development. I don't promise that the code it outputs is complete or correct for all possible typescript features, but it's good enough for my purposes. It's not intended to be a production compiler.

## Features
- Transpiles a subset of TypeScript to JavaScript
- Type checks common TS patterns
- Reports syntax and type errors with line/column info
- Emits readable, formatted JS

## Getting Started

## Prerequisites
- Go 1.23+
- Node.js (for runtime checks in `go test ./tests/...`)

### Build
```sh
go build ./cmd/vort
```

### Run
Transpile a single file:
```sh
./vort example.ts
```

Or transpile all `.ts` files in a directory:
```sh
./vort tests
```

## Running Tests
```sh
GOCACHE=/tmp/go-build-cache go test ./tests/...
```
