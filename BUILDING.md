# Build System Documentation for Darvaza.org Projects
<!-- cspell:words GOARCH wasmtime -->

This document describes the shared build system architecture and usage patterns
used across all darvaza.org projects. These guidelines ensure consistent build
behaviour, quality tooling, and reliable CI/CD workflows across the entire
ecosystem.

## Overview

The darvaza.org projects use a sophisticated, shared build system designed
to work seamlessly across both individual projects and monorepos. The system
provides consistent tooling, configuration, and workflows whilst maintaining
project independence.

## Architecture

### Core Components

The build system consists of these key elements:

1. **Shared Makefile** (`/Makefile`) - Main build orchestration.
2. **Internal Build Tools** (`/internal/build/`) - Shell scripts, Go tools and
   configurations.
3. **Configuration Files** - Standard files like `.editorconfig`,
   `.golangci.yml`, `renovate.json`.
4. **GitHub Workflows** (`/.github/workflows/`) - CI/CD automation.
5. **Dynamic Rule Generation** - Module discovery and Makefile rule creation.
6. **Temporary Directory** (`.tmp/`) - Generated files and build artefacts.

### Design Philosophy

- **Monorepo-compatible**: Works with single projects or multi-module
  repositories.
- **Dynamic discovery**: Automatically finds Go modules and generates build
  rules.
- **Consistent tooling**: Same linting, formatting, and testing across all
  projects.
- **Version-aware**: Selects appropriate tool versions based on Go version.
- **Tool detection**: Graceful fallback when optional tools aren't available.

## Directory Structure

```text
project-root/
├── Makefile                    # Main build orchestration
├── .editorconfig              # Editor configuration
├── .golangci.yml              # Go linting configuration
├── .gitignore                 # Git exclusions (includes .tmp)
├── renovate.json              # Dependency update configuration
├── .github/workflows/         # CI/CD workflows
│   ├── build.yml             # Multi-version Go builds
│   ├── platforms.yml        # Cross-platform test and race, gated on Linux
│   ├── codecov.yml           # Coverage reporting
│   ├── renovate.yml          # Dependency updates
│   ├── claude.yml            # Claude Code workflow
│   └── claude-code-review.yml # Claude PR review workflow
├── .tmp/                      # Generated files (gitignored)
│   ├── index                 # Module discovery index
│   ├── gen.mk                # Generated Makefile rules
│   ├── coverage/             # Coverage reports and scripts
│   └── languagetool-dict.txt # Generated dictionary
└── internal/build/           # Build system implementation
    ├── gen_index.sh          # Module discovery
    ├── gen_mk.sh             # Dynamic rule generation
    ├── get_version.sh        # Tool version selection
    ├── make_coverage.sh      # Coverage collection
    ├── make_codecov.sh       # Codecov integration
    ├── fix_whitespace/       # Whitespace normalisation, in Go
    ├── merge_coverage.sh     # Coverage profile merging
    ├── cspell.json           # Spell checking configuration
    ├── markdownlint.json     # Markdown linting configuration
    ├── languagetool.cfg      # Grammar checking configuration
    └── revive.toml           # Additional Go linting rules
```

## Key Build Scripts

### Module Discovery (`gen_index.sh`)

Automatically discovers Go modules in the repository:

- Scans for `go.mod` files recursively.
- Extracts module paths and dependencies.
- Generates an index file with module metadata.
- Handles module replacement directives.
- Supports grouping prefixes for organisation.

**Output Format**: `name:directory:module_path:dependencies`

### Dynamic Rule Generation (`gen_mk.sh`)

Creates Makefile rules for each discovered module:

- Generates file lists for each module.
- Creates per-module targets (`tidy-core`, `test-resolver`, etc.).
- Handles module dependencies and build order.
- Supports conditional rule generation based on file presence.
- Generates revive exclusions for submodules.

**Generated Commands**:

