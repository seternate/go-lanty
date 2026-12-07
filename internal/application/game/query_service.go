package game

import (
	"database/sql"
	"errors"
	"fmt"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"
	"github.com/seternate/go-lanty/internal/application/asset"
	domainerr "github.com/seternate/go-lanty/internal/domain/error"
	domainGame "github.com/seternate/go-lanty/internal/domain/game"
)

type queryRow struct {
	GameSlug             string         `db:"game_slug"`
	GameName             string         `db:"game_name"`
	InstalledFileSize    int64          `db:"installed_file_size"`
	DetectionFilePaths   pq.StringArray `db:"detection_file_paths"`
	DetectionFolderPaths pq.StringArray `db:"detection_folder_paths"`
	IconHash             string         `db:"icon_hash"`
	BlobHash             string         `db:"blob_hash"`
	GameCreatedAt        sql.NullTime   `db:"game_created_at"`
}

type launchSpecQueryRow struct {
	GameSlug               string          `db:"launch_game_slug"`
	SpecID                 uuid.UUID       `db:"launch_spec_id"`
	Mode                   string          `db:"launch_mode"`
	ExecutablePathRelative string          `db:"launch_executable_path_relative"`
	ParamID                sql.NullString  `db:"launch_param_id"`
	ParamOrderIndex        sql.NullInt64   `db:"launch_param_order_index"`
	ParamType              sql.NullString  `db:"launch_param_type"`
	ParamName              sql.NullString  `db:"launch_param_name"`
	ParamDescription       sql.NullString  `db:"launch_param_description"`
	ParamArgument          sql.NullString  `db:"launch_param_argument"`
	ParamDefaultValue      sql.NullString  `db:"launch_param_default_value"`
	ParamRequired          sql.NullBool    `db:"launch_param_required"`
	ParamEnabled           sql.NullBool    `db:"launch_param_enabled"`
	ParamArgumentSeparator sql.NullString  `db:"launch_param_argument_separator"`
	ParamValueSeparator    sql.NullString  `db:"launch_param_value_separator"`
	ParamCategory          sql.NullString  `db:"launch_param_category"`
	ParamFloatPrecision    sql.NullInt64   `db:"launch_param_float_precision"`
	ParamMinInt            sql.NullInt64   `db:"launch_param_min_int"`
	ParamMaxInt            sql.NullInt64   `db:"launch_param_max_int"`
	ParamMinFloat          sql.NullFloat64 `db:"launch_param_min_float"`
	ParamMaxFloat          sql.NullFloat64 `db:"launch_param_max_float"`
	EnumOrderIndex         sql.NullInt64   `db:"launch_enum_order_index"`
	EnumValue              sql.NullString  `db:"launch_enum_value"`
	EnumLabel              sql.NullString  `db:"launch_enum_label"`
}

type launchParamLocation struct {
	Index int
}

type queryServiceImpl struct {
	db               *sqlx.DB
	iconAssetService *asset.Service
	blobAssetService *asset.Service
}

func NewQueryService(db *sqlx.DB, iconAssetService *asset.Service, blobAssetService *asset.Service) QueryService {
	return &queryServiceImpl{
		db:               db,
		iconAssetService: iconAssetService,
		blobAssetService: blobAssetService,
	}
}

