package game

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jmoiron/sqlx"
	domainerr "github.com/seternate/go-lanty/internal/domain/error"
	"github.com/seternate/go-lanty/internal/domain/game"
	"github.com/seternate/go-lanty/internal/infrastructure/database"
)

var _ game.GameRepository = (*gamerepository)(nil)

type gamerepository struct {
	db *sqlx.DB
}

func NewGameRepository(db *sqlx.DB) game.GameRepository {
	return &gamerepository{
		db: db,
	}
}

func (repository *gamerepository) GetGame(slug string) (*game.Game, error) {
	gamerow, err := repository.fetchGameRow(slug)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch game row: %w", err)
	}

	assetrows, err := repository.fetchAssetRows(slug)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch asset rows: %w", err)
	}

	specrows, err := repository.fetchLaunchSpecRows(slug)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch launch spec rows: %w", err)
	}
	specIDs := make([]uuid.UUID, 0, len(specrows))
	for _, specrow := range specrows {
		specIDs = append(specIDs, specrow.ID)
	}
	paramrows, err := repository.fetchLaunchParamRows(specIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch launch parameter rows for game slug=%s: %w", slug, err)
	}
	paramIDs := make([]uuid.UUID, 0, len(paramrows))
	for _, paramrow := range paramrows {
		paramIDs = append(paramIDs, paramrow.ID)
	}
	enumrows, err := repository.fetchLaunchParamEnumValueRows(paramIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch launch parameter enum values for game slug=%s: %w", slug, err)
	}

	game, err := gamerow.AssembleWithLaunchSpecRows(assetrows, specrows, paramrows, enumrows)
	if err != nil {
		return nil, fmt.Errorf("failed to assemble game: %w", err)
	}

	return game, nil
}

func (repository *gamerepository) SaveGame(g *game.Game, previousSlugs ...string) error {
	disassembledGame := Disassemble(g)
	previousSlug := g.Slug
	if len(previousSlugs) > 0 && previousSlugs[0] != "" {
		previousSlug = previousSlugs[0]
	}

	tx, err := repository.db.Beginx()
	if err != nil {
		return fmt.Errorf("failed to begin transaction for game slug=%s: %w", g.Slug, err)
	}

	if previousSlug == g.Slug {
		err = deleteGameRow(tx, previousSlug)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to delete game: %w", err)
		}
	}

	err = saveGameRow(tx, disassembledGame.GameRow)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to save game for slug=%s: %w", g.Slug, err)
	}

	err = saveAssetRows(tx, disassembledGame.AssetRows)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to save game asset rows for game slug=%s: %w", g.Slug, err)
	}

	err = saveLaunchSpecRows(tx, disassembledGame.LaunchSpecRows)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to save game launch spec rows for game slug=%s: %w", g.Slug, err)
	}
	err = saveLaunchParamRows(tx, disassembledGame.LaunchParamRows)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to save game launch parameter rows for game slug=%s: %w", g.Slug, err)
	}
	err = saveLaunchParamEnumValueRows(tx, disassembledGame.LaunchEnumRows)
	if err != nil {
		tx.Rollback()
		return fmt.Errorf("failed to save game launch enum value rows for game slug=%s: %w", g.Slug, err)
	}

	if previousSlug != g.Slug {
		err = deleteGameRow(tx, previousSlug)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to delete previous game slug=%s: %w", previousSlug, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction for game slug=%s: %w", g.Slug, err)
	}

	return nil
}

func (repository *gamerepository) DeleteGame(slug string) error {
	err := deleteGameRow(repository.db, slug)
	if err != nil {
		return fmt.Errorf("failed to delete game: %w", err)
	}

	return nil
}

func (repository *gamerepository) fetchGameRow(slug string) (*GameRow, error) {
	query, args, err := sq.
		Select("slug", "name", "installed_file_size", "detection_file_paths", "detection_folder_paths").
		From("games").
		Where(sq.Eq{"slug": slug}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for games table for game slug=%s: %w", slug, err)
	}

	gamerow := &GameRow{}
	err = repository.db.Get(gamerow, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domainerr.NotFoundErr("game", slug).WithCause(err)
		}
		return nil, fmt.Errorf("database query failed for games table for game slug=%s: %s (%v): %w", slug, query, args, err)
	}

	return gamerow, nil
}

func (repository *gamerepository) fetchAssetRows(slug string) ([]GameAssetRow, error) {
	query, args, err := sq.
		Select("game_slug", "asset_id", "role").
		From("game_assets").
		Where(sq.Eq{"game_slug": slug}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for game_assets table for game slug=%s: %w", slug, err)
	}

	assetrows := make([]GameAssetRow, 0)
	err = repository.db.Select(&assetrows, query, args...)
	if err != nil {
		return nil, fmt.Errorf("database query failed for game_assets table for game slug=%s: %s (%v): %w", slug, query, args, err)
	}

	return assetrows, nil
}

func (repository *gamerepository) fetchLaunchSpecRows(slug string) ([]GameLaunchSpecRow, error) {
	query, args, err := sq.
		Select("id", "game_slug", "mode", "executable_path_relative").
		From("game_launch_specs").
		Where(sq.Eq{"game_slug": slug}).
		OrderBy("mode").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for game launch specs for game slug=%s: %w", slug, err)
	}

	rows := make([]GameLaunchSpecRow, 0)
	if err := repository.db.Select(&rows, query, args...); err != nil {
		return nil, fmt.Errorf("database query failed for game launch specs for game slug=%s: %s (%v): %w", slug, query, args, err)
	}
	return rows, nil
}

