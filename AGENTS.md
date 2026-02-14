# Repository Guidelines

## Project Structure & Module Organization
This repository is a small Go CLI that fetches fully rendered HTML from a URL using a headless browser.

- `main.go`: entry point and core scraping flow (`chromedp` navigation, wait, HTML extraction, file write).
- `go.mod` / `go.sum`: module and dependency definitions.
- Generated outputs should stay local (for example `output.html`) and must not be committed.

As the project grows, keep browser logic in dedicated packages (for example `internal/scraper/`) and reserve `main.go` for CLI wiring.

## Build, Test, and Development Commands
- `go run . <url> <output-file>`: run locally and save rendered HTML.
  - Example: `go run . https://example.com output.html`
- `go build ./...`: compile all packages and validate dependencies.
- `go test ./...`: run all tests (add tests before expanding behavior).
- `gofmt -w .`: format Go source files.

## Coding Style & Naming Conventions
- Follow standard Go formatting (`gofmt`) and idioms.
- Use tabs for indentation (default Go style).
- Prefer short, clear names for local variables (`url`, `html`, `ctx`) and descriptive exported names when needed.
- Keep functions focused: browser setup, page fetch, and output handling should stay logically separated.
- Use lowercase file names; tests should be in `*_test.go` files.

## Testing Guidelines
- Use Go’s built-in `testing` package.
- Place tests next to code (`main_test.go` or package-level `*_test.go`).
- Name tests as `Test<Behavior>` (for example `TestFetchRenderedHTML_WritesHTML`).
- Prefer deterministic tests with mockable boundaries; avoid flaky network-dependent tests in default runs.

## Commit & Pull Request Guidelines
No existing commit history is available yet, so use this convention:
- Commit messages: imperative, concise, with scope when useful.
  - Example: `feat: save rendered html to output file`
- PRs should include:
  - What changed and why
  - How to run/verify (`go run`, `go test`, `go build`)
  - Any behavior changes (CLI args, output format)