- `build` - Compile Go packages
- `coverage` - Run tests with coverage collection
- `get` - Download module dependencies
- `race` - Run tests with race detection (CGO_ENABLED=1)
- `test` - Run unit tests (no cache reuse)
- `tidy` - Format, lint, and validate code
- `up` - Update module dependencies
- `vet` - Vet packages; compiles each package and its tests, so it
  doubles as a cross-platform compile check under `GOOS` and `GOARCH`

### Tool Version Selection (`get_version.sh`)

Selects appropriate tool versions based on Go version:

- Compares current Go version against requirements.
- Returns compatible tool versions.
- Supports version progression (newer Go = newer tools).
- Graceful fallback for unknown versions.

**Beyond tool versions:** the script takes a Go-version baseline
and an ordered list of arbitrary string values, returning the
one matching the current Go (or the last, for newer Go). The
values don't have to be version strings — any per-tier value
works, so the same picker can select per-tier config files when
a rule set diverges across tool releases. Binary and config then
move in lock-step per Go tier:

```make
REVIVE_VERSION   ?= $(shell $(TOOLSDIR)/get_version.sh 1.24 v1.14.0 v1.15.0)
REVIVE_CONF_FILE ?= $(shell $(TOOLSDIR)/get_version.sh 1.24 revive-v1.14.toml revive.toml)
REVIVE_CONF      ?= $(TOOLSDIR)/$(REVIVE_CONF_FILE)
```

### Coverage System (`make_coverage.sh`)

Coverage testing for one module, from two perspectives:

- **Integration coverage**: one `go test -coverpkg=./...` run over the
  whole module, so a package is credited with the lines other packages'
  tests reach as well.
- **Self-coverage**: one run per package, counting only what its own
  tests reach. The per-package profiles are merged into one for the
  module.

Each package is reported as `94.4% (21.4%)`: its self-coverage, then the
share of the module's statements its tests reach in the integration run.
A package with no self-coverage figure, or a zero one, shows the
integration figure alone.

- Usage:
  `make_coverage.sh <module_name> <module_dir> <coverage_dir> [flags...]`,
  where any flags are passed to `go test`, and `GO` is read from the
  environment. The generated `coverage` rules pass `GOTEST_FLAGS` as
  those flags.
- Runs with `-covermode=atomic`.
- Writes the profiles `coverage_<name>.prof` and
  `coverage_<name>_self.prof`, each with a `.func` report and its
  `go test` output in a `.stdout` file beside it, and the HTML report
  `coverage_<name>.html` from the self-coverage profile.
- Uses `go -C` for proper directory handling.
- When the integration run fails, shows a filtered tail of its output and
  stops; the full output stays in `coverage_<name>.stdout`.

### Coverage Merge Utility (`merge_coverage.sh`)

Standalone utility for merging coverage profiles:

- Takes header from first file and appends data from all others.
- Proper error handling for empty or missing files.
- Follows Unix philosophy of single responsibility.
- Used by main coverage system and available for manual operations.

### Codecov Integration (`make_codecov.sh`)

Codecov integration for monorepo coverage:

- Generates the upload script.
- One call per module with module-specific flags.
- Uploads a module's self-coverage profile, `coverage_<name>_self.prof`,
  when it holds data; otherwise its integration profile,
  `coverage_<name>.prof`; otherwise nothing.
- Relies on Codecov's automatic configuration detection, and on
  `CODECOV_TOKEN` in the environment.

## Temporary Directory (`.tmp/`)

The `.tmp/` directory contains generated files and build artefacts:

### Key Files

- **`index`**: Module discovery results from `gen_index.sh`.
- **`gen.mk`**: Generated Makefile rules included by main Makefile.
- **`languagetool-dict.txt`**: Auto-generated dictionary from cspell words.
- **`coverage/`**: Coverage data. For each module, the integration and
  self-coverage profiles, function reports and `go test` output, the HTML
  report, and a `coverage_<name>/` tree of per-package profiles. Beside
  them, the repository-wide `coverage.out` and `coverage_self.out` that
  `merged-coverage` writes, and the `codecov.sh` upload script.

