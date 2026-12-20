# Environment OS — Build and verification status

**Current status:** Integrated V1 implementation locally verified with limitations. Not yet release-certified.

This document distinguishes implemented functionality from verified behaviour. A feature being present in source is not proof that it is production-ready.

## Implemented in this source tree

- One local Go engine and shared SQLite store used by the CLI, desktop bridge, HTTP API and MCP server.
- Project registration, lifecycle, file scanning, ignore rules, sensitive-path exclusion, content redaction, file hashing, incremental updates and filesystem watching.
- Symbol extraction, conservative import/dependency relationships and persistent term-based search.
- Engineering memories with provenance, confidence, trust labels and source references.
- Context compilation with source evidence, revision metadata and bounded results.
- MCP stdio tools and loopback-only, read-only HTTP endpoints.
- Opt-in, read-oriented adapters for GitHub metadata, PostgreSQL inspection, Docker status and Supabase CLI status.
- Git change-impact heuristics, timeline events and bounded historical replay.
- Wails desktop shell and Windows/macOS/Linux build workflows.
- GitHub Actions CI/release workflows and checksum-verifying CLI installers.

## Local verification snapshot

The following results were recorded on December 21, 2026. Full evidence is in [artifacts/ENVIRONMENT-OS-VERIFICATION.md](artifacts/ENVIRONMENT-OS-VERIFICATION.md).

| Result | Count |
|---|---:|
| Passed | 46 |
| Failed | 0 |
| Warnings | 1 |
| Skipped or not configured | 6 |

### Verified

- Go module integrity: `go mod verify` passed.
- Complete Go test suite: `go test ./...` passed across all packages.
- Static analysis: `go vet ./...` completed without findings.
- Windows CLI: built successfully and reported version `1.0.0`.
- CLI cross-compilation: Windows amd64, Linux amd64, Linux arm64, macOS amd64 and macOS arm64.
- Desktop Go entry point compiled successfully.
- Desktop frontend assets passed validation.
- PowerShell installer syntax passed.
- Self-indexing: Environment OS registered and indexed 51 files, 227 symbols and 25 relationships.
- Project intelligence: source search, symbol extraction, incremental indexing, dependency resolution and stale-index withholding passed the recorded checks.
- Filesystem watcher: detected a new source file and made it searchable without a manual scan.
- Engineering memory: provenance-labelled memory persisted across CLI processes and appeared in relevant context.
- Change intelligence: detected modified Git paths without changing the worktree.
- Timeline and replay: reconstructed historical source evidence at a captured Git revision.
- Security regression checks: sensitive paths and synthetic credentials were handled as expected.
- GitHub read-only integration: repository metadata retrieval passed.
- MCP protocol: initialization, tool discovery and tool invocation passed; 9 tools were advertised.
- Local HTTP API: loopback health, project registry and dashboard checks passed.

### Local performance observations

| Measurement | Observation |
|---|---:|
| Full self-indexing duration | 571.2 ms |
| Warm CLI search median, including process startup | 42.3 ms |
| Approximate compiled context size | 7,341 tokens |

These are observations from one local repository and machine, not independent benchmarks or comparisons with competing products. Context size was the one recorded warning and deserves further optimisation and measurement.

## Not yet verified or not available

Six checks were skipped or not configured in the local verification run:

1. POSIX installer syntax validation: no usable Linux distribution or `/bin/bash` was available through WSL.
2. Live Docker integration: Docker Engine was unavailable.
3. Live PostgreSQL integration: `ENVOS_POSTGRES_DSN` was not configured.
4. Live Supabase integration: Supabase CLI was not available on `PATH`.
5. Native Windows Wails packaging: Wails CLI was not installed.
6. Native macOS and Linux desktop packaging: these require their respective native build environments or successful CI runners.

Additional release-level verification remains necessary:

- Confirm the complete GitHub Actions matrix and release workflow succeed.
- Build and launch the desktop application on supported native operating systems.
- Exercise optional integrations using controlled test environments and read-only credentials.
- Validate installation and upgrade behaviour using actual release archives.
- Measure indexing, search latency, memory use and context quality on repositories of different sizes.
- Perform an independent security review and resolve high-severity findings.

## Release gate

Environment OS should not be described as production-certified until:

1. All required CI jobs pass on supported operating systems.
2. Native desktop builds and launch tests succeed.
3. All seven product areas pass reproducible end-to-end acceptance tests.
4. Sensitive data handling, local database recovery and index reconciliation have been tested under failure conditions.
5. Benchmarks are reproducible and include repository size, latency and resource consumption.
6. Documentation, installers, checksums and release assets are validated together.

Versioned releases should be published only after the verification workflow passes.

This status describes a locally verified integrated source build. It is not a production certification, independent security audit or comparative performance assessment.
