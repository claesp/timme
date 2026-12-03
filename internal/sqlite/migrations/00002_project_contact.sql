-- +goose Up
ALTER TABLE project ADD COLUMN contact TEXT NOT NULL DEFAULT '' CHECK(length(contact) <= 120);
PRAGMA user_version=3;

-- +goose Down
ALTER TABLE project DROP COLUMN contact;
PRAGMA user_version=2;
