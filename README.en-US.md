<div align="center">

<img src="docs/brand/vortex-tile.svg" width="120" alt="GoWind Toolkit" />

# GoWind Toolkit｜风行

**An all-in-one toolkit for the Go-Kratos microservice ecosystem: scaffolding · automated code generation · dev aids · ops tools · CLI & visual desktop client**

[![License](https://img.shields.io/badge/License-MIT-blue.svg)](./LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go)](https://go.dev/)
[![Kratos](https://img.shields.io/badge/Kratos-2.x-00ADD8?logo=go&logoColor=white)](https://go-kratos.dev/)
[![Vue](https://img.shields.io/badge/Vue-3.x-4FC08D?logo=vuedotjs)](https://vuejs.org/)
[![Wails](https://img.shields.io/badge/Wails-v2-DF6C75)](https://wails.io/)
[![Last Commit](https://img.shields.io/github/last-commit/tx7do/go-wind-toolkit?style=flat-square)](https://github.com/tx7do/go-wind-toolkit/commits/main)
[![PRs Welcome](https://img.shields.io/badge/PRs-Welcome-brightgreen?style=flat-square)](https://makeapullrequest.com)

**English** | [中文](./README.md) | [日本語](./README.ja-JP.md)

</div>

---

An **all-in-one toolkit** for the Go-Kratos microservice ecosystem, featuring scaffolding, automated code generation, development aids, ops tools, a CLI, and a visual desktop client.

## Project Structure

```
go-wind-toolkit/
├── gowind/            # Module 1: CLI + Shared Libraries
│   ├── cmd/gow/       # CLI entry point (go install .../cmd/gow@latest)
│   ├── pkg/           # Exported libraries (shared by CLI and UI)
│   │   ├── generators/      # Code generation templates & engine
│   │   ├── sqlkratos/       # SQL → Full Kratos service generator
│   │   ├── sqlorm/          # SQL → ORM (ent/gorm) generator
│   │   ├── sqlproto/        # SQL → Protobuf/gRPC/REST converter
│   │   ├── service/         # Service scaffolding generator
│   │   ├── extract/         # Microservice module extractor
│   │   └── configexporter/  # Config exporter (Consul/Etcd/Nacos)
│   └── internal/     # CLI-specific code
├── gowind-uiapp/      # Module 2: Wails Desktop UI
│   ├── main.go
│   ├── frontend/     # Vue.js frontend
│   └── internal/     # UI-specific code
├── protoc-gen-*/      # Independently published protoc plugins (go-http / typescript-http / dart-http / fieldmap / go-redact / wind-errors / common)
├── docs/              # Per-command deep docs (docs/gow-*.md) & brand assets
└── README.md
```

## Feature Overview

| Feature | CLI | Desktop UI |
|---|:---:|:---:|
| Project scaffolding (`gow new`) | ✅ | ✅ |
| Add microservice (`gow add service`) | ✅ | ✅ |
| Database-driven CRUD code generation | ✅ | ✅ |
| Ent / GORM model generation | ✅ | ✅ |
| Protobuf gRPC & REST definition generation | ✅ | ✅ |
| Wire dependency injection generation | ✅ | ✅ |
| Frontend CRUD page generation (`gow frontend`) | ✅ | ✅ |
| Microservice module extraction (`gow extract`) | ✅ | — |
| Config export to Consul / Etcd / Nacos (`gow config`) | ✅ | ✅ |
| Hot-reload service runner (`gow run --watch`) | ✅ | — |
| Reverse: ent schema → DDL (`gow migrate`) | ✅ | — |
| OpenAPI document generation (`gow openapi`) | ✅ | — |
| TS / Dart client SDK generation (`gow client`) | ✅ | — |
| Visual table configuration & service assignment | — | ✅ |
| AI-assisted DDL generation & microservice partitioning | — | ✅ |
| AI code review | — | ✅ |
| Service start/stop management | — | ✅ |
| Dev tools (buf/wire/ent) | — | ✅ |

## Command Docs

In-depth docs per command (usage, behavior details, full flags) — written in Chinese:

| Command | Description |
|:---|:---|
| [`gow new`](./docs/gow-new.md) | Project scaffolding (built-in/external templates, module rewrite) |
| [`gow add service`](./docs/gow-add-service.md) | Add a microservice (grpc/rest/websocket × ent/gorm, hand wiring or wire) |
| [`gow run`](./docs/gow-run.md) | Run services with hot reload (affected-service restart) |
| [`gow generate`](./docs/gow-generate.md) | Database-driven full-chain CRUD generation (DSN/DDL/ent://gorm://, drift guard) |
| [`gow frontend`](./docs/gow-frontend.md) | Frontend CRUD page generation (vue-element / vue-vben / react) |
| [`gow openapi`](./docs/gow-openapi.md) | OpenAPI 3.0 document generation (feeds frontend) |
| [`gow client`](./docs/gow-client.md) | TS / Dart client SDK generation |
| [`gow config`](./docs/gow-config.md) | Config export to Consul / Etcd / Nacos |
| [`gow ent`](./docs/gow-ent.md) | Ent schema management & code generation |
| [`gow wire`](./docs/gow-wire.md) | Wire DI generation (wire-shaped services only) |
| [`gow api`](./docs/gow-api.md) | Protobuf / API code generation |
| [`gow migrate`](./docs/gow-migrate.md) | ent schema → DDL dump & versioned migrations |
| [`gow extract`](./docs/gow-extract.md) | Microservice module extraction (gradual splitting) |
| [`gow doctor`](./docs/gow-doctor.md) | Environment check |
| [`gow version`](./docs/gow-version.md) | Version & build info |

## Desktop Client — gowind-uiapp

A cross-platform desktop application built with [Wails](https://wails.io/) (Go + Vue 3), providing visual all-in-one tooling for Go-Kratos microservice development.

> 👉 New here? Start with the [hands-on tutorial](./gowind-uiapp/docs/tutorial.md) (Chinese): from a single table to a full front- and back-end.

### Backend Code Generation

Complete the full-flow generation from database schema to complete microservice code through a wizard-style interface. Supports four schema import methods: direct database connection (MySQL, PostgreSQL), SQL file, remote URL, and online editor. Assign each table to its microservice, configure proto package strategy (per-table / by-service / custom), select ORM type (Ent / GORM), and generate gRPC or REST service code with one click, automatically running post-processing (`go mod tidy` → `buf generate` → `ent generate` → `wire generate`).

> Supported sources: MySQL / PostgreSQL / SQLite connections, DDL text (SQL file / remote URL / inline editor), and `ent://<dir>` / `gorm://<dir>` Go source directories. SQLite points straight at the database file (`sqlite://<path>.db`; a bare `.db` path also works). Oracle connections cannot be used as a generation source.

### Frontend Code Generation

Automatically generate complete frontend admin page code based on OpenAPI definitions, supporting three popular frontend frameworks:

- **Vue 3 + Element Plus**: API call layer, Vue Query Composable, list page (table + search + pagination), edit drawer, router config, i18n locale files
- **Vue 3 + Vben Admin** (VxeGrid + useVbenDrawer): API call layer, Composable, list page, edit drawer, router config, i18n locales (page + menu)
- **React + Ant Design Pro** (ProTable + DrawerForm): API call layer, React Query Hooks, list page, edit drawer, router config, i18n locale files

### Remote Config Export

One-click export of local configuration files to Consul, Etcd, or Nacos, with support for batch export and service-level selective export.

### AI Assistant

Integrates multiple LLM providers (OpenAI, DeepSeek, Ollama, etc.), supporting DDL generation from natural language requirements, AI-assisted microservice partitioning, and code review to accelerate development decisions.

### Dev Tools

Built-in `buf generate`, `ent generate`, `wire generate`, `go mod tidy`, service start/stop management, and other common development commands — no need to switch terminals.

## Install CLI

```shell
go install github.com/tx7do/go-wind-toolkit/gowind/cmd/gow@latest
```

## Quick Start

### Create a Project

```shell
gow new myproject
cd myproject && go mod tidy
```

Use a custom template (a local directory or any git repo; the replacement mechanism is identical to the built-in template — the template go.mod module path is rewritten to the target module):

```shell
# Local template directory (no clone, good for team-owned scaffolds)
gow new myproject --template ./path/to/template-dir

# Any template repository (equivalent to -r)
gow new myproject --template https://github.com/your-org/your-template.git
```


### Add a Service

```shell
# Add a gRPC service
gow add service admin -s grpc

# Add a REST service
gow add service admin -s rest

# Support both gRPC + REST
gow add service admin -s rest -s grpc

# Specify ORM (gorm / ent)
gow add service admin -d gorm -s grpc

# Preview the service layout without creating anything
gow add service admin -s grpc --dry-run
```

### Run a Service

```shell
# Run directly in the service directory
gow run

# Run a specified service
gow run admin

# Run every service in the module when no name is given
gow run
```

### Hot Reload (--watch)

```shell
# Watch mode: saving a file rebuilds and restarts only the affected services
gow run admin --watch

# Watch every service (output prefixed with service names)
gow run --watch

# Or run inside a service directory
cd app/admin/service && gow run -w
```

How watch mode works:

- Recursively watches the module root (skipping `.git`, `vendor`, `node_modules`, `bin`, hidden dirs); changes to `.go`/`.yaml`/`.yml`/`.json`/`.toml`/`.properties`/`.proto` trigger rebuild & restart, `*_test.go` and hidden files are ignored
- Only **affected services** restart: a change inside one service's directory restarts just that service; module-level shared code restarts all
- Consecutive saves are merged with a 500ms debounce; a **failed rebuild keeps the old process running**, and the next save retries automatically
- Shutdown sends SIGTERM first (killed after a 5s grace period); `.proto` changes only trigger a restart — run `gow api` first to regenerate code

### Check Version

```shell
gow version

# Release builds inject it via ldflags (already wired into the release workflow):
# go build -ldflags "-X main.version=v1.2.3 -X main.commit=abc1234 -X main.date=..."
gow version
# gow version v1.2.3 (commit: abc1234, built: 2026-09-12T08:00:00Z)
```

Binaries installed via `go install` fall back to the module version; local source builds show `dev`.

### Environment Check

```shell
gow doctor
```

Checks whether the external tools gow and the generation pipelines depend on (go / git / protoc / buf / wire / node / the protoc-gen-* plugins) are available, and reports whether the `go install` target is on PATH (the most common reason protoc cannot find plugins). Exits non-zero when a required tool is missing.


### Generate CRUD Code from Database

```shell
# Interactive (prompts for DSN and service name)
gow generate

# Validate the data source, resolve tables and preview the plan (nothing written;
# works with a database DSN or inline DDL text)
# Also generate unit test scaffolds (fake repo, no database needed)
gow generate --dsn "mysql://..." --service user --tests

# Drift guard: regenerate into a temp dir and diff against the working tree
# (non-zero exit on drift — for CI to block hand-edited generated files)
gow generate --dsn "mysql://..." --service user --check
gow generate --dsn "mysql://user:pass@tcp(localhost:3306)/dbname" --service user --dry-run

# Full command line
gow generate --dsn "mysql://user:pass@tcp(localhost:3306)/dbname" --service user

# Specify ORM and tables
gow generate --dsn "mysql://user:pass@tcp(localhost:3306)/dbname" \
  --service user --orm ent --servers grpc --tables users,roles

# Generate proto files only
gow generate --dsn "postgres://user:pass@localhost:5432/dbname" --service admin --proto-only

# Generate REST service (proxying from gRPC service)
gow generate --dsn "mysql://..." --service user-admin \
  --servers rest --source-module user --skip-orm
```

### Frontend CRUD Page Generation (gow frontend)

Generate frontend admin pages from an OpenAPI 3.0 spec. Supports Vue 3 + Element Plus, Vue 3 + Vben Admin and React + Ant Design Pro. Output is identical to the desktop client (same engine, `pkg/frontendgen`):

```shell
# List the services (tags) available in the spec
gow frontend parse --openapi ./api/openapi.yaml

# Preview the generated file list without writing anything
gow frontend gen --openapi http://localhost:8000/q/openapi.yaml   --framework vue-vben --dry-run

# Generate into the frontend project's src directory
gow frontend gen --openapi ./api/openapi.yaml   --framework vue-element --out ./admin-web/src

# Only generate selected services / file types
gow frontend gen --openapi ./api/openapi.yaml --framework react   --out ./admin-web/src --tags RoleService --types composable,page,drawer
```

### OpenAPI Document Generation (gow openapi)

Produce a merged OpenAPI 3.0 document from your proto definitions (google.api.http annotations) via gnostic's protoc-gen-openapi, feeding `gow frontend`:

```shell
# Run at the project root (defaults to ./api); writes api/openapi.yaml
gow openapi

# Pick the api dir and output location (a directory target becomes <out>/openapi.yaml)
gow openapi api --out app/admin/service/cmd/server/assets

# Dependencies: buf and protoc-gen-openapi (check with gow doctor)
go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
```

### Client SDK Generation (gow client)

Generate TS / Dart HTTP clients from your protos using this repo's client plugins, written into the frontend/mobile repos:

```shell
gow client typescript api --out ../admin-web/src/api/generated
gow client dart api --out ../mobile/lib/api
```

### Config Export (gow config)

Export each service's `service/configs` files to a remote config center, same engine as the desktop client:

```shell
gow config services --path ./backend          # list exportable services
gow config export --type consul --endpoint http://localhost:8500   --project demo --path ./backend             # export all services
gow config export --type nacos --endpoint http://nacos:8848   --project demo --group DEFAULT_GROUP --service admin --dry-run
```

### Ent Code Generation

```shell
# Generate Ent for all services
gow ent

# Generate Ent for a specified service
gow ent admin

# Explicit subcommand form (equivalent)
gow ent generate admin

# Add schema(s) to a service and regenerate Ent code automatically
gow ent add admin Role,Permission
```

### Wire Dependency Injection Generation

```shell
# Generate Wire for all services
gow wire

# Generate Wire for a specified service
gow wire admin
```

### Protobuf / API Code Generation

```shell
# Generate Proto & API for all services
gow api
```

### Reverse: Dump ent Schema to DDL (migrate)

```shell
# Dump DDL for every service with an ent schema (mysql dialect by default)
gow migrate

# Pick a service and dialect (mysql / postgres / sqlite)
gow migrate admin --dialect postgres

# Collect all files into one directory (named <service>.<dialect>.sql)
gow migrate --dialect sqlite -o ./dist/sql

# Target a specific database version for dialect-specific syntax
gow migrate admin --dialect mysql --db-version 5.7
```

`gow migrate` renders the ent schema under `app/<service>/service/internal/data/ent`
into a `CREATE TABLE` script (planned offline via ent's `schema.DDL` — **no
database connection needed**), written to `migrations/schema.<dialect>.sql` of
each service by default. Missing ent codegen is filled in automatically (as
`gow ent` does); non-ent (gorm) services are skipped. The output works as an
Atlas baseline migration or for reviewing schema state.

Versioned migrations (built on ent's `NamedDiff`; requires `--url` pointing at
a real database):

```shell
# Atlas-format versioned migration (diffs against the live database)
gow migrate admin --versioned --url "mysql://user:pass@localhost:3306/dbname"

# Pick the migration tool format (atlas / golang-migrate / goose / db-mate / flyway / liquibase)
gow migrate admin --versioned --tool goose --name init_schema   --url "postgres://user:pass@localhost:5432/dbname"
```

The `--versioned` mode produces **incremental** migration files (rather than a
full DDL dump), written to each service's `migrations/` directory; `--name`
names the migration (default `changes`, restricted to `[a-z0-9_-]`).

### Microservice Evolution (Module Extraction)

```shell
# Extract role module from admin service to user service
# Target service is auto-created if it doesn't exist, ORM type auto-detected
gow extract admin user -o role

# Extract multiple entities
gow extract admin user -o role,permission

# Manually specify ORM type
gow extract admin user -o role --orm gorm

# Preview all file actions (copy/modify/delete) without touching anything
gow extract admin user -o role --dry-run

# Keep source files (deleted by default)
gow extract admin user -o role --keep-source

# Skip the deletion confirmation prompt (for scripts/CI)
gow extract admin user -o role --yes
```

Extraction **deletes source files by default**: the full plan (copies, in-place
modifications, deletions) is printed first, and the deletion requires an
interactive confirmation (defaults to no). `--dry-run` previews with zero
changes, `--keep-source` is non-destructive and skips the prompt, `--yes`
skips the prompt for scripts.

## Feature Summary

- One-click creation of standard Kratos projects
- One-click addition of multi-protocol microservices (gRPC + REST)
- Hot-reload service runner (`gow run --watch`)
- Database-driven CRUD code generation (proto, ORM, service, server, wire, config)
- Automatic Ent / GORM model generation
- Reverse: dump ent schema to DDL (`gow migrate`, offline, no database needed)
- Automatic Protobuf & API definition generation
- Automatic Wire dependency injection generation
- Gradual microservice splitting and evolution (module extraction)
- Config export to Consul / Etcd / Nacos
- Desktop UI visual panel (Wails)

## Community & Contributing

- [Contributing Guide](./CONTRIBUTING.md) —— multi-module dev environment, per-module verification, golden-file regressions and commit conventions (Chinese)
- [Security Policy](./SECURITY.md) —— how to report security vulnerabilities privately (Chinese)

---

<div align="center">

**"Swift as the wind."** — Sun Tzu, *The Art of War* (「其疾如风」)

</div>
