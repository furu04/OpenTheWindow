CREATE TABLE settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    display_name TEXT NOT NULL DEFAULT '',
    target_minutes INTEGER NOT NULL DEFAULT 60,
    rollover_hour INTEGER NOT NULL DEFAULT 4,
    timezone TEXT NOT NULL DEFAULT 'Asia/Tokyo',
    updated_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

INSERT INTO settings (id, display_name, target_minutes, rollover_hour, timezone)
VALUES (1, '', 60, 4, 'Asia/Tokyo');

CREATE TABLE categories (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT '#5B5BD6',
    archived_at TEXT,
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE TABLE study_records (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    category_id INTEGER NOT NULL REFERENCES categories(id),
    study_date TEXT NOT NULL,
    duration_seconds INTEGER NOT NULL CHECK (duration_seconds > 0),
    note TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%fZ', 'now'))
);

CREATE INDEX idx_study_records_study_date ON study_records (study_date);
CREATE INDEX idx_study_records_category_id ON study_records (category_id);
CREATE INDEX idx_categories_archived_at ON categories (archived_at);