### Gitignore Integration

The `.tmp/` directory is excluded from version control via `.gitignore`:

```gitignore
.tmp
*.test
```

This prevents build artefacts from being committed whilst allowing the build
system to cache generated files locally.

## Configuration Files

### Editor Configuration (`.editorconfig`)

Standardises code formatting across editors:

```ini
root = true

[*]
charset = utf-8
end_of_line = lf
indent_style = tab
indent_size = 8
insert_final_newline = true
trim_trailing_whitespace = true
max_line_length = 80

[*.go]
indent_size = 4

[*.{json,yaml,yml,md}]
indent_style = space
indent_size = 2

[{go.mod,go.sum}]
max_line_length = off
```

### golangci-lint Configuration

Comprehensive Go code analysis via `.golangci.yml`:

- Uses golangci-lint v2.8.0+ with v2 configuration format.
- Enables 15+ linters including `fieldalignment`, `revive`, `staticcheck`.
- Configures revive with 20+ specific rules.
- Excludes generated code and common false positives.
- Integrates formatters (`gofmt`, `goimports`).

### Dependency Management (`renovate.json`)

Automated dependency updates:

- Extends Renovate's recommended configuration.
- Keeps `go.mod` on Go 1.25, the project's minimum, and offers only the
  module updates that support it. Raising the minimum is the project's
  decision.
- Leaves the Go versions in the workflows to be updated by hand.
- Runs `go mod tidy` after updates.
- JSON schema validation for configuration.

## Build Targets

### Primary Targets

- **`all`**: Complete build cycle (`get`, `generate`, `tidy`, `build`).
- **`clean`**: Remove temporary files and build artefacts.
- **`clean-coverage`**: Remove coverage files and reports.
- **`fmt`**: Format Go code and fix whitespace.
- **`tidy`**: Format, lint, and validate code.
- **`generate`**: Run `go:generate` directives.
- **`coverage`**: Run tests with coverage collection per module.
- **`merged-coverage`**: Run `coverage`, then merge the modules' profiles
  into repository-wide `coverage.out` and `coverage_self.out`.
- **`codecov`**: Run `merged-coverage` and generate the Codecov upload
  script, `codecov.sh`.
- **`race`**: Run tests with race detection enabled per module.

### Per-Module Targets

The system automatically generates targets for each discovered module:

- **`tidy-{module}`**: Lint and validate specific module.
- **`test-{module}`**: Run tests for specific module.
- **`build-{module}`**: Build specific module.
- **`coverage-{module}`**: Run coverage tests for specific module.
- **`race-{module}`**: Run race detection tests for specific module.
- **`get-{module}`**: Download dependencies for specific module.
- **`up-{module}`**: Update dependencies for specific module.
- **`vet-{module}`**: Vet specific module, cross-compiling its tests.

### Tool Integration

#### Optional Tool Detection

The build system gracefully handles missing tools:

- **markdownlint**: Markdown formatting via `pnpx`.
- **cspell**: Spell checking for docs and code.
- **languagetool**: Grammar checking for documentation.
- **shellcheck**: Shell script validation.
- **jq**: JSON processing for configuration.

Tools are auto-detected and replaced with `true` (no-op) if unavailable.

#### Required Tools

- **Go 1.25+**: Required minimum.
- **golangci-lint**: Go code linting (version selected by Go version).
- **revive**: Additional Go linting rules.
- **make**: Build orchestration.
- **git**: Version control operations.

## Testing Framework

### Coverage Collection

The coverage system provides comprehensive testing:

1. **Module Discovery**: Finds all Go modules automatically.
2. **Individual Testing**: Tests each module with full coverage.
3. **Progress Reporting**: Shows real-time progress and coverage percentages.
4. **Report Generation**: `merged-coverage` merges the modules' profiles
   into repository-wide reports.