func (repository *gamerepository) fetchLaunchParamRows(specIDs []uuid.UUID) ([]GameLaunchParamRow, error) {
	if len(specIDs) == 0 {
		return nil, nil
	}
	query, args, err := sq.
		Select("id", "launch_spec_id", "order_index", "param_type", "name", "description", "argument", "default_value", "required", "enabled", "argument_separator", "value_separator", "category", "float_precision", "min_int", "max_int", "min_float", "max_float").
		From("game_launch_params").
		Where(sq.Eq{"launch_spec_id": specIDs}).
		OrderBy("launch_spec_id", "order_index").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for game launch parameters: %w", err)
	}

	rows := make([]GameLaunchParamRow, 0)
	if err := repository.db.Select(&rows, query, args...); err != nil {
		return nil, fmt.Errorf("database query failed for game launch parameters: %s (%v): %w", query, args, err)
	}
	return rows, nil
}

func (repository *gamerepository) fetchLaunchParamEnumValueRows(paramIDs []uuid.UUID) ([]GameLaunchParamEnumValueRow, error) {
	if len(paramIDs) == 0 {
		return nil, nil
	}
	query, args, err := sq.
		Select("id", "launch_param_id", "order_index", "value", "label").
		From("game_launch_param_enum_values").
		Where(sq.Eq{"launch_param_id": paramIDs}).
		OrderBy("launch_param_id", "order_index").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for game launch parameter enum values: %w", err)
	}

	rows := make([]GameLaunchParamEnumValueRow, 0)
	if err := repository.db.Select(&rows, query, args...); err != nil {
		return nil, fmt.Errorf("database query failed for game launch parameter enum values: %s (%v): %w", query, args, err)
	}
	return rows, nil
}

func deleteGameRow(db sq.BaseRunner, slug string) error {
	query, args, err := sq.
		Delete("games").
		Where(sq.Eq{"slug": slug}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query for games table for game slug=%s: %w", slug, err)
	}

	_, err = db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("database query failed for games table for game slug=%s: %s (%v): %w", slug, query, args, err)
	}

	return nil
}

func saveRows[T any](db sq.BaseRunner, tableName string, rows []T) error {
	if len(rows) == 0 {
		return nil
	}

	sample := rows[0]
	cols, err := database.GenerateColumnValueMap(sample)
	if err != nil {
		return fmt.Errorf("failed to generate column value map for sample %T in %s table: %w", sample, tableName, err)
	}

	colNames := make([]string, 0, len(cols))
	for col := range cols {
		colNames = append(colNames, col)
	}
	sort.Strings(colNames)

	qb := sq.
		Insert(tableName).
		Columns(colNames...)

	for _, row := range rows {
		m, err := database.GenerateColumnValueMap(row)
		if err != nil {
			return fmt.Errorf("failed to generate column value map for %s table: %w", tableName, err)
		}
		vals := make([]interface{}, 0, len(colNames))
		for _, col := range colNames {
			vals = append(vals, m[col])
		}
		qb = qb.Values(vals...)
	}

	query, args, err := qb.
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query for %s table: %w", tableName, err)
	}

	_, err = db.Exec(query, args...)
	if err != nil {
		return fmt.Errorf("database query failed for %s table: %s (%v): %w", tableName, query, args, err)
	}

	return nil
}

func saveGameRow(db sq.BaseRunner, gamerow GameRow) error {
	columnvalues, err := database.GenerateColumnValueMap(gamerow)
	if err != nil {
		return fmt.Errorf("failed to generate column value map for game row: %w", err)
	}

	query, args, err := sq.
		Insert("games").
		SetMap(columnvalues).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query for games table for game slug=%s: %w", gamerow.Slug, err)
	}

	_, err = db.Exec(query, args...)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == pgerrcode.UniqueViolation {
				return domainerr.ConflictErr("game", gamerow.Slug).WithCause(err)
			}
		}
		return fmt.Errorf("database query failed for games table for game slug=%s: %s (%v): %w", gamerow.Slug, query, args, err)
	}

	return nil
}

func saveAssetRows(db sq.BaseRunner, assetrows []GameAssetRow) error {
	if err := saveRows(db, "game_assets", assetrows); err != nil {
		return fmt.Errorf("failed to save rows: %w", err)
	}
	return nil
}

func saveLaunchSpecRows(db sq.BaseRunner, rows []GameLaunchSpecRow) error {
	if err := saveRows(db, "game_launch_specs", rows); err != nil {
		return fmt.Errorf("failed to save rows: %w", err)
	}
	return nil
}

func saveLaunchParamRows(db sq.BaseRunner, rows []GameLaunchParamRow) error {
	if err := saveRows(db, "game_launch_params", rows); err != nil {
		return fmt.Errorf("failed to save rows: %w", err)
	}
	return nil
}

func saveLaunchParamEnumValueRows(db sq.BaseRunner, rows []GameLaunchParamEnumValueRow) error {
	if err := saveRows(db, "game_launch_param_enum_values", rows); err != nil {
		return fmt.Errorf("failed to save rows: %w", err)
	}
	return nil
}
