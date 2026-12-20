# V1 acceptance checklist

## Pillar 1 — Project OS
- [ ] Register and list more than one project.
- [ ] Restart the process and retain registrations.
- [ ] Full scan, incremental update and stale-file removal work.
- [ ] Watcher shuts down cleanly and periodic reconciliation catches missed events.
- [ ] Ignore rules and symlink boundaries are respected.

## Pillar 2 — Structural code intelligence
- [ ] File inventory covers supported text files.
- [ ] Go declarations are parsed with the standard AST.
- [ ] JS/TS/Python declarations and imports are identified conservatively.
- [ ] Import graph is labelled as inferred where resolution is heuristic.
- [ ] Search returns evidence with source path and line ranges.

## Pillar 3 — Engineering memory
- [ ] Memories persist across sessions.
- [ ] Human and proposed memories remain distinguishable.
- [ ] Provenance, confidence, source path and timestamps are retained.
- [ ] Memories can be listed and searched.

## Pillar 4 — AI environment
- [ ] MCP initialize/tools/list/tools/call work over stdio.
- [ ] Tools return bounded, structured results.
- [ ] Agent context includes evidence and revision metadata.
- [ ] Multiple local agent processes can safely use SQLite.

## Pillar 5 — Developer infrastructure
- [ ] GitHub metadata check works for public and token-authenticated repositories.
- [ ] PostgreSQL check uses a read-only user and reports schemas/tables.
- [ ] Docker check is read-only.
- [ ] Supabase status is read-only and handles missing CLI gracefully.
- [ ] No credential value is persisted.

## Pillar 6 — Change intelligence
- [ ] Changed files are read from Git without modifying the worktree.
- [ ] Importers and likely tests are surfaced.
- [ ] Heuristic conclusions are labelled as such.
- [ ] No tests or scripts execute implicitly.

## Pillar 7 — Timeline and replay
- [ ] Scan, memory, context, connector and Git events are recorded.
- [ ] Timeline is queryable.
- [ ] Replay validates the requested revision and reconstructs recorded repository context.
- [ ] Replay does not claim to restore uncaptured external infrastructure.

## Cross-platform release
- [ ] `go test ./...` and `go vet ./...` pass on Windows, macOS and Linux.
- [ ] CLI builds for Windows, macOS (arm64/amd64) and Linux.
- [ ] Wails desktop builds on all three operating systems.
- [ ] Fresh install, upgrade, uninstall and backup/restore are documented.
- [ ] Test against small, medium and large repositories; record p50/p95 and memory.
