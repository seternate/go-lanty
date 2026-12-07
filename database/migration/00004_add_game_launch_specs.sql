-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS "game_launch_specs" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "game_slug" VARCHAR NOT NULL REFERENCES "games"("slug") ON DELETE CASCADE,
    "mode" VARCHAR NOT NULL,
    "executable_path_relative" VARCHAR NOT NULL,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE ("game_slug", "mode")
);

CREATE TABLE IF NOT EXISTS "game_launch_params" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "launch_spec_id" UUID NOT NULL REFERENCES "game_launch_specs"("id") ON DELETE CASCADE,
    "order_index" BIGINT NOT NULL,
    "param_type" VARCHAR NOT NULL,
    "name" VARCHAR NOT NULL,
    "description" VARCHAR,
    "argument" VARCHAR,
    "default_value" VARCHAR,
    "required" BOOLEAN NOT NULL DEFAULT FALSE,
    "enabled" BOOLEAN NOT NULL DEFAULT FALSE,
    "argument_separator" VARCHAR,
    "value_separator" VARCHAR,
    "category" VARCHAR,
    "float_precision" BIGINT,
    "min_int" BIGINT,
    "max_int" BIGINT,
    "min_float" DOUBLE PRECISION,
    "max_float" DOUBLE PRECISION,
    "created_at" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE ("launch_spec_id", "order_index"),
    UNIQUE ("launch_spec_id", "name", "argument"),
    CHECK (NOT required OR enabled),
    CHECK ("min_int" <= "max_int"),
    CHECK ("min_float" <= "max_float")
);

CREATE TABLE IF NOT EXISTS "game_launch_param_enum_values" (
    "id" UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    "launch_param_id" UUID NOT NULL REFERENCES "game_launch_params"("id") ON DELETE CASCADE,
    "order_index" BIGINT NOT NULL,
    "value" VARCHAR NOT NULL,
    "label" VARCHAR NOT NULL,
    UNIQUE ("launch_param_id", "order_index"),
    UNIQUE ("launch_param_id", "value")
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS "game_launch_param_enum_values";
DROP TABLE IF EXISTS "game_launch_params";
DROP TABLE IF EXISTS "game_launch_specs";
-- +goose StatementEnd
