CREATE TABLE IF NOT EXISTS users (
  id TEXT PRIMARY KEY,              -- UUID
  name TEXT NOT NULL,
  email TEXT NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,      -- <— must exist
  created_at DATETIME NOT NULL,
  updated_at DATETIME NOT NULL
);
