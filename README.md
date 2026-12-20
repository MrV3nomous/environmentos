# Environment OS

**A persistent intelligence environment for software projects.**

Environment OS is a local-first project intelligence system. It maintains a continuously refreshed model of a repository and exposes that model through a cross-platform CLI, a desktop application, a local read-only HTTP API, and an MCP server for compatible AI agents.

The integrated initial build brings seven capabilities into one product:

1. **Project OS** — project registration, lifecycle, indexing, change monitoring and persistent state.
2. **Structural code intelligence** — file inventory, language-aware symbol extraction, import relationships and project search.
3. **Engineering memory** — decisions, constraints, lessons and unresolved questions with provenance and confidence.
4. **AI environment** — MCP tools and cross-session context compilation.
5. **Developer infrastructure** — read-only GitHub, PostgreSQL, Docker and Supabase inspection adapters.
6. **Change intelligence** — Git change impact, likely dependants, relevant tests and review findings.
7. **Timeline and replay** — recorded project events and reconstruction of captured context at a Git revision.

The project repository is the source of truth. Environment OS stores a local, rebuildable index and separately records durable engineering knowledge. Every inferred relationship is labelled as inferred; it is never silently promoted to a verified fact.

## Important release status

This repository is the first integrated implementation, not a claim of production certification. Language analysis currently uses a Go AST plus conservative declaration/import heuristics for other languages. Infrastructure adapters are read-only. Replay reconstructs recorded repository context and Git state; it does not restore external production systems. Review `docs/SECURITY.md`, `docs/ARCHITECTURE.md` and `docs/ACCEPTANCE.md` before using it on sensitive or production repositories.

## Requirements

- Go 1.23 or newer
- Git available on `PATH`
- For desktop development: Go plus the platform prerequisites documented by [Wails](https://wails.io/docs/gettingstarted/installation)
- Optional: Docker CLI, Supabase CLI, PostgreSQL connection string, GitHub token

## Build the CLI

```bash
go build -o bin/environment-os ./cmd/environment-os
```

Windows PowerShell:

```powershell
go build -o .\bin\environment-os.exe .\cmd\environment-os
```

## First use

```bash
environment-os init
# or register an existing repository
environment-os add /path/to/repository
environment-os scan
environment-os status
environment-os search "authorization policy"
environment-os context "Add an organisation-level permission"
```

`init` registers the current directory. Project metadata and the local database are stored under the OS user configuration directory; repository source files are not copied to a server or uploaded.

## Run the local engine

```bash
environment-os serve
```

The read-only HTTP API binds to `127.0.0.1` only. It is intended for local tooling, not public exposure.

## Connect an AI agent with MCP

```bash
environment-os mcp
```

Configure your MCP-compatible agent to launch the executable with the `mcp` argument. Example configuration:

```json
{
  "mcpServers": {
    "environment-os": {
      "command": "environment-os",
      "args": ["mcp"]
    }
  }
}
```

The MCP server exposes tools for status, search, context compilation, engineering memory, change impact, timeline and integration checks. It uses stdio and does not open a network listener.

## Desktop application

The desktop shell is a Wails v2 application. Install Wails and the platform prerequisites, then:

```bash
cd cmd/environment-os-desktop
wails dev
wails build
```

For Linux distributions using WebKit2GTK 4.1 (including current Ubuntu releases), build with `wails build -tags webkit2_41`. Windows requires the WebView2 runtime; macOS requires Xcode command-line tools. See the [Wails v2 installation guide](https://v2.wails.io/docs/gettingstarted/installation/) for exact platform requirements.

**No downloadable desktop release has been published yet.** Once a version tag passes the release verification workflow, its GitHub Release will provide desktop archives for Windows x64, macOS Intel/Apple Silicon and Linux x64. Extract the matching archive and launch the included application. Linux systems need GTK3 and WebKit2GTK 4.1 runtime libraries. The current workflow does not sign binaries; Windows SmartScreen or macOS Gatekeeper may display an unverified-developer warning. The desktop app and CLI use the same local engine and database.

The desktop agent page generates MCP configuration for the `environment-os` CLI. Install the CLI as well and ensure it is on `PATH` before connecting an AI agent.

## Repository and releases

GitHub is the canonical source and intended release distribution point. Environment OS does not require a separate product website or hosted account. The GitHub Actions release workflow is configured to publish versioned releases from Git tags only after a separate verification job passes. Published releases will include release notes, checksums, CLI archives and desktop builds.

After the first GitHub Release is published, install the latest CLI with:

- Windows PowerShell: `./scripts/install.ps1`
- macOS/Linux: `bash scripts/install.sh`

The installers verify downloaded archives against `SHA256SUMS.txt`. They will become usable once the first matching GitHub Release assets have been published.

## Build status

This is the integrated initial source build, not a production-certified release. See [BUILD_STATUS.md](BUILD_STATUS.md) for exactly what was verified, what remains unverified, and the release gates.

## Development

```bash
go test ./...
go vet ./...
gofmt -w .
```

See:
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md)
- [`docs/SECURITY.md`](docs/SECURITY.md)
- [`docs/INTEGRATIONS.md`](docs/INTEGRATIONS.md)
- [`docs/ACCEPTANCE.md`](docs/ACCEPTANCE.md)
- [`docs/ROADMAP.md`](docs/ROADMAP.md)
