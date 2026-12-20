# Security model

- Environment OS is local-first. Source code is not uploaded by the engine.
- The local HTTP server binds only to `127.0.0.1` and exposes read-only endpoints.
- MCP uses stdio; it does not open a listener.
- Integrations are read-only in this release. No deployment, database write, repository write or infrastructure mutation tools are exposed.
- Credentials are read from environment variables (for example `GITHUB_TOKEN` and `ENVOS_POSTGRES_DSN`) or provider-native CLI authentication and are never saved in SQLite or project files. The PostgreSQL adapter also sets the connection session's default transactions to read-only; a dedicated least-privilege role remains required.
- Secret-like filenames are excluded. Common secret formats are redacted before searchable text is persisted. Private keys and credential files are not indexed. Event metadata redacts sensitive keys before JSON serialization; context-request text is represented by a hash and character count, not persisted verbatim.
- Symlinks are skipped during indexing to avoid escaping the registered project root.
- File size and text-file limits are enforced. Binary and generated directories are skipped.
- External commands use fixed argument arrays; arbitrary shell strings are never executed.
- Git operations are read-only.

## Operational advice

Use a dedicated least-privilege GitHub token. Use a PostgreSQL role with read-only permissions. Do not expose the local API on a LAN or public interface. Treat repository content and AI-proposed memory as untrusted input. Review connector configuration before enabling it.

## Limitations

The current release has not undergone an independent security audit or formal threat-model review. Local malware or a compromised user account can access local project files and the user's OS account. Redaction is heuristic and cannot guarantee detection of every secret. Do not use this version as a security boundary for untrusted multi-user environments.
