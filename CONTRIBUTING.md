# Contributing

1. Read `docs/ARCHITECTURE.md` and `docs/SECURITY.md` before changing core behaviour.
2. Keep the repository as source of truth; do not persist credentials or unredacted secrets.
3. All AI-derived knowledge must retain its proposed/inferred trust label.
4. Add tests for every behaviour change, including failure and recovery paths.
5. Run `gofmt`, `go test ./...` and `go vet ./...` before submitting a pull request.
6. Do not add infrastructure write operations without a separate permission and audit design.
7. Public APIs and database changes require a compatibility note and migration test.