func (service *queryServiceImpl) GetGames() (GamesView, error) {
	query, args, err := sq.
		Select(
			"g.slug AS game_slug",
			"g.name AS game_name",
			"COALESCE((SELECT assets.size FROM game_assets ga JOIN assets ON assets.id = ga.asset_id WHERE ga.game_slug = g.slug AND ga.role = 'blob'), 0) AS installed_file_size", "g.detection_file_paths", "g.detection_folder_paths",
			"COALESCE((SELECT assets.algorithm || ':' || assets.checksum FROM game_assets ga JOIN assets ON assets.id = ga.asset_id WHERE ga.game_slug = g.slug AND ga.role = 'icon'), '') AS icon_hash",
			"COALESCE((SELECT assets.algorithm || ':' || assets.checksum FROM game_assets ga JOIN assets ON assets.id = ga.asset_id WHERE ga.game_slug = g.slug AND ga.role = 'blob'), '') AS blob_hash",
			"g.created_at AS game_created_at",
		).
		From("games g").
		OrderBy("g.slug").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for games table: %w", err)
	}

	var rows []queryRow
	err = service.db.Select(&rows, query, args...)
	if err != nil {
		return nil, fmt.Errorf("database query failed for games table: %s (%v): %w", query, args, err)
	}

	games := assembleGamesView(rows)
	if err := service.attachLaunchSpecs(games); err != nil {
		return nil, fmt.Errorf("failed to load game launch specs: %w", err)
	}
	return games, nil
}

func (service *queryServiceImpl) GetGame(slug string) (*GameView, error) {
	query, args, err := sq.
		Select(
			"g.slug AS game_slug",
			"g.name AS game_name",
			"COALESCE((SELECT assets.size FROM game_assets ga JOIN assets ON assets.id = ga.asset_id WHERE ga.game_slug = g.slug AND ga.role = 'blob'), 0) AS installed_file_size", "g.detection_file_paths", "g.detection_folder_paths",
			"COALESCE((SELECT assets.algorithm || ':' || assets.checksum FROM game_assets ga JOIN assets ON assets.id = ga.asset_id WHERE ga.game_slug = g.slug AND ga.role = 'icon'), '') AS icon_hash",
			"COALESCE((SELECT assets.algorithm || ':' || assets.checksum FROM game_assets ga JOIN assets ON assets.id = ga.asset_id WHERE ga.game_slug = g.slug AND ga.role = 'blob'), '') AS blob_hash",
			"g.created_at AS game_created_at",
		).
		From("games g").
		Where(sq.Eq{"g.slug": slug}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for games table for slug=%s: %w", slug, err)
	}

	var rows []queryRow
	err = service.db.Select(&rows, query, args...)
	if err != nil {
		return nil, fmt.Errorf("database query failed for games table for slug=%s: %s (%v): %w", slug, query, args, err)
	}

	games := assembleGamesView(rows)
	if len(games) == 0 {
		return nil, domainerr.NotFoundErr("game", slug)
	} else if len(games) > 1 {
		return nil, fmt.Errorf("multiple games found for slug=%s", slug)
	}

	if err := service.attachLaunchSpecs(games); err != nil {
		return nil, fmt.Errorf("failed to load launch specs for game slug=%s: %w", slug, err)
	}
	return &games[0], nil
}

func assembleGamesView(rows []queryRow) GamesView {
	games := make(GamesView, 0, len(rows))
	for _, row := range rows {
		var createdAt time.Time
		if row.GameCreatedAt.Valid {
			createdAt = row.GameCreatedAt.Time
		}
		games = append(games, GameView{
			InstalledFileSize: row.InstalledFileSize,
			DetectionHints: domainGame.DetectionHints{
				FilePaths:   row.DetectionFilePaths,
				FolderPaths: row.DetectionFolderPaths,
			},
			LaunchSpecs: map[string]domainGame.LaunchSpec{},
			IconHash:    row.IconHash,
			BlobHash:    row.BlobHash,
			Slug:        row.GameSlug,
			Name:        row.GameName,
			CreatedAt:   createdAt,
		})
	}
	return games
}

