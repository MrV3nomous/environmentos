# Environment OS — Unified V1 Verification Report

- **Overall result:** PASS WITH LIMITATIONS
- **Started:** 2026-12-21 01:23:52 +05:30
- **Finished:** 2026-12-21 01:24:20 +05:30
- **Duration:** 28.3 seconds
- **Machine:** SOUMIK / Microsoft Windows NT 10.0.26300.0
- **PowerShell:** 5.1.26100.9818
- **Go:** go version go1.26.4 windows/amd64
- **Git:** git version 2.45.1.windows.1
- **Project:** D:\projects\environmentos

## Summary

| Passed | Failed | Warnings | Skipped / not configured |
|---:|---:|---:|---:|
| 46 | 0 | 1 | 6 |

## Verification results

| Pillar / area | Check | Result | Evidence |
|---|---|---|---|
| Foundation | Go module integrity | **PASS** | all modules verified |
| Foundation | Complete Go test suite | **PASS** | All packages passed. |
| Foundation | Go static analysis | **PASS** | No vet findings. |
| Pillar 1 / CLI | Build Windows CLI executable | **PASS** | environment-os.exe built. |
| Pillar 1 / CLI | Run built CLI version command | **PASS** | Environment OS 1.0.0 |
| Desktop | Compile Wails desktop application entry point | **PASS** | Desktop Go application compiled; native packaging and launch are separate checks. |
| Desktop | Validate desktop frontend assets | **PASS** | Environment OS desktop assets validated. |
| Cross-platform CLI | Compile windows/amd64 | **PASS** | Cross-compilation succeeded. |
| Cross-platform CLI | Compile linux/amd64 | **PASS** | Cross-compilation succeeded. |
| Cross-platform CLI | Compile linux/arm64 | **PASS** | Cross-compilation succeeded. |
| Cross-platform CLI | Compile darwin/amd64 | **PASS** | Cross-compilation succeeded. |
| Cross-platform CLI | Compile darwin/arm64 | **PASS** | Cross-compilation succeeded. |
| Distribution | Parse PowerShell installer | **PASS** | No PowerShell syntax errors. |
| Distribution | Parse POSIX installer shell syntax | **SKIP** | The bash command resolves to a WSL launcher, but no usable Linux distribution or /bin/bash is available on this machine. |
| Pillar 1 / Project OS | Register and persist the actual Environment OS repository | **PASS** | Project ID c026c48cb8bbece2; indexed files 51. |
| Performance | Measure full self-indexing duration | **PASS** | 571.2 ms; files=51, symbols=227, edges=25. This is a local observation, not a comparative benchmark. |
| Pillar 2 / Code intelligence | Extract symbols and relationships from the actual repository | **PASS** | Files=51, symbols=227, edges=25. |
| Pillar 2 / Code intelligence | Search actual source with file evidence | **PASS** | Search returned internal/app/engine.go. |
| Performance | Measure seven warm CLI search queries | **PASS** | Median process-plus-search latency: 42.3 ms. Local observation only; not a competitor comparison. |
| Pillar 4 / AI environment | Compile context from real project sources | **PASS** | Context includes source-backed engine evidence. |
| Pillar 4 / Context efficiency | Measure real-repository context size | **WARN** | Approximate context size: 7341 tokens. |
| Pillar 3 / Engineering memory | Persist provenance-labelled memory across CLI processes | **PASS** | Memory persisted and retained proposed trust label. |
| Pillar 3 / Engineering memory | Retrieve relevant memory inside a new context package | **PASS** | The saved memory appears in compiled context. |
| Pillar 7 / Timeline integrity | Preserve numeric context token count in event metadata | **PASS** | Observed approxTokens value: '7021' (expected a positive number). |
| Pillar 1 / Project OS | Register a second isolated Git project | **PASS** | Fixture project ID 9480eca9da64ac6e; Git branch main. |
| Pillar 2 / Code intelligence | Resolve fixture symbols and local module import graph | **PASS** | Symbols=6; edges=1. |
| Pillar 2 / Code intelligence | Retrieve known fixture symbol | **PASS** | helper.go returned by indexed search. |
| Security | Redact synthetic credential before search output | **PASS** | Synthetic GitHub-style token was not exposed. |
| Pillar 3 / Engineering memory | Fixture memory survives a fresh process | **PASS** | Fixture memory retrieved in a separate CLI invocation. |
| Pillar 3 / Engineering memory | Fixture memory is selected into relevant context | **PASS** | Relevant fixture memory appeared in context. |
| Pillar 1 / Project OS | Reconcile a newly created source file | **PASS** | New symbol became searchable after reconciliation scan. |
| Pillar 1 / Project OS | Remove stale index records after file deletion | **PASS** | Deleted file no longer appears in indexed search. |
| Pillar 1 / Project OS | Live filesystem watcher updates the index | **PASS** | New file was searchable without running a manual scan. |
| Pillar 2 / Freshness | Do not serve changed source through a stale index | **PASS** | Stale evidence was withheld and a rescan warning was returned. |
| Pillar 2 / Freshness | Serve updated source after reconciliation | **PASS** | Context now includes the updated file content. |
| Pillar 6 / Change intelligence | Detect modified Git paths without changing the worktree | **PASS** | helper.go reported as changed; analysis trust is inferred. |
| Pillar 7 / Timeline and replay | Reconstruct source evidence at the baseline Git revision | **PASS** | Revision 3dc977831ee1c05b714cd4e40e735b869933b603; historical files returned: 7. |
| Pillar 7 / Timeline and replay | Record registration, memory, context and impact events | **PASS** | Expected event classes found in project history. |
| Pillar 5 / Infrastructure | Register github connector | **PASS** | Connector configuration saved without storing credentials. |
| Pillar 5 / Infrastructure | Register postgres connector | **PASS** | Connector configuration saved without storing credentials. |
| Pillar 5 / Infrastructure | Register docker connector | **PASS** | Connector configuration saved without storing credentials. |
| Pillar 5 / Infrastructure | Register supabase connector | **PASS** | Connector configuration saved without storing credentials. |
| Pillar 5 / Security | Do not persist integration credentials in project configuration | **PASS** | Integration configuration contains provider metadata only. |
| Pillar 5 / Infrastructure | Run checks for all four configured connectors | **PASS** | Connector check results returned: 4 of 4. |
| Pillar 5 / Infrastructure | Live docker read-only check | **SKIP** | error: Docker Engine unavailable: exit status 1 |
| Pillar 5 / Infrastructure | Live github read-only check | **PASS** | ok: GitHub repository metadata retrieved (read-only). |
| Pillar 5 / Infrastructure | Live postgres read-only check | **SKIP** | needs_configuration: Set ENVOS_POSTGRES_DSN to a read-only PostgreSQL connection string. |
| Pillar 5 / Infrastructure | Live supabase read-only check | **SKIP** | unavailable: Supabase CLI not found on PATH. |
| Pillar 4 / AI environment | MCP initialize, tools/list and real tools/call requests | **PASS** | Responses=4; tools=9; stderr= |
| Pillar 4 / Local API | Loopback health, project registry and dashboard endpoints | **PASS** | health=ok; projects=2; dashboard project=fixture-project. |
| Pillar 1 / Project OS | Read final project dashboard after full run | **PASS** | Dashboard returned successfully. |
| Desktop release | Build native Windows Wails desktop application | **SKIP** | Wails CLI is not installed. The desktop Go entry point compiled, but native packaging remains pending. |
| Cross-platform desktop | Native macOS and Linux desktop packaging | **SKIP** | This Windows host cannot certify native macOS/Linux desktop packaging. CI matrix runs are required. |

