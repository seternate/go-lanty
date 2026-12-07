-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS "games" (
    "slug" VARCHAR PRIMARY KEY,
    "name" VARCHAR NOT NULL,
    "installed_file_size" BIGINT NOT NULL DEFAULT 0,
    "detection_file_paths" VARCHAR[] NOT NULL DEFAULT '{}',
    "detection_folder_paths" VARCHAR[] NOT NULL DEFAULT '{}',
    "created_at" TIMESTAMPTZ DEFAULT CURRENT_TIMESTAMP
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "games";
-- +goose StatementEnd
