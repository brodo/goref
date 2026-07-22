---
name: goref
description: Look up documentation for Go symbols in the standard library and current module dependencies using the `goref` CLI. Use when you need to verify a symbol's signature or documentation before writing Go code. TRIGGER proactively before writing code that calls stdlib or dependency symbols you haven't verified in this session — don't rely on memory for signatures.
---

# Goref Symbol Lookup

Look up documentation, signatures, and source for Go symbols in the standard library and any dependency declared in the nearest `go.mod` using the `goref` CLI.

## When to Use

- User asks what a stdlib function, type, or interface does
- You are about to write code calling a stdlib or dependency symbol — verify the signature first
- User asks about a third-party dependency (e.g. `cli.App`, `zap.Logger`) that appears in `go.mod`
- Fixing a compiler error: `undefined`, `too many arguments`, `cannot use`, `has no field` — look up the symbol before guessing a fix

## When Not to Use

- The symbol is in user-written application code (read the source instead)
- There is no `go.mod` reachable from the working directory
- The user is asking about a package, not a specific symbol (browse `pkg.go.dev` instead)

## Inputs

| Input | Required | Description |
|-------|----------|-------------|
| Symbol | Yes | `<packageName>.<SymbolName>` using the short package name, e.g. `fmt.Println`, `http.Server`, `json.Decoder` |
| Working directory | No | Any directory within the Go module (defaults to current); `goref` walks up to find `go.mod` |

## Workflow

### Step 1: Identify the symbol

Extract the `<packageName>.<SymbolName>` form from the user's question or code context. Use the **short** package name as declared in source, not the full import path:

- `net/http` → `http` → `http.Server`
- `encoding/json` → `json` → `json.Decoder`
- `github.com/urfave/cli/v2` → `cli` → `cli.App`

If the target is a method (e.g. `(*http.Request).FormValue`), look up the receiver type instead (`http.Request`) — methods appear in the parent type's `Source` block.

### Step 2: Run goref

```bash
goref <symbol>
```

Run from anywhere inside the Go module so that dependency symbols are resolvable.

```bash
cd /path/to/module && goref http.Server
```

### Step 3: Interpret the output

The output contains:

| Field | Meaning |
|-------|---------|
| `Symbol` | Fully-qualified import path + name |
| `Location` | Source file path and line number |
| `Category` | `func`, `struct`, `interface`, `type`, `var`, `const` |
| `Signature` | Declaration header |
| `Documentation` | Package-level doc comment |
| `Source` | Full declaration including body |

Use this to answer the user's question, inform the code you are about to write, or correct a misused API.

### Step 4: Handle errors

| Error | Action |
|-------|--------|
| `could not find symbol` | Check spelling and package name; try the parent type if looking up a method |
| `ambiguous: symbol found in multiple packages` | The error lists all matching import paths — ask the user which package they mean, then use that package's short name |
| `no go.mod found` | Run from inside a Go module directory |
| `goref: command not found` | Binary is not on `$PATH` — build with `go build -o goref .` from the repo root or `go install github.com/brodo/goref@latest` |

## Validation

- [ ] `goref` exited with status 0
- [ ] Output contains a `Signature` line matching what the code context expects
- [ ] Any code written after the lookup uses the exact parameter and return types shown

## Common Pitfalls

| Pitfall | Solution |
|---------|----------|
| Using the full import path | Use the short name: `http`, not `net/http` |
| Looking up a method directly | Methods are shown in the parent type's `Source` block; look up the receiver type first |
| Ambiguous package name | Read the error — it lists all matching import paths so you can tell the user exactly which one to pick |
| Symbol is in application code | `goref` covers stdlib and `go.mod` dependencies only; use Read for project-local symbols |