## Command output excerpts

### go mod verify

```text
all modules verified
```

### go test ./...

```text
?   	github.com/MrV3nomous/environment-os/cmd/environment-os	[no test files]
?   	github.com/MrV3nomous/environment-os/cmd/environment-os-desktop	[no test files]
ok  	github.com/MrV3nomous/environment-os/internal/app	3.490s
?   	github.com/MrV3nomous/environment-os/internal/domain	[no test files]
ok  	github.com/MrV3nomous/environment-os/internal/gitx	1.163s
ok  	github.com/MrV3nomous/environment-os/internal/httpapi	1.616s
ok  	github.com/MrV3nomous/environment-os/internal/indexer	0.617s
ok  	github.com/MrV3nomous/environment-os/internal/integrations	0.710s
ok  	github.com/MrV3nomous/environment-os/internal/mcp	0.378s
ok  	github.com/MrV3nomous/environment-os/internal/security	0.503s
ok  	github.com/MrV3nomous/environment-os/internal/storage	1.422s
```

### go vet ./...

```text

```

### Build CLI

```text

```

### Build desktop Go entry point

```text

```

### Desktop frontend asset validation

```text
Environment OS desktop assets validated.
```

### Cross-compile windows/amd64

```text

```

### Cross-compile linux/amd64

