-- +goose Up
PRAGMA user_version=2;
CREATE TABLE customer (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL COLLATE NOCASE UNIQUE CHECK(length(trim(name)) BETWEEN 1 AND 120),
    reference_id TEXT NOT NULL UNIQUE CHECK(length(reference_id) BETWEEN 1 AND 4)
);
CREATE TABLE project (
    id INTEGER PRIMARY KEY,
    customer_id INTEGER NOT NULL REFERENCES customer(id),
    name TEXT NOT NULL COLLATE NOCASE CHECK(length(trim(name)) BETWEEN 1 AND 120),
    reference_id TEXT NOT NULL UNIQUE CHECK(length(reference_id) BETWEEN 1 AND 4),
    UNIQUE(customer_id, name)
);
CREATE TABLE entry (
    id INTEGER PRIMARY KEY,
    username TEXT NOT NULL,
    project_id INTEGER NOT NULL REFERENCES project(id),
    date TEXT NOT NULL,
    start TEXT NOT NULL,
    end TEXT NOT NULL CHECK(end > start),
    comment TEXT NOT NULL DEFAULT '' CHECK(length(comment) <= 1000),
    revision INTEGER NOT NULL DEFAULT 1 CHECK(revision > 0)
);
CREATE INDEX entry_user_date ON entry(username, date, start);
CREATE TABLE defaults (
    username TEXT PRIMARY KEY,
    project_id INTEGER REFERENCES project(id),
    start TEXT NOT NULL,
    end TEXT NOT NULL CHECK(end > start),
    comment TEXT NOT NULL DEFAULT '' CHECK(length(comment) <= 1000)
);
CREATE TABLE user_profile (
    username TEXT PRIMARY KEY,
    reference_id TEXT NOT NULL UNIQUE CHECK(length(reference_id) BETWEEN 1 AND 4),
    time_interval INTEGER NOT NULL DEFAULT 0 CHECK(time_interval IN (0, 10, 15, 30, 45, 60))
);

-- +goose Down
DROP TABLE user_profile;
DROP TABLE defaults;
DROP TABLE entry;
DROP TABLE project;
DROP TABLE customer;
PRAGMA user_version=0;