func (service *queryServiceImpl) attachLaunchSpecs(games GamesView) error {
	if len(games) == 0 {
		return nil
	}

	slugs := make([]string, 0, len(games))
	gamesBySlug := make(map[string]*GameView, len(games))
	for i := range games {
		slugs = append(slugs, games[i].Slug)
		gamesBySlug[games[i].Slug] = &games[i]
	}

	query, args, err := sq.
		Select(
			"s.game_slug AS launch_game_slug",
			"s.id AS launch_spec_id",
			"s.mode AS launch_mode",
			"s.executable_path_relative AS launch_executable_path_relative",
			"p.id AS launch_param_id",
			"p.order_index AS launch_param_order_index",
			"p.param_type AS launch_param_type",
			"p.name AS launch_param_name",
			"p.description AS launch_param_description",
			"p.argument AS launch_param_argument",
			"p.default_value AS launch_param_default_value",
			"p.required AS launch_param_required",
			"p.enabled AS launch_param_enabled",
			"p.argument_separator AS launch_param_argument_separator",
			"p.value_separator AS launch_param_value_separator",
			"p.category AS launch_param_category",
			"p.float_precision AS launch_param_float_precision",
			"p.min_int AS launch_param_min_int",
			"p.max_int AS launch_param_max_int",
			"p.min_float AS launch_param_min_float",
			"p.max_float AS launch_param_max_float",
			"e.order_index AS launch_enum_order_index",
			"e.value AS launch_enum_value",
			"e.label AS launch_enum_label",
		).
		From("game_launch_specs s").
		LeftJoin("game_launch_params p ON p.launch_spec_id = s.id").
		LeftJoin("game_launch_param_enum_values e ON e.launch_param_id = p.id").
		Where(sq.Eq{"s.game_slug": slugs}).
		OrderBy("s.game_slug", "s.mode", "p.order_index", "e.order_index").
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return fmt.Errorf("failed to build query for game launch specs: %w", err)
	}

	var rows []launchSpecQueryRow
	if err := service.db.Select(&rows, query, args...); err != nil {
		return fmt.Errorf("database query failed for game launch specs: %s (%v): %w", query, args, err)
	}

	paramsByID := make(map[string]launchParamLocation)
	for _, row := range rows {
		gameView := gamesBySlug[row.GameSlug]
		if gameView == nil {
			continue
		}
		if gameView.LaunchSpecs == nil {
			gameView.LaunchSpecs = make(map[string]domainGame.LaunchSpec)
		}
		spec, exists := gameView.LaunchSpecs[row.Mode]
		if !exists {
			spec = domainGame.LaunchSpec{
				ExecutablePathRelative: row.ExecutablePathRelative,
				Params:                 []domainGame.LaunchParameter{},
			}
		}

		if row.ParamID.Valid {
			location, exists := paramsByID[row.ParamID.String]
			if !exists {
				param, err := launchParamFromQueryRow(row)
				if err != nil {
					return fmt.Errorf("failed to assemble parameter %s: %w", row.ParamID.String, err)
				}
				location = launchParamLocation{Index: len(spec.Params)}
				paramsByID[row.ParamID.String] = location
				spec.Params = append(spec.Params, param)
			}
			if row.EnumValue.Valid {
				if !row.EnumLabel.Valid {
					return fmt.Errorf("enum value for parameter %s has no label", row.ParamID.String)
				}
				spec.Params[location.Index].EnumValues = append(spec.Params[location.Index].EnumValues, domainGame.LaunchOption{
					Value: row.EnumValue.String,
					Label: row.EnumLabel.String,
				})
			}
		}

		gameView.LaunchSpecs[row.Mode] = spec
	}

	for i := range games {
		games[i].Capabilities = domainGame.CapabilitiesFromLaunchSpecs(games[i].LaunchSpecs)
		if err := domainGame.ValidateLaunchSpecs(games[i].LaunchSpecs); err != nil {
			return fmt.Errorf("invalid stored launch specs for game slug=%s: %w", games[i].Slug, err)
		}
	}
	return nil
}

