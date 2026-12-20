PRAGMA foreign_keys = ON;
CREATE TABLE IF NOT EXISTS projects (
  id TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  root_path TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  last_scan_at TEXT,
  last_revision TEXT,
  last_branch TEXT
);
CREATE TABLE IF NOT EXISTS files (
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  path TEXT NOT NULL,
  language TEXT NOT NULL,
  content_hash TEXT NOT NULL,
  size_bytes INTEGER NOT NULL,
  modified_at TEXT NOT NULL,
  indexed_at TEXT NOT NULL,
  searchable_text TEXT NOT NULL DEFAULT '',
  PRIMARY KEY(project_id, path)
);
CREATE INDEX IF NOT EXISTS idx_files_language ON files(project_id, language);
CREATE TABLE IF NOT EXISTS file_terms (
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  file_path TEXT NOT NULL,
  term TEXT NOT NULL,
  content_frequency INTEGER NOT NULL DEFAULT 0,
  path_frequency INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY(project_id, file_path, term)
);
CREATE INDEX IF NOT EXISTS idx_file_terms_lookup ON file_terms(project_id, term, file_path);
CREATE TABLE IF NOT EXISTS symbols (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  file_path TEXT NOT NULL,
  name TEXT NOT NULL,
  kind TEXT NOT NULL,
  line_start INTEGER NOT NULL,
  line_end INTEGER NOT NULL,
  confidence TEXT NOT NULL,
  UNIQUE(project_id, file_path, name, kind, line_start)
);
CREATE INDEX IF NOT EXISTS idx_symbols_name ON symbols(project_id, name);
CREATE TABLE IF NOT EXISTS edges (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  source_path TEXT NOT NULL,
  target_path TEXT NOT NULL,
  relation TEXT NOT NULL,
  confidence TEXT NOT NULL,
  evidence TEXT NOT NULL DEFAULT '',
  UNIQUE(project_id, source_path, target_path, relation)
);
CREATE INDEX IF NOT EXISTS idx_edges_target ON edges(project_id, target_path);
CREATE TABLE IF NOT EXISTS file_imports (
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  source_path TEXT NOT NULL,
  source_language TEXT NOT NULL,
  import_path TEXT NOT NULL,
  PRIMARY KEY(project_id, source_path, import_path)
);
CREATE INDEX IF NOT EXISTS idx_file_imports_value ON file_imports(project_id, import_path);
CREATE TABLE IF NOT EXISTS memories (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  title TEXT NOT NULL,
  content TEXT NOT NULL,
  kind TEXT NOT NULL,
  trust TEXT NOT NULL,
  confidence REAL NOT NULL DEFAULT 0.7,
  provenance TEXT NOT NULL,
  source_path TEXT,
  source_revision TEXT,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  archived INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_memories_project ON memories(project_id, archived, updated_at);
CREATE TABLE IF NOT EXISTS integrations (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  provider TEXT NOT NULL,
  display_name TEXT NOT NULL,
  config_json TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1,
  last_checked_at TEXT,
  last_status TEXT,
  last_message TEXT,
  UNIQUE(project_id, provider, display_name)
);
CREATE TABLE IF NOT EXISTS events (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  event_type TEXT NOT NULL,
  title TEXT NOT NULL,
  details_json TEXT NOT NULL DEFAULT '{}',
  trust TEXT NOT NULL DEFAULT 'verified',
  revision TEXT,
  occurred_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_events_timeline ON events(project_id, occurred_at DESC);
CREATE TABLE IF NOT EXISTS snapshots (
  id TEXT PRIMARY KEY,
  project_id TEXT NOT NULL REFERENCES projects(id) ON DELETE CASCADE,
  revision TEXT NOT NULL,
  branch TEXT NOT NULL,
  captured_at TEXT NOT NULL,
  dirty INTEGER NOT NULL DEFAULT 0,
  metadata_json TEXT NOT NULL,
  UNIQUE(project_id, revision, captured_at)
);
CREATE TABLE IF NOT EXISTS schema_migrations (
  version INTEGER PRIMARY KEY,
  applied_at TEXT NOT NULL
);
