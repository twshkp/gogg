# CLAUDE.md - AI Assistant Guide for Gogg

This document provides comprehensive guidance for AI assistants working with the Gogg codebase. It covers the project structure, development workflows, architectural patterns, and key conventions.

---

## Table of Contents

1. [Project Overview](#project-overview)
2. [Codebase Structure](#codebase-structure)
3. [Architecture & Design Patterns](#architecture--design-patterns)
4. [Development Setup](#development-setup)
5. [Build & Test Workflow](#build--test-workflow)
6. [Code Conventions](#code-conventions)
7. [Testing Guidelines](#testing-guidelines)
8. [Common Tasks](#common-tasks)
9. [Key Files Reference](#key-files-reference)
10. [Dependencies & Technologies](#dependencies--technologies)
11. [Configuration & Environment](#configuration--environment)
12. [Git Workflow](#git-workflow)
13. [Tips for AI Assistants](#tips-for-ai-assistants)

---

## Project Overview

**Gogg** is a minimalistic tool for downloading game files from GOG.com, written in Go. It provides both a CLI (using Cobra) and GUI (using Fyne) interface.

**Key Features:**
- OAuth2 authentication via browser automation (chromedp)
- Multi-threaded downloads with resume capability
- Game catalogue management (search, refresh, export)
- File verification (hash calculation)
- Storage size estimation
- Cross-platform support (Windows, macOS, Linux; AMD64, ARM64)

**Entry Point:** `/home/user/gogg/main.go`

---

## Codebase Structure

```
gogg/
├── main.go                 # Application entry point
├── Makefile               # Build automation
├── Dockerfile             # Container image definition
├── go.mod/go.sum          # Go module dependencies
│
├── auth/                  # Authentication & token management
│   ├── interfaces.go      # Contracts: TokenStorer, TokenRefresher
│   └── services.go        # Token refresh orchestration
│
├── client/                # GOG API integration
│   ├── login.go           # Browser-based OAuth2 authentication
│   ├── games.go           # Game metadata & owned games
│   ├── download.go        # Multi-threaded file downloads
│   ├── catalogue.go       # Catalogue refresh coordination
│   ├── data.go            # Data structures (Game, DLC, Extra)
│   └── rate_limiter.go    # Global download rate limiting
│
├── cmd/                   # CLI commands (Cobra)
│   ├── cli.go             # Root command & dependency wiring
│   ├── catalogue.go       # Catalogue commands (list, search, refresh, export)
│   ├── download.go        # Download orchestration
│   ├── login.go           # Login command
│   ├── file.go            # File operations (hash, size)
│   ├── gui.go             # GUI launcher
│   └── version.go         # Version information
│
├── db/                    # Data persistence (GORM + SQLite)
│   ├── db.go              # Database initialization
│   ├── game.go            # Game model & legacy CRUD
│   ├── token.go           # OAuth token model
│   └── repository.go      # Repository pattern implementations
│
├── gui/                   # Graphical interface (Fyne)
│   ├── window.go          # Main window setup
│   ├── library.go         # Game library browser
│   ├── download.go        # Download UI components
│   ├── manager.go         # Download queue management
│   ├── file.go            # File operations UI
│   ├── settings.go        # Settings panel
│   └── theme.go           # Custom theming
│
├── pkg/                   # Shared utilities
│   ├── clierr/            # Structured CLI error types
│   ├── pool/              # Generic worker pool
│   ├── validation/        # Input validation
│   ├── hasher/            # File hashing utilities
│   └── operations/        # Hashing & storage operations
│
├── .github/workflows/     # CI/CD pipelines
│   ├── tests.yml          # Test automation
│   ├── lints.yml          # Linting checks
│   └── release.yml        # Multi-platform builds & releases
│
└── docs/                  # Documentation & examples
    ├── README.md          # User documentation
    └── examples/          # Usage scripts
```

---

## Architecture & Design Patterns

### Layered Architecture

```
┌─────────────────────────────────────┐
│    CLI/GUI Layer (cmd, gui)         │
├─────────────────────────────────────┤
│    Service Layer (client, auth)     │
├─────────────────────────────────────┤
│    Data Layer (db)                  │
└─────────────────────────────────────┘
```

### Key Patterns

1. **Repository Pattern**
   - Interfaces: `GameRepository`, `TokenRepository`
   - Implementations: `gormGameRepo`, `gormTokenRepo`
   - Context-aware for cancellation support
   - Example: `db/repository.go`

2. **Dependency Injection**
   - Services receive dependencies via constructors
   - Example: `auth.NewService(storer TokenStorer, refresher TokenRefresher)`

3. **Interface Segregation**
   - Small, focused interfaces (e.g., `TokenStorer`, `TokenRefresher`)
   - Optional context support via `TokenRefresherWithCtx`

4. **Worker Pool Pattern**
   - Generic pool implementation in `pkg/pool`
   - Used for concurrent downloads and catalogue refreshes
   - Example: `pkg/pool/pool.go`

5. **Command Pattern**
   - CLI commands implemented using Cobra
   - Each command is self-contained in `cmd/`

### Data Flow Examples

**Authentication Flow:**
```
User → cmd/login.go → client.Login() → chromedp automation
→ OAuth code exchange → Token storage in DB
```

**Download Flow:**
```
User → cmd/download.go → auth.RefreshToken() → client.DownloadGameFiles()
→ worker pool → HTTP downloads with progress → local filesystem
```

**Catalogue Refresh:**
```
User → cmd/catalogue.go → client.RefreshCatalogue()
→ fetch owned game IDs → worker pool fetches details → db.GameRepository
```

---

## Development Setup

### Prerequisites

**Required:**
- Go 1.24+ (see `go.mod`)
- GNU Make
- Git

**For GUI builds:**
- pkg-config
- glfw3
- OpenGL libraries

**For OAuth login:**
- Chrome, Chromium, or Edge browser (for chromedp)

### Initial Setup

```bash
# Clone repository
git clone https://github.com/habedi/gogg.git
cd gogg

# Install development dependencies
make install-deps

# Setup Git hooks (pre-commit)
make setup-hooks

# Build the application
make build

# Run tests
make test
```

### Database Location

Priority order:
1. `$GOGG_HOME/games.db`
2. `$XDG_DATA_HOME/gogg/games.db`
3. `~/.gogg/games.db`

---

## Build & Test Workflow

### Makefile Targets

**Development:**
- `make build` - Build for current platform with GUI (desktop,gl tags)
- `make build-macos` - Build for macOS ARM64 with proper CGO flags
- `make run` - Build and run the binary
- `make clean` - Remove artifacts and temporary files

**Testing:**
- `make test` - Run tests with coverage and race detection
- `make showcov` - Display test coverage report
- `make test-integration` - Run integration tests (requires `integration` build tag)

**Code Quality:**
- `make format` - Format code with `go fmt`
- `make lint` - Run go vet, staticcheck, golangci-lint
- `make vet` - Run go vet only
- `make staticcheck` - Run staticcheck only

**Release:**
- `make release` - Build optimized release binary (with `-ldflags="-s -w" -trimpath`)
- `make release-headless` - Build CLI-only (no GUI, uses `headless` tag)
- `make release-macos` - Build for macOS ARM64

**Dependencies:**
- `make install-deps` - Install development dependencies
- `make setup-hooks` - Install Git pre-commit hooks

**Help:**
- `make help` - Show all available targets

### Build Tags

**GUI builds:**
```bash
go build -tags desktop,gl -o bin/gogg main.go
```

**Headless (CLI-only) builds:**
```bash
go build -tags headless -o bin/gogg main.go
```

**Integration tests:**
```bash
go test -tags integration ./...
```

### CI/CD Pipelines

**Tests** (`.github/workflows/tests.yml`):
- Matrix testing across Go 1.21-1.25
- Runs on: push to main, PRs, tags
- Uploads coverage to Codecov

**Lints** (`.github/workflows/lints.yml`):
- Runs golangci-lint on PRs and tags

**Release** (`.github/workflows/release.yml`):
- Multi-platform builds:
  - Windows AMD64 (MSYS2/MinGW)
  - Windows ARM64
  - Linux AMD64, ARM64
  - macOS ARM64
- Docker image build and push to GHCR
- GitHub release creation with artifacts

---

## Code Conventions

### Package Organization

- **Top-level packages** are features (`auth`, `client`, `db`, `gui`)
- **`pkg/`** contains reusable utilities
- **`cmd/`** contains CLI commands (one file per command group)

### File Naming

- `<feature>.go` - Main implementation
- `<feature>_test.go` - Unit tests
- `<feature>_integration_test.go` - Integration tests
- `interfaces.go` - Interface definitions
- `<feature>_property_test.go` - Property-based tests
- `<feature>_fuzz_test.go` - Fuzz tests

### Naming Conventions

**Functions:**
- Exported: `PascalCase` (e.g., `RefreshToken`, `DownloadGameFiles`)
- Unexported: `camelCase` (e.g., `createRequest`, `sendRequest`)

**Interfaces:**
- Behavior-based names ending in `-er` (e.g., `TokenStorer`, `TokenRefresher`)
- Repository suffix for data access (e.g., `GameRepository`)

**Constants:**
- `PascalCase` for exported (e.g., `MinThreads`, `MaxThreads`)
- Package-level vars use `PascalCase` for exported globals

**Error Variables:**
```go
var (
    ErrInvalidToken = errors.New("invalid token")
    ErrNotFound     = errors.New("not found")
)
```

### Error Handling

**Error Wrapping:**
```go
if err != nil {
    return fmt.Errorf("failed to download game: %w", err)
}
```

**CLI Error Handling:**
```go
e := clierr.New(clierr.Validation, "user message", err)
cmd.PrintErrln(e.Message)
setLastCliErr(e)
log.Error().Err(err).Msg("detailed log message")
```

**Exit Codes** (defined in `pkg/clierr/clierr.go`):
- `2` - Validation error
- `3` - Not found
- `4` - Download error
- `1` - Internal error

**Context Cancellation:**
```go
select {
case <-ctx.Done():
    return ctx.Err()
default:
    // continue
}
```

### Logging

**Library:** `github.com/rs/zerolog`

**Usage:**
```go
log.Info().Msg("operation started")
log.Error().Err(err).Msg("operation failed")
log.Debug().Str("key", "value").Msg("debug info")
```

**Level Control:**
- Environment variable: `DEBUG_GOGG=true` enables debug logging
- Default: Logging disabled unless `DEBUG_GOGG=true`

---

## Testing Guidelines

### Test Structure

**Total test files:** 45

**Test Types:**
- Unit tests: `*_test.go`
- Integration tests: `*_integration_test.go` (requires `-tags integration`)
- Property-based tests: `*_property_test.go`
- Fuzz tests: `*_fuzz_test.go`
- Edge case tests: `*_edge_test.go`

### Testing Framework

**Primary:** `github.com/stretchr/testify`
```go
import (
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)
```

### Test Naming Convention

```go
Test<FunctionName>_<Scenario>

// Examples:
func TestPutInGame_InsertsNewGame(t *testing.T) { ... }
func TestFetchGameData_ReturnsErrorOnInvalidToken(t *testing.T) { ... }
```

### Test Helpers

**Setup Pattern:**
```go
func setupTestDB(t *testing.T) *gorm.DB {
    db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
    require.NoError(t, err)
    require.NoError(t, db.AutoMigrate(&Game{}, &Token{}))
    return db
}
```

**HTTP Mocking:**
```go
server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    w.Write([]byte(`{"title": "Test Game"}`))
}))
defer server.Close()
```

### Running Tests

```bash
# All tests
make test

# With coverage
go test -v ./... --cover --coverprofile=coverage.txt

# Specific package
go test -v ./client

# Integration tests
go test -tags integration -v ./...

# With race detection
go test -race -v ./...
```

---

## Common Tasks

### Adding a New CLI Command

1. Create command file in `cmd/`:
```go
// cmd/mycommand.go
package cmd

import "github.com/spf13/cobra"

var myCmd = &cobra.Command{
    Use:   "mycommand",
    Short: "Description",
    RunE: func(cmd *cobra.Command, args []string) error {
        // Implementation
        return nil
    },
}

func init() {
    rootCmd.AddCommand(myCmd)
    // Add flags
    myCmd.Flags().StringP("option", "o", "default", "help text")
}
```

2. Add tests in `cmd/mycommand_test.go`
3. Update documentation

### Adding a New Repository Method

1. Update interface in `db/repository.go`:
```go
type GameRepository interface {
    // ... existing methods
    MyNewMethod(ctx context.Context, param string) (*Game, error)
}
```

2. Implement in the same file:
```go
func (r *gormGameRepo) MyNewMethod(ctx context.Context, param string) (*Game, error) {
    var game Game
    err := r.db.WithContext(ctx).Where("field = ?", param).First(&game).Error
    return &game, err
}
```

3. Add tests in `db/repository_test.go`

### Adding a New Client Method

1. Define function in `client/`:
```go
// client/myfeature.go
func (c *Client) MyFeature(ctx context.Context, param string) error {
    // Refresh token
    if err := c.RefreshToken(ctx); err != nil {
        return fmt.Errorf("failed to refresh token: %w", err)
    }

    // Make API call
    // ...

    return nil
}
```

2. Add tests with HTTP mocking
3. Update CLI command to use new method

### Modifying Database Schema

1. Update model in `db/`:
```go
type Game struct {
    ID        uint      `gorm:"primaryKey"`
    NewField  string    `gorm:"column:new_field"`
    // ...
}
```

2. GORM will auto-migrate on next run
3. Add migration test

### Adding GUI Components

1. Create widget in `gui/`:
```go
// gui/mywidget.go
func NewMyWidget() fyne.CanvasObject {
    container := container.NewVBox(
        widget.NewLabel("My Widget"),
    )
    return container
}
```

2. Add to main window in `gui/window.go`
3. Update theme if needed in `gui/theme.go`

---

## Key Files Reference

### Critical Files

| File | Purpose | When to Modify |
|------|---------|----------------|
| `main.go` | Application entry point | Rarely; only for initialization changes |
| `cmd/cli.go` | Root command & DI wiring | Adding global flags or new commands |
| `client/data.go` | GOG API data structures | When API changes |
| `db/repository.go` | Database access layer | Adding new data operations |
| `Makefile` | Build automation | Adding new build targets |
| `go.mod` | Dependency management | Adding/updating dependencies |

### Configuration Files

| File | Purpose |
|------|---------|
| `.golangci.yml` | Linter configuration |
| `.pre-commit-config.yaml` | Git pre-commit hooks |
| `.editorconfig` | Editor formatting settings |
| `codecov.yml` | Code coverage settings |
| `.dockerignore` | Docker build exclusions |

### Documentation Files

| File | Purpose |
|------|---------|
| `README.md` | User-facing documentation |
| `CONTRIBUTING.md` | Contributor guidelines |
| `CODE_OF_CONDUCT.md` | Code of conduct |
| `LICENSE` | MIT license |
| `CLAUDE.md` | This file (AI assistant guide) |

---

## Dependencies & Technologies

### Core Dependencies

**Go Version:** 1.24.0 (toolchain 1.24.6)

**Major Frameworks:**
```go
fyne.io/fyne/v2 v2.7.1              // GUI framework
github.com/spf13/cobra v1.10.1       // CLI framework
gorm.io/gorm v1.31.1                 // ORM
gorm.io/driver/sqlite v1.6.0         // SQLite driver
```

**Authentication & HTTP:**
```go
github.com/chromedp/chromedp v0.14.2 // Browser automation for OAuth
```

**Utilities:**
```go
github.com/rs/zerolog v1.34.0                // Structured logging
github.com/schollz/progressbar/v3 v3.18.0   // CLI progress bars
github.com/olekukonko/tablewriter v0.0.5    // Table formatting
github.com/faiface/beep v1.1.0              // Audio playback
```

**Testing:**
```go
github.com/stretchr/testify v1.11.1 // Testing assertions
```

### Technology Stack

- **Language:** Go 1.24+
- **GUI:** Fyne (OpenGL/GLFW)
- **CLI:** Cobra + Viper
- **Database:** SQLite (GORM ORM)
- **Authentication:** OAuth2 (chromedp for browser automation)
- **Logging:** zerolog
- **Testing:** testify, httptest
- **Linting:** golangci-lint, staticcheck, go vet
- **CI/CD:** GitHub Actions

---

## Configuration & Environment

### Environment Variables

| Variable | Purpose | Default |
|----------|---------|---------|
| `DEBUG_GOGG` | Enable debug logging | `false` |
| `GOGG_HOME` | Override data directory | `~/.gogg` or `$XDG_DATA_HOME/gogg` |
| `GOGG_EMBED_BASE` | Override GOG API base URL | `https://embed.gog.com` |
| `GOGG_BINARY` | Custom binary name (Makefile) | `gogg` |

### Command-Line Flags

**Global Flags:**
- `--timeout / -T` - Command execution timeout

**Download Command:**
```bash
--lang / -l          # Language (en, fr, de, etc.)
--platform / -p      # Platform (windows, mac, linux, all)
--extras / -e        # Include extras (default: true)
--dlcs / -d          # Include DLCs (default: true)
--resume / -r        # Resume downloads (default: true)
--threads / -t       # Worker threads (1-20, default: 5)
--flatten / -f       # Flatten directory structure
--skip-patches       # Skip patch files
--keep-latest        # Remove old versions
--romm               # Use RomM folder layout
```

**Catalogue Commands:**
```bash
refresh --threads / -t   # Refresh workers (1-20, default: 10)
export --format / -f     # Export format (csv, json)
search --id / -i         # Search by ID
info --updates           # Show version table
```

**File Commands:**
```bash
hash --algo          # Hash algorithm (md5, sha1, sha256, sha512)
hash --recursive     # Recursive hashing
hash --workers       # Number of workers
size --platform      # Platform filter
size --lang          # Language filter
size --unit          # Display unit (B, KB, MB, GB, TB)
```

### Configuration Files

**Database:** `$GOGG_HOME/games.db` (SQLite)
- Tables: `games`, `tokens`
- Auto-migrated by GORM

**GUI Preferences:** Fyne app storage
- Download settings
- Window state
- Theme preferences

**Download History:** `download_history.json` (Fyne app storage)

---

## Git Workflow

### Branch Strategy

- `main` - Stable production branch
- Feature branches: `feature/<name>` or `claude/<session-id>`
- Hotfix branches: `hotfix/<name>`

### Commit Messages

Follow conventional commits:
```
feat: add support for multi-language downloads
fix: resolve token refresh race condition
docs: update installation instructions
test: add integration tests for catalogue refresh
refactor: simplify download error handling
```

### Pre-commit Hooks

Configured via `.pre-commit-config.yaml`:
- Go formatting check
- Go linting
- YAML validation
- Trailing whitespace removal

Setup: `make setup-hooks`

### Pull Request Process

1. Ensure all tests pass: `make test`
2. Run linters: `make lint`
3. Format code: `make format`
4. Write clear PR description
5. Link related issues

---

## Tips for AI Assistants

### Before Making Changes

1. **Read First:** Always read files before modifying them
2. **Understand Context:** Use the Explore agent for complex codebase questions
3. **Check Tests:** Look for existing tests to understand expected behavior
4. **Review Interfaces:** Check interface definitions before implementing

### Code Modification Guidelines

1. **Preserve Patterns:** Follow existing architectural patterns (repository, DI, etc.)
2. **Error Handling:** Always wrap errors with context: `fmt.Errorf("context: %w", err)`
3. **Context Propagation:** Pass `context.Context` for long-running operations
4. **Logging:** Use zerolog for logging, respect `DEBUG_GOGG` setting
5. **CLI Errors:** Use `clierr` package for CLI error handling

### Testing Best Practices

1. **Write Tests First:** Add tests for new functionality
2. **Use Testify:** Prefer `assert` and `require` from testify
3. **Mock HTTP:** Use `httptest.NewServer` for API testing
4. **In-Memory DB:** Use SQLite `:memory:` for database tests
5. **Test Helpers:** Create setup helpers to reduce duplication

### Common Pitfalls to Avoid

1. **Don't Skip Context:** All API calls should accept `context.Context`
2. **Don't Ignore Errors:** Always handle or propagate errors
3. **Don't Break Interfaces:** Adding methods to interfaces is a breaking change
4. **Don't Hardcode Paths:** Use proper path resolution (`GOGG_HOME`, `XDG_DATA_HOME`)
5. **Don't Skip Validation:** Validate user input using `pkg/validation`

### When to Use Which Tool

- **Simple file changes:** Read → Edit → Test
- **New features:** Explore → Plan → Implement → Test
- **Bug fixes:** Search → Read → Understand → Fix → Test
- **Refactoring:** Read extensively → Identify pattern → Refactor → Test

### File Operation Preferences

- **Reading files:** Use `Read` tool, not `cat`
- **Searching code:** Use `Grep` tool, not `grep` command
- **Finding files:** Use `Glob` tool, not `find` command
- **Editing files:** Use `Edit` tool, not `sed`/`awk`
- **Writing files:** Use `Write` tool, not `echo >`

### Build Tag Awareness

When working with GUI code:
- GUI files use `//go:build desktop || !headless`
- Headless files use `//go:build headless`
- Always test both builds if modifying shared code

### Database Migrations

- GORM auto-migrates schemas on startup
- Adding fields is safe (auto-migrated)
- Removing fields requires manual migration
- Test schema changes with in-memory database first

### Multi-Platform Considerations

- Use `filepath.Join()` for path construction
- Test path sanitization for Windows/Mac/Linux
- Consider ARM64 and AMD64 architectures
- Check CGO requirements for GUI builds

---

## Quick Reference Commands

```bash
# Development
make build                    # Build with GUI
make build-macos              # Build for macOS ARM64
make test                     # Run tests with coverage
make lint                     # Run all linters
make format                   # Format code
make clean                    # Clean artifacts

# Running
./bin/gogg login              # Authenticate with GOG
./bin/gogg catalogue refresh  # Refresh game catalogue
./bin/gogg download <id> <dir> --platform=windows --lang=en
./bin/gogg gui                # Launch GUI

# Testing
make test                     # All tests
go test -v ./client           # Specific package
go test -tags integration     # Integration tests
make showcov                  # Coverage report

# Debugging
DEBUG_GOGG=true ./bin/gogg <command>  # Enable debug logging
go test -v -run TestName      # Run specific test
```

---

## Additional Resources

- **User Documentation:** `docs/README.md`
- **Contributing Guide:** `CONTRIBUTING.md`
- **Code of Conduct:** `CODE_OF_CONDUCT.md`
- **GOG API Docs:** https://gogapidocs.readthedocs.io/
- **Fyne Documentation:** https://developer.fyne.io/
- **Cobra Documentation:** https://cobra.dev/

---

**Last Updated:** 2025-12-01
**Go Version:** 1.24.0
**Repository:** https://github.com/habedi/gogg
