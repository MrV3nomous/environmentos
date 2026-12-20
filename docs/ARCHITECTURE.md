# Architecture

## Operating model

Environment OS is a local-first application with one shared engine. The CLI, desktop shell, HTTP API and MCP server are adapters over the same application services and SQLite store. The repository remains authoritative; the local database is a derived index plus explicitly recorded engineering knowledge.

## Subsystems

- **Project lifecycle:** canonicalises paths, registers projects and persists project identity.
- **Storage:** Embedded, ordered SQL migrations, transactional writes, indexed files, symbols, graph edges, memories, integrations, events and snapshots.
- **Indexer:** respects Environment OS ignore rules and common generated/dependency folders, hashes files, redacts likely credentials from indexed text, extracts symbols and imports, and removes stale records.
- **Change monitor:** watches registered project directories and debounces filesystem events before reindexing.
- **Git adapter:** reports branch/revision/worktree status, collects commits and changed paths, and reads historical files without mutating the repository.
- **Context compiler:** scores query terms against paths and indexed text, adds nearby dependency context, uses live content only after checking that the indexed hash still matches, and returns evidence with revision and line ranges.
- **Memory:** stores human-authored or agent-proposed knowledge with type, confidence, provenance, timestamps and optional source path. Agent-created memory is labelled as proposed.
- **Integrations:** read-only adapters for GitHub, PostgreSQL, Docker and Supabase. Credentials are read from environment variables and are never persisted.
- **Impact analysis:** maps changed files to recorded importers, surfaces likely related tests and relevant memories. The report is a heuristic, not a proof of correctness.
- **Timeline/replay:** records scans, file changes, context requests, memories, connector checks and Git commits. Replay reconstructs captured metadata, events and a bounded sample of redacted text files changed by the selected Git revision; external services are not rolled back.
- **MCP:** implements the JSON-RPC stdio lifecycle and exposes bounded tools backed by application services.
- **Desktop:** Wails app with responsive project overview, search/context, memory, integration, impact and timeline views.

## Persistence and freshness

The database is stored under `os.UserConfigDir()/environment-os/environment-os.db`. The repository itself is not modified by default. An index record contains a content hash and scan timestamp. Context compilation checks the source hash before reading it, and stale or missing files are skipped rather than presented as current evidence. Watchers are attached before an initial reconciliation scan; a periodic full scan reconciles missed filesystem events.

## Multi-project and branches

Project identity is based on the canonical local path. Git branch and commit are recorded separately. The index represents the current working tree; branch switches trigger a reconciliation scan. Worktrees can be registered as separate local projects. Shared/global memory is not inferred across worktrees.

## Trust labels

- `verified`: source-backed data read directly from the repository or a successful connector response.
- `human`: memory explicitly authored/confirmed by a human.
- `proposed`: agent-proposed memory awaiting review.
- `inferred`: heuristic graph relationship or analysis result.

These labels are kept separate in storage and UI.
