# goref

A CLI tool that looks up Go symbols from the current module and its dependencies, displaying documentation, location, signature, and source — modelled on `zigdoc`.

## Language

**Symbol**:
A named Go declaration (type, function, method, variable, or constant) within a package.
_Avoid_: identifier, definition, entry

**Symbol address**:
The user-facing notation `<packageName>.<SymbolName>` used on the command line (e.g. `http.Server`, `fmt.Println`).
_Avoid_: query, path, reference

**Package name**:
The short identifier declared at the top of Go source files (`package http`). May differ from the last segment of the import path.
_Avoid_: package alias, short name

**Import path**:
The full module-qualified path used in `import` statements (e.g. `net/http`, `gopkg.in/yaml.v3`).
_Avoid_: module path, package path

**Module**:
A Go module defined by a `go.mod` file found by walking up from the current working directory.
_Avoid_: project, workspace

**Package index**:
An in-memory map from package name to one or more import paths, built at query time by loading all packages available to the module.
_Avoid_: registry, cache, manifest

## Relationships

- A **Symbol** belongs to exactly one package (identified by its **import path**)
- A **Symbol address** resolves to an **import path** via the **package index**
- The **package index** is scoped to the **module** found in the nearest `go.mod`
- Ambiguity is reported only when the same **package name** maps to multiple **import paths** that each contain the requested **symbol**

## Example dialogue

> **Dev:** "What happens if I type `goref log.Fatal`?"
> **Domain expert:** "We look up `log` in the package index. If `log` maps to both `log` and `log/slog`, we check whether `Fatal` exists in both. If only one has it, we show that one with no complaint. If both have it, we error and tell the user to be specific."

## Flagged ambiguities

- "package" was used to mean both the **package name** (short, declared in source) and the **import path** (full module path) — resolved: these are distinct terms.
