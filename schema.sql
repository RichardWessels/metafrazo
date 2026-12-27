CREATE TABLE IF NOT EXISTS attempts (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date TEXT DEFAULT CURRENT_TIMESTAMP,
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
