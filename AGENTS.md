# AGENTS.md
<!-- cspell:ignore linters -->

This file provides guidance to AI agents when working with code in this
repository. For developers and general project information, please refer to
[README.md](README.md) first.

## Related Documentation

- [README.md](README.md) — Package overview and API reference.
- [BUILDING.md](BUILDING.md) — Shared build-system reference for all
  darvaza.org projects (make targets, tooling, linting, CI, pre-commit
  workflow, troubleshooting).
- [TESTING.md](TESTING.md) — Testing patterns and guidelines for all
  darvaza.org projects.
- [TESTING_core.md](TESTING_core.md) — Core-specific testing patterns.

## Repository Overview

`darvaza.org/core` is a foundational Go utility library that provides
essential helpers and common functionality with zero external dependencies.
It serves as the base for other darvaza.org projects.

## Prerequisites

- Go 1.25 or later (the project's minimum).
- `make` available; `$GOPATH` configured.

See [BUILDING.md → Required Tools](BUILDING.md#required-tools) for the
full toolchain.

## Code Architecture

### Key Design Principles

- **Zero dependencies**: only the Go standard library and minimal
  `golang.org/x` packages.
- **Generic programming**: extensive use of Go generics for type-safe
  utilities.
- **Single package**: the library is the `core` package; no subpackages.
  Build tools written in Go are `main` packages under `internal/build/`.

### Major Components

- **Error handling** (`errors.go`, `panicerror.go`, `compounderror.go`):
  advanced error wrapping with stack traces, panic recovery, and compound
  errors.
- **Context utilities** (`context.go`): type-safe context keys with
  `ContextKey[T]`.
- **Network utilities** (`addrs.go`, `addrport.go`, `splithostport.go`):
  address parsing, interface enumeration.
- **Generic collections** (`slices.go`, `lists.go`, `maps.go`): functional
  programming patterns for collections.
- **Synchronisation** (`sync.go`): advanced synchronisation primitives.

## Testing

- Table-driven tests via `TestCase` apply when ≥2 rows of shared-shape
  data feed one assertion path; otherwise write plain test functions.
  See [TESTING.md](./TESTING.md) for the full decision rule.
- All testing utilities are public in `testing.go` for external use.
- Comprehensive coverage for generic functions is expected.
- Core-specific testing patterns and self-testing approaches are in
  [TESTING_core.md](./TESTING_core.md).
- Test execution flags and the generated `test` rule are documented in
  [BUILDING.md → Test Execution Options](BUILDING.md#test-execution-options).

## TinyGo

The package supports TinyGo. TinyGo's runtime reports no call frames,
so the code that captures them builds only without the `tinygo` tag:

- `stack_frames.go` (`!tinygo`) captures frames from the runtime;
  `stack_frames_tinygo.go` (`tinygo`) provides `Here`, `StackFrame` and
  `StackTrace` that capture nothing.
- `canCaptureStack` states, per build, whether frames are captured. The
  package defines it beside the capture code, for `AssertTopFrame`;
  `core_test` defines its own in `stack_frames_testutils*_test.go`.
- A test that states a captured frame goes in a `!tinygo` file. Where
  only part of a test depends on frames, such as a row of a table or a
  check that a stack was captured, that part states the captured result
  where `canCaptureStack` is true and the empty one where it is false.
  A test of what is done with frames can build its stack with
  `NewStackForTest`, so it runs the same in every build.

Outside js/wasm and wasip1/wasm, TinyGo's net package cannot list
network interfaces. `canListInterfaces`, defined per build in
`addrs_testutils*_test.go`, states whether it can; a test that lists
interfaces or their addresses asserts the error where it is false.

`make tidy` lints the default build only; check `tinygo` files with
`make vet GOVET_FLAGS='-tags=tinygo'`, which compiles the package and its
tests with them.

## Build & Tooling Reference

This repo uses the shared darvaza.org build system. Most-used commands:

```bash
make all          # full build cycle (get, generate, tidy, build)
make tidy         # format, lint, validate
make test         # run tests (no cache reuse)
make coverage     # tests with coverage
```

Full reference in [BUILDING.md](BUILDING.md). Key sections:

- [Build Targets](BUILDING.md#build-targets) — primary and per-module
  targets.
- [Test Execution Options](BUILDING.md#test-execution-options) —
  `GOTEST_FLAGS` semantics; the generated `test` rule passes `-count=1`.
- [Coverage System](BUILDING.md#coverage-system-make_coveragesh) —
  integration and self-coverage, the report format and output files.
- [Code Quality Standards](BUILDING.md#code-quality-standards) — revive
  linting limits (function length, complexity, argument counts).
- [Field Alignment](BUILDING.md#field-alignment) — safe `fieldalignment`
  workflow via probe file.
- [golangci-lint Configuration](BUILDING.md#golangci-lint-configuration).
- [Documentation Standards](BUILDING.md#documentation-standards) —
  LanguageTool, CSpell, Markdownlint conventions and common issues.
- [Pre-commit Checklist](BUILDING.md#pre-commit-checklist).
- [CI/CD Integration](BUILDING.md#cicd-integration) including DeepSource
  configuration.
- [Troubleshooting](BUILDING.md#troubleshooting).

## Important Notes

- This is a utility library — no business logic, only reusable helpers.
- The zero-dependency discipline is load-bearing; do not introduce
  external imports beyond the standard library and minimal `golang.org/x`.
