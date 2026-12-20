# Environment OS — Build and verification status

**Build status:** Integrated initial source build assembled; not yet release-certified.

This document intentionally separates implementation from verification. A feature being present in source is not proof that it is production-ready.

## Implemented in this source tree

- One local Go engine and shared SQLite store used by CLI, desktop bridge, HTTP API and MCP server.
- Project registration, lifecycle, file scanning, ignore rules, secret-path exclusion, content redaction, file hashing, incremental updates and filesystem watching.
- Symbol extraction, conservative import/dependency relationships and persistent term-based search.
- Engineering memories with provenance, confidence, trust labels and source references.
- Context compilation with source evidence, revision metadata and bounded results.
- MCP stdio tools and loopback-only, read-only HTTP endpoints.
- Opt-in, read-oriented adapters for GitHub metadata, PostgreSQL inspection, Docker status and Supabase CLI status.
- Git change-impact heuristics, timeline events and bounded historical replay.
- Wails desktop shell and Windows/macOS/Linux build workflows.
- GitHub Actions CI/release workflows and checksum-verifying CLI installers.

## Checks completed in the build container

- `gofmt` applied to all Go source files.
- Every Go package passed a compile-only `go test ./... -run '^$'` pass using temporary local interface stubs for third-party packages that could not be downloaded in this container.
- `go vet ./...` passed against that same stubbed compile environment.
- Focused dependency-free tests passed for secret-path filtering/redaction, scanner behaviour, import resolution, symlink/path traversal protections, integration output sanitisation, Git revision validation/replay, tokenisation and event sanitisation.
- The embedded SQL migration was smoke-tested with Python's SQLite implementation, including table creation and representative insert/query operations.
- Desktop frontend JavaScript syntax, Wails JSON configuration, workflow YAML and Bash installer syntax were checked.

The temporary dependency stubs were created outside this repository and are **not included** in the source archive or `go.mod`.

## Not yet verified

The build container could not reach `proxy.golang.org`, so the real Go dependencies were unavailable. Consequently:

- The complete database-backed Go test suite has **not** passed with the real SQLite driver.
- Real dependency compatibility and native package linking have **not** been verified end-to-end.
- Wails desktop binaries have **not** been built or launched on Windows, macOS or Linux here.
- Live GitHub, PostgreSQL, Docker and Supabase connections have not been tested against user accounts or production services.
- GitHub Actions has not run, and no GitHub Release exists yet.
- Large-repository performance, p50/p95 latency, resource use and independent security review remain outstanding.

## Required release gate

On a network-enabled developer machine and then in GitHub Actions:

1. Run `go mod tidy` and commit the generated `go.sum`.
2. Run `go test ./...` and `go vet ./...` with the real dependencies.
3. Build and launch the Wails desktop application on Windows, macOS and Linux.
4. Exercise all seven pillars end-to-end, including a real MCP client and controlled test integrations.
5. Resolve every critical/high severity defect and validate recovery, secret handling and incremental-index consistency.
6. Record reproducible repository-size benchmarks and review the release checklist in `docs/ACCEPTANCE.md`.
7. Only then create and push a version tag to publish binaries through GitHub Releases.

Do not treat this source build as a production-certified release until those gates are complete.