```text

```

### Cross-compile linux/arm64

```text

```

### Cross-compile darwin/amd64

```text

```

### Cross-compile darwin/arm64

```text

```

### POSIX installer syntax check

```text
<3>WSL (10 - Relay) ERROR: CreateProcessCommon:881: execvpe(/bin/bash) failed: No such file or directory

```

### Register and index Environment OS source repository

```text
Registered environmentos (c026c48cb8bbece2)
{
  "branch": "",
  "indexedBytes": 195869,
  "indexedFiles": 51,
  "removedFiles": 0,
  "revision": "",
  "skippedFiles": 4
}
```

### Persist engineering memory

```text
{
  "id": "ab413fff65b966747239c14ea7d31100",
  "title": "Verification harness architecture memory",
  "content": "The repository is authoritative. The local index is derived and rebuildable; human-approved engineering memory is stored separately with provenance.",
  "kind": "convention",
  "trust": "proposed",
  "confidence": 0.9,
  "provenance": "created via CLI",
  "sourcePath": "docs/ARCHITECTURE.md",
  "createdAt": "2026-12-20T19:54:10.7915946Z",
  "updatedAt": "2026-12-20T19:54:10.7915946Z"
}
```

### MCP protocol exchange

```text
{"jsonrpc":"2.0","id":1,"result":{"capabilities":{"tools":{"listChanged":false}},"protocolVersion":"2024-11-05","serverInfo":{"name":"environment-os","version":"1.0.0"}}}
{"jsonrpc":"2.0","id":2,"result":{"tools":[{"description":"Get the registered project status, index counts, Git state and recent activity.","inputSchema":{"properties":{"project_id":{"description":"Project ID or absolute path; optional when one project is registered.","type":"string"}},"required":[],"type":"object"},"name":"project_status"},{"description":"Search the current local project index and return evidence-backed file snippets.","inputSchema":{"properties":{"limit":{"description":"Maximum results, 1-30.","type":"integer"},"project_id":{"description":"Optional project ID or path.","type":"string"},"query":{"description":"The developer's question or search terms.","type":"string"}},"required":["query"],"type":"object"},"name":"project_search"},{"description":"Compile a compact project context package with fresh source evidence, revision and relevant engineering memories.","inputSchema":{"properties":{"limit":{"description":"Maximum source files, 1-12.","type":"integer"},"project_id":{"description":"Optional project ID or path.","type":"string"},"query":{"description":"The task or question to prepare context for.","type":"string"}},"required":["query"],"type":"object"},"name":"build_context"},{"description":"Record an engineering decision, constraint, lesson or unresolved question. Agent-created memory is marked proposed until a human confirms it.","inputSchema":{"properties":{"content":{"description":"Detailed knowledge to remember.","type":"string"},"kind":{"description":"decision, constraint, convention, lesson, unresolved, architecture.","type":"string"},"project_id":{"description":"Optional project ID or path.","type":"string"},"title":{"description":"Short title.","type":"string"}},"required":["title","content"],"type":"object"},"name":"add_memory"},{"description":"Retrieve persistent project engineering memories.","inputSchema":{"properties":{"limit":{"description":"Maximum results.","type":"integer"},"project_id":{"description":"Optional project ID or path.","type":"string"},"query":{"description":"Optional search query.","type":"string"}},"required":[],"type":"object"},"name":"list_memories"},{"description":"Analyse uncommitted Git changes and identify recorded importers, likely tests and relevant memories. Results are heuristic.","inputSchema":{"properties":{"project_id":{"description":"Optional project ID or path.","type":"string"}},"required":[],"type":"object"},"name":"change_impact"},{"description":"Read the recorded development timeline.","inputSchema":{"properties":{"limit":{"description":"Maximum events.","type":"integer"},"project_id":{"description":"Optional project ID or path.","type":"string"}},"required":[],"type":"object"},"name":"project_timeline"},{"description":"Check configured read-only GitHub, PostgreSQL, Docker and Supabase integrations.","inputSchema":{"properties":{"project_id":{"description":"Optional project ID or path.","type":"string"}},"required":[],"type":"object"},"name":"check_integrations"},{"description":"Reconstruct recorded project context at a Git commit. Does not restore external runtime systems.","inputSchema":{"properties":{"project_id":{"description":"Optional project ID or path.","type":"string"},"revision":{"description":"Git commit SHA, tag or revision.","type":"string"}},"required":["revision"],"type":"object"},"name":"project_replay"}]}}
{"jsonrpc":"2.0","id":3,"result":{"content":[{"text":"{\n  \"project\": {\n    \"id\": \"9480eca9da64ac6e\",\n    \"name\": \"fixture-project\",\n    \"rootPath\": \"C:\\\\Users\\\\soumi\\\\AppData\\\\Local\\\\Temp\\\\environment-os-verification-185401113b5d43949049538b8f544da7\\\\fixture-project\",\n    \"createdAt\": \"2026-12-20T19:54:11.6442221Z\",\n    \"updatedAt\": \"2026-12-20T19:54:16.4868893Z\",\n    \"lastScanAt\": \"2026-12-20T19:54:16.4868893Z\",\n    \"lastRevision\": \"3dc977831ee1c05b714cd4e40e735b869933b603\",\n    \"lastBranch\": \"main\"\n  },\n  \"projects\": [\n    {\n      \"id\": \"c026c48cb8bbece2\",\n      \"name\": \"environmentos\",\n      \"rootPath\": \"D:\\\\projects\\\\environmentos\",\n      \"createdAt\": \"2026-12-20T19:54:09.4707654Z\",\n      \"updatedAt\": \"2026-12-20T19:54:09.8821915Z\",\n      \"lastScanAt\": \"2026-12-20T19:54:09.8821915Z\"\n    },\n    {\n      \"id\": \"9480eca9da64ac6e\",\n      \"name\": \"fixture-project\",\n      \"rootPath\": \"C:\\\\Users\\\\soumi\\\\AppData\\\\Local\\\\Temp\\\\environment-os-verification-185401113b5d43949049538b8f544da7\\\\fixture-project\",\n      \"createdAt\": \"2026-12-20T19:54:11.6442221Z\",\n      \"updatedAt\": \"2026-12-20T19:54:16.4868893Z\",\n      \"lastScanAt\": \"2026-12-20T19:54:16.4868893Z\",\n      \"lastRevision\": \"3dc977831ee1c05b714cd4e40e735b869933b603\",\n      \"lastBranch\": \"main\"\n    }\n  ],\n  \"fileCount\": 8,\n  \"symbolCount\": 7,\n
[output truncated]
```

## Interpretation

- **PASS** means the check ran and met its assertion on this machine.
- **FAIL** means a reproducible product or build defect was observed and requires a patch.
- **WARN** means the feature ran but surfaced a quality or release concern.
- **SKIP** means a required external service, credential, native runner or optional tool was not available; this is not counted as a product pass.

This report is a local verification record, not a production certification or a substitute for native macOS/Linux release runs.