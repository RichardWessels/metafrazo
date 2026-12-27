CREATE TABLE IF NOT EXISTS attempts (
    id TEXT PRIMARY KEY NOT NULL,
    date TEXT DEFAULT CURRENT_TIMESTAMP,
    translated_at TEXT,
    language TEXT,
    english TEXT,
    focus TEXT,
    reason TEXT,
    answer TEXT DEFAULT '',
    verdict TEXT DEFAULT '',
    suggestion TEXT DEFAULT '',
    feedback TEXT DEFAULT '',
    topic TEXT DEFAULT '',
    used INTEGER DEFAULT 0
);

CREATE TABLE IF NOT EXISTS preferences (
    id INTEGER PRIMARY KEY,
    language TEXT
);

INSERT OR IGNORE INTO preferences (id, language)
VALUES (1, 'French');

CREATE TABLE IF NOT EXISTS practice_settings (
    id INTEGER PRIMARY KEY,
    custom_prompt TEXT NOT NULL DEFAULT ''
);

INSERT OR IGNORE INTO practice_settings (id) VALUES (1);