func launchParamFromQueryRow(row launchSpecQueryRow) (domainGame.LaunchParameter, error) {
	getString := func(value sql.NullString, field string) (string, error) {
		if !value.Valid {
			return "", fmt.Errorf("missing %s", field)
		}
		return value.String, nil
	}
	param := domainGame.LaunchParameter{}
	var err error
	if param.Type, err = getString(row.ParamType, "type"); err != nil {
		return param, err
	}
	if param.Name, err = getString(row.ParamName, "name"); err != nil {
		return param, err
	}
	param.Description = nullStringPointer(row.ParamDescription)
	param.Argument = nullStringPointer(row.ParamArgument)
	param.DefaultValue = nullStringPointer(row.ParamDefaultValue)
	if param.Required, err = getBool(row.ParamRequired, "required"); err != nil {
		return param, err
	}
	if param.Enabled, err = getBool(row.ParamEnabled, "enabled"); err != nil {
		return param, err
	}
	param.ArgumentSeparator = nullStringPointer(row.ParamArgumentSeparator)
	param.ValueSeparator = nullStringPointer(row.ParamValueSeparator)
	param.Category = nullStringPointer(row.ParamCategory)
	param.EnumValues = []domainGame.LaunchOption{}
	param.FloatPrecision = nullInt64Pointer(row.ParamFloatPrecision)
	param.MinInt = nullInt64Pointer(row.ParamMinInt)
	param.MaxInt = nullInt64Pointer(row.ParamMaxInt)
	param.MinFloat = nullFloat64Pointer(row.ParamMinFloat)
	param.MaxFloat = nullFloat64Pointer(row.ParamMaxFloat)
	return param, nil
}

func nullStringPointer(value sql.NullString) *string {
	if !value.Valid {
		return nil
	}
	result := value.String
	return &result
}

func getBool(value sql.NullBool, field string) (bool, error) {
	if !value.Valid {
		return false, fmt.Errorf("missing %s", field)
	}
	return value.Bool, nil
}

func nullInt64Pointer(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	result := value.Int64
	return &result
}

func nullFloat64Pointer(value sql.NullFloat64) *float64 {
	if !value.Valid {
		return nil
	}
	result := value.Float64
	return &result
}

func (service *queryServiceImpl) FetchIcon(slug string) (*AssetContent, error) {
	query, args, err := sq.
		Select("asset_id").
		From("game_assets").
		Where(sq.Eq{"game_slug": slug, "role": domainGame.GAME_ASSET_ROLE_ICON.String()}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for game assets table for slug=%s: %w", slug, err)
	}

	var assetID uuid.UUID
	err = service.db.Get(&assetID, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domainerr.NotFoundErr("game icon", slug).WithCause(err)
		}
		return nil, fmt.Errorf("database query failed for game assets table for slug=%s: %s (%v): %w", slug, query, args, err)
	}

	assetView, err := service.iconAssetService.Query.GetAsset(assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get icon asset: %w", err)
	}

	data, err := service.iconAssetService.Query.GetAssetContent(assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get icon asset content: %w", err)
	}

	return &AssetContent{
		Data:      data,
		Size:      assetView.Size,
		Checksum:  assetView.Checksum,
		Algorithm: assetView.Algorithm,
		MimeType:  assetView.MimeType,
	}, nil
}

func (service *queryServiceImpl) FetchBlob(slug string) (*AssetContent, error) {
	query, args, err := sq.
		Select("asset_id").
		From("game_assets").
		Where(sq.Eq{"game_slug": slug, "role": domainGame.GAME_ASSET_ROLE_BLOB.String()}).
		PlaceholderFormat(sq.Dollar).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("failed to build query for game assets table for slug=%s: %w", slug, err)
	}

	var assetID uuid.UUID
	err = service.db.Get(&assetID, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domainerr.NotFoundErr("game blob", slug).WithCause(err)
		}
		return nil, fmt.Errorf("database query failed for game assets table for slug=%s: %s (%v): %w", slug, query, args, err)
	}

	assetView, err := service.blobAssetService.Query.GetAsset(assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get blob asset: %w", err)
	}

	data, err := service.blobAssetService.Query.GetAssetContent(assetID)
	if err != nil {
		return nil, fmt.Errorf("failed to get blob asset content: %w", err)
	}

	return &AssetContent{
		Data:      data,
		Size:      assetView.Size,
		Checksum:  assetView.Checksum,
		Algorithm: assetView.Algorithm,
		MimeType:  assetView.MimeType,
	}, nil
}
