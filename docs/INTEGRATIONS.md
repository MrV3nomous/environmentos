# Integrations

All built-in integrations are read-only and opt-in. Configuration records store provider metadata and environment-variable names, never credential values.

| Provider | Configuration | What is inspected |
|---|---|---|
| GitHub | `environment-os integration add github --repo owner/name` | Repository metadata and default branch through GitHub API |
| PostgreSQL | `ENVOS_POSTGRES_DSN` | Connection, server version and visible schemas/tables |
| Docker | Docker CLI on PATH | Engine information and running containers |
| Supabase | Supabase CLI on PATH | Local project status when available |

`environment-os integration check` probes enabled integrations. For PostgreSQL, set `ENVOS_POSTGRES_DSN` in the process environment before running the check. The connector sets session transactions to read-only; still use a dedicated read-only database role for least privilege. For GitHub, set `GITHUB_TOKEN` (or use a public repository without a token). Never paste access tokens into project configuration or commit them.

External services may be unavailable, rate-limited, or return incomplete data. Their state is timestamped and treated as an external observation, not as a source of truth for repository architecture.