### CI/CD Integration

GitHub Actions workflows provide:

- **Build Testing**: Tests across Go 1.25, 1.26 and 1.27.
- **Cross-platform Testing**: Under each of those Go versions,
  `platforms.yml` vets the windows, darwin, js/wasm and wasip1/wasm
  targets from Linux, and runs `make tidy` for windows and darwin, to
  lint the files specific to them. It runs the test and race suites
  natively on Linux, macOS and Windows, and the test suite on js/wasm
  under Node.js and on wasip1/wasm under wasmtime. TinyGo builds and runs
  the test suite on Linux. The macOS, Windows, WebAssembly and TinyGo
  jobs are gated behind the Linux ones, so a cross-compile, tidy or Linux
  failure skips them.
- **Coverage Reporting**: Automatic Codecov uploads.
- **Dependency Updates**: Automated Renovate PRs.
- **Branch Protection**: Ignores WIP branches.

### Test Execution Options

The generated `test` rule runs
`$(GO) test -count=1 $(GOTEST_FLAGS) ./...`; any flags you pass via
`GOTEST_FLAGS` are appended:

```bash
# Run with race detection via dedicated target
make race

# Run race detection with verbose output
make race GOTEST_FLAGS="-v"

# Run race detection on specific module
make race-core

# Run specific tests
make test GOTEST_FLAGS="-run TestSpecific"

# Generate coverage
make test GOTEST_FLAGS="-coverprofile=coverage.out"

# Run benchmarks
make test GOTEST_FLAGS="-bench=. -benchmem"
```

`test`, `race` and `coverage` all splice `GOTEST_FLAGS` into their
recipe, so make expands it first and the shell reads it after. Write a
`$` in a pattern as `$$`, and quote a pattern that holds shell syntax,
such as `|` or `(`, or spaces. From an interactive shell, wrap the whole
assignment in single quotes, or that shell expands `$$` to its own
process ID before make sees it:

```bash
make test GOTEST_FLAGS='-run "^TestSpecific$$" -v'
make coverage GOTEST_FLAGS='-run "^$$" -bench "^Benchmark(Foo|Bar)$$" -benchmem'
```

## Code Quality Standards

### Linting Rules (Revive)

Strict code quality enforcement:

- **Function length**: 40 lines maximum.
- **Function results**: 3 maximum.
- **Function arguments**: 5 maximum.
- **Cognitive complexity**: 7 maximum.
- **Cyclomatic complexity**: 10 maximum.

### Additional Quality Tools

