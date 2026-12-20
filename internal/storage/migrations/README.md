# Database migrations

Migrations are embedded into the application and applied once, in ascending numeric order, when the local store opens.

- Name files `NNN_short_description.sql` (for example `002_add_memory_tags.sql`).
- Never edit a migration after it has shipped. Add a new migration for every schema change.
- Keep each migration transaction-safe. The store applies each file and records its version in `schema_migrations` in one transaction.
- Test both a fresh database and an upgrade from the immediately previous released schema.
- Derived indexes may be rebuilt, but user-authored engineering memories and event history must be preserved.
