# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Development Commands

```bash
# Build the hexya CLI binary
go build -o hexya

# Run all tests (requires PostgreSQL — tests create/drop their own databases)
HEXYA_DB_DRIVER=postgres HEXYA_DB_USER=postgres HEXYA_DB_PASSWORD= HEXYA_DB_PREFIX=hexya_test ./run_tests.sh

# Run a single package's tests
go test -v -race -coverprofile=profile.out -covermode=atomic ./src/models/...

# Run a single test
go test -v -race -run TestMethodName ./src/models/...

# Generate the pool package for a project (MUST be rerun after any model/view change)
hexya generate ./myproject

# Generate pool for testing a single module (use -t flag)
hexya generate -t ./src/tests/testmodule

# Start the server
hexya server ./myproject

# Update database schema after model changes
hexya updatedb ./myproject

# Create a new local module inside a project
hexya module new module_name

# Initialize a distributable module
hexya module init github.com/myuser/my-hexya-module

# Clean generated artifacts before committing
hexya module clean
```

## Architecture

Hexya is an open-source ERP framework written in Go (1.13+). It is **code-generation driven**: models, fields, and methods are declared in Go, then `hexya generate` parses the AST to produce a type-safe "pool" package with generated recordset wrappers. The `hexya generate` command must be rerun after every model, field, or method change.

### Boot Sequence (`cmd/server.go:72-108`)
```
PreInit → DB connect → i18n.BootStrap → models.BootStrap → RunWorkerLoop →
LoadTranslations → LoadInternalResources → views.BootStrap → templates.BootStrap →
actions.BootStrap → reports.BootStrap → controllers.BootStrap → menus.BootStrap →
PostInit → HTTP listen
```

### Core Packages

| Package | Purpose |
|---------|---------|
| `src/models/` | ORM: model registry, fields, type-safe query builder, methods, security (ACL), DB sync, worker loop |
| `src/tools/generate/` | AST parser + code generator — reads model declarations and emits the `pool/` package |
| `src/views/` | XML view definitions (form, tree, kanban, search, calendar, graph) with inheritance |
| `src/server/` | HTTP server (Gin wrapper), module registration, route mounting, static resource loading |
| `src/controllers/` | Web controllers for HTTP endpoints |
| `src/actions/` | Action system (act_window for CRUD views, etc.) |
| `src/menus/` | Application menu hierarchy |
| `src/templates/` | Template rendering via Pongo2 |
| `src/reports/` | Report generation |
| `src/i18n/` | Internationalization (PO files, translations) |

### Key Dependencies
- **HTTP**: `gin-gonic/gin` with sessions, pprof
- **Database**: PostgreSQL via `jmoiron/sqlx` + `lib/pq`
- **CLI**: `spf13/cobra` + `spf13/viper` for configuration
- **Code generation**: `golang.org/x/tools/go/packages` for AST parsing
- **Logging**: `go.uber.org/zap`
- **XML parsing**: `beevik/etree`
- **Templates**: `flosch/pongo2`
- **Decimal**: `cockroachdb/apd/v2`

### Iterative Definition (Core Pattern)

Hexya modules extend definitions from their dependencies rather than replacing them. This applies to models, fields, methods, and views:

- **Models**: Call `h.User().AddFields(...)` in `init()` — even if `User` was already defined in another module. Fields from all modules merge into one model.
- **Methods**: `h.User().Methods().GetEmail().Extend(...)` wraps the original, with `rs.Super().GetEmail(...)` to call the previous implementation.
- **Views**: XML views use `inherit_id` + XPath-like `position="after|before|inside|replace|attributes"` to insert or modify elements.

### Module Structure

A Hexya module is a Go package that:
1. Declares `const MODULE_NAME = "module_name"`
2. Has an `init()` that calls `server.RegisterModule(...)`
3. Has standard subdirectories: `static/`, `data/`, `demo/`, `resources/`, `i18n/`

The `hexya generate` command discovers modules by scanning for packages with a `MODULE_NAME` constant, then symlinks their resource directories into the project's `res/` tree.

### Code Generation Output (`pool/`)

After `hexya generate`, the project gets a `pool/` directory with:
- `model/` — generated recordset types per model (fields as getters/setters, methods as funcs)
- `query/` — type-safe query builder per model (`q.User().Name().Contains("John")`)
- `interfaces/` — Go interfaces for each model's recordset

### Configuration

Uses Viper with env var prefix `HEXYA_` (e.g., `HEXYA_DB_USER`). Config files are searched at `/etc/hexya/`, `$HOME/.hexya/`, and the current directory. Key settings: DB connection params, log level, server interface/port, modules list, debug mode, demo data.

### Test Infrastructure

Tests require a running PostgreSQL instance. Each test package uses `TestMain` to create a dedicated test database (`<prefix>_<suite>_tests`), run all tests, then drop it. Set `HEXYA_KEEP_DB=true` to preserve test databases for debugging. Models tests are numbered (`t00_`, `t01_`, ...) to control execution order within the `models` package.