- **Field Alignment**: Struct optimisation for memory efficiency
  (see [Field Alignment](#field-alignment) for the safe workflow).
- **Race Detection**: Comprehensive race condition testing with CGO enabled.
- **Spell Checking**: Documentation and code comments.
- **Grammar Checking**: Markdown documentation.
- **Whitespace Normalisation**: Consistent file formatting.

### Field Alignment

`fieldalignment` orders struct fields for minimum padding. Running
`-fix` against the source tree is unsafe — it strips every comment
from every file it touches. Use an isolated probe instead:

1. Copy the structs you want to optimise into `.tmp/fieldalign.go`
   as `package probe`. Comments are expendable in the probe.
2. Run the tool against just the probe file:

   ```bash
   go run golang.org/x/tools/go/analysis/passes/fieldalignment/cmd/fieldalignment@latest -fix .tmp/fieldalign.go
   ```

3. Diff the rewritten probe against your copies to read off the
   suggested field order.
4. Apply the new order to the real source by hand, preserving all
   comments and doc strings.
5. Delete the probe. Run `make tidy`.

Reordering may require updating struct literal initialisations
elsewhere in the tree. CI enforces alignment via `govet.fieldalignment`
in `.golangci.yml`.

## Documentation Standards

Markdown documentation across darvaza.org projects is checked by three
tools, all auto-detected (see
[Optional Tool Detection](#optional-tool-detection)):

- **LanguageTool**: grammar and style. British English configuration in
  `internal/build/languagetool.cfg`. Run via `make check-grammar` —
  not integrated into `make tidy` due to false positives. Custom
  dictionary is auto-generated from CSpell words in
  `.tmp/languagetool-dict.txt`.
- **CSpell**: spell checking for both `.md` and `.go` files. British
  English with project terminology in `internal/build/cspell.json`.
  Runs as part of `make tidy`.
- **markdownlint**: Markdown formatting. Configuration in
  `internal/build/markdownlint.json` — 80-character prose line limit
  (120 inside code blocks), strict formatting rules, selective HTML
  allowlist. Runs automatically as part of `make tidy` when available.

### Common Documentation Issues

1. **Missing articles**: ensure proper use of "a", "an", "the".
   - ❌ "converts value using provided function"
   - ✅ "converts a value using a provided function"
2. **Missing punctuation**: end all list items consistently.
   - ❌ "Comprehensive coverage for generic functions is expected"
   - ✅ "Comprehensive coverage for generic functions is expected."
3. **Compound modifiers**: hyphenate when used as modifiers.
   - ❌ "capture specific stack frame"
   - ✅ "capture-specific stack frame"

### Writing Documentation Guidelines

1. **File structure**:
   - Link to related documentation (e.g. an agent guide should link to
     `README.md`).
   - Include paths to configuration files when mentioning tools.
2. **Formatting consistency**:
   - End all bullet points with periods.
   - Capitalise proper nouns correctly (JavaScript, TypeScript, Markdown).
3. **Clarity and context**:
   - Provide context for AI agents and developers alike.
   - Include "why" explanations, not just "what" descriptions.
4. **Maintenance**:
   - Update documentation when adding new tools or changing workflows.
   - Keep any pre-commit checklist current with project practices.

## Monorepo Features

### Multi-Module Support

The build system handles complex repository structures:

- **Automatic Discovery**: Finds modules at any depth.
- **Dependency Tracking**: Understands module relationships.
- **Isolated Building**: Each module builds independently.
- **Shared Configuration**: Common settings across modules.

### Module Dependencies

The system tracks and respects module dependencies:

- **Replacement Directives**: Handles `replace` statements in `go.mod`.
- **Build Ordering**: Ensures dependencies build first.
- **Conditional Rules**: Only generates rules when modules exist.

### Coverage Aggregation

Monorepo coverage provides:

- **Per-Module Reports**: Individual coverage for each module.
- **Unified Reporting**: Combined coverage across all modules.

## Usage Examples

### Single Project

```bash
# Complete build and test
make all

# Run tests with coverage
make coverage

# Format and lint code
make tidy

# Update dependencies
make up
```

### Monorepo Operations

```bash
# Build specific module
make build-core

# Test all modules
make test

# Lint specific module
make tidy-resolver

# Update all modules
make up
```

### Development Workflow

```bash
# Before committing
make tidy

# Run tests
make test

# Run race detection
make race

# Generate coverage report with clean state
make clean-coverage coverage

# Check grammar (optional)
make check-grammar
```

## Customisation

### Environment Variables

- **`GO`**: Go command (default: `go`).
- **`GOTEST_FLAGS`**: Additional test flags.
- **`GOUP_FLAGS`**: Flags for dependency updates (default: `-v`).
- **`GOVET_FLAGS`**: Additional vet flags (default: `-v`).
- **`JQ`**: JSON processor command.
- **`CODECOV_TOKEN`**: Codecov upload token, read by the Codecov CLI that
  `codecov.sh` runs.

### Tool Overrides

Individual tools can be overridden:

- **`MARKDOWNLINT`**: Markdown linter command.
- **`CSPELL`**: Spell checker command.
- **`LANGUAGETOOL`**: Grammar checker command.
- **`SHELLCHECK`**: Shell linter command.

### Configuration Customisation

Each project can customise:

- **`internal/build/cspell.json`**: Project-specific dictionary.
- **`internal/build/revive.toml`**: Additional linting rules.
  May be paired with per-tier variants (e.g.
  `revive-v1.14.toml`) when rules differ across revive releases;
  `get_version.sh` picks the right one.
- **`internal/build/markdownlint.json`**: Markdown style rules.
- **`internal/build/languagetool.cfg`**: Grammar checking rules.

## Integration Points

### IDE Integration

The build system integrates with development environments:

- **EditorConfig**: Automatic formatting in IDEs.
- **golangci-lint**: VS Code and GoLand integration.
- **Coverage Reports**: IDE coverage display.

### CI/CD Platforms

GitHub Actions workflows provide:

- **Multi-version Testing**: Go 1.25, 1.26 and 1.27.
- **Coverage Reporting**: Automatic Codecov uploads.
- **Dependency Management**: Renovate integration.
- **Branch Protection**: WIP branch exclusion.

### External Services

- **Codecov**: Coverage tracking and PR comments.
- **Renovate**: Automated dependency updates.
- **DeepSource**: Additional static analysis (where configured) — see
  [DeepSource Configuration](#deepsource-configuration).

### DeepSource Configuration

When DeepSource static analysis is configured (`.deepsource.toml`):

- Shell analyser typically set to POSIX sh dialect.
- To ignore specific issues for certain files, use `[[issues]]` blocks
  with `paths` (not `exclude_patterns`).
- Common shell findings:
  - **SH-1091**: "local is undefined in POSIX sh" — usually excluded
    for all `.sh` files.
  - **SH-2013**: "Use while read for reading lines" — disable per-line
    with a ShellCheck directive comment.

## Best Practices

### Pre-commit Checklist

1. Run `make tidy` until it passes. If it fails, fix the reported
   issues and re-run.
2. Verify tests pass with `make test`.
3. Update the project's agent guide and `README.md` if dev workflow,
   behaviour, or API changed.

### Project Setup

1. **Copy shared files** to new projects.
2. **Customise `internal/build/`** configurations as needed.
3. **Set up GitHub workflows** for CI/CD.
4. **Configure Codecov tokens** for coverage reporting.

### Monorepo Management

1. **Keep modules independent** where possible.
2. **Use module replacement** for local dependencies.
3. **Test modules individually** and collectively.
4. **Monitor coverage per module** for better visibility.

## Troubleshooting

### LanguageTool false positives

- Add technical terms to `internal/build/cspell.json`.
- The dictionary auto-regenerates on the next `make check-grammar`.
- For persistent issues, add rules to
  `internal/build/languagetool.cfg`.

### DeepSource shell issues

- Use ShellCheck disable comments for specific lines.
- Update `.deepsource.toml` with issue-specific `paths` configurations.
- DeepSource uses `paths`, not `exclude_patterns`, in `[[issues]]`
  blocks.

### Coverage collection failures

- Ensure `.tmp/index` exists by running `make .tmp/index`.
- Check that all modules have test files.
- Use `GOTEST_FLAGS` to pass additional flags to tests.

### Linting tool not detected

- Tools are auto-detected via `pnpm dlx`.
- If a tool isn't found, it is replaced with `true` (no-op).
- Install missing tools globally with `pnpm install -g <tool>` if
  needed.

### golangci-lint configuration

- Configuration uses v2.8.0+ with the v2 format.
- System uses a pinned version via Makefile `GOLANGCI_LINT_VERSION`.
- Technical linter names are added to `internal/build/cspell.json`.

This build system provides a robust foundation for Go projects of any size,
from single packages to complex monorepos, whilst maintaining consistency and
quality across the darvaza.org ecosystem.
