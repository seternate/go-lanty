package game

import (
	"fmt"
	"sort"

	"github.com/google/uuid"
	domainGame "github.com/seternate/go-lanty/internal/domain/game"
	apiGame "github.com/seternate/go-lanty/pkg/api/models/game"
)

type GameLaunchSpecRow struct {
	ID                     uuid.UUID `db:"id"`
	GameSlug               string    `db:"game_slug"`
	Mode                   string    `db:"mode"`
	ExecutablePathRelative string    `db:"executable_path_relative"`
}

type GameLaunchParamRow struct {
	ID                uuid.UUID `db:"id"`
	LaunchSpecID      uuid.UUID `db:"launch_spec_id"`
	OrderIndex        int64     `db:"order_index"`
	Type              string    `db:"param_type"`
	Name              string    `db:"name"`
	Description       *string   `db:"description"`
	Argument          *string   `db:"argument"`
	DefaultValue      *string   `db:"default_value"`
	Required          bool      `db:"required"`
	Enabled           bool      `db:"enabled"`
	ArgumentSeparator *string   `db:"argument_separator"`
	ValueSeparator    *string   `db:"value_separator"`
	Category          *string   `db:"category"`
	FloatPrecision    *int64    `db:"float_precision"`
	MinInt            *int64    `db:"min_int"`
	MaxInt            *int64    `db:"max_int"`
	MinFloat          *float64  `db:"min_float"`
	MaxFloat          *float64  `db:"max_float"`
}

type GameLaunchParamEnumValueRow struct {
	ID            uuid.UUID `db:"id"`
	LaunchParamID uuid.UUID `db:"launch_param_id"`
	OrderIndex    int64     `db:"order_index"`
	Value         string    `db:"value"`
	Label         string    `db:"label"`
}

func disassembleLaunchSpecs(slug string, specs map[string]domainGame.LaunchSpec) ([]GameLaunchSpecRow, []GameLaunchParamRow, []GameLaunchParamEnumValueRow) {
	specRows := make([]GameLaunchSpecRow, 0, len(specs))
	paramRows := make([]GameLaunchParamRow, 0)
	enumRows := make([]GameLaunchParamEnumValueRow, 0)

	modes := make([]string, 0, len(specs))
	for mode := range specs {
		modes = append(modes, mode)
	}
	sort.Strings(modes)

	for _, mode := range modes {
		spec := specs[mode]
		specID := uuid.New()
		specRows = append(specRows, GameLaunchSpecRow{
			ID:                     specID,
			GameSlug:               slug,
			Mode:                   mode,
			ExecutablePathRelative: spec.ExecutablePathRelative,
		})

		for paramIndex, param := range spec.Params {
			paramID := uuid.New()
			paramRows = append(paramRows, GameLaunchParamRow{
				ID:                paramID,
				LaunchSpecID:      specID,
				OrderIndex:        int64(paramIndex),
				Type:              param.Type,
				Name:              param.Name,
				Description:       param.Description,
				Argument:          param.Argument,
				DefaultValue:      param.DefaultValue,
				Required:          param.Required,
				Enabled:           param.Enabled,
				ArgumentSeparator: param.ArgumentSeparator,
				ValueSeparator:    param.ValueSeparator,
				Category:          param.Category,
				FloatPrecision:    param.FloatPrecision,
				MinInt:            param.MinInt,
				MaxInt:            param.MaxInt,
				MinFloat:          param.MinFloat,
				MaxFloat:          param.MaxFloat,
			})
			for optionIndex, option := range param.EnumValues {
				enumRows = append(enumRows, GameLaunchParamEnumValueRow{
					ID:            uuid.New(),
					LaunchParamID: paramID,
					OrderIndex:    int64(optionIndex),
					Value:         option.Value,
					Label:         option.Label,
				})
			}
		}
	}

	return specRows, paramRows, enumRows
}

func assembleLaunchSpecs(specRows []GameLaunchSpecRow, paramRows []GameLaunchParamRow, enumRows []GameLaunchParamEnumValueRow) (map[string]domainGame.LaunchSpec, error) {
	specs := make(map[string]domainGame.LaunchSpec, len(specRows))
	specsByID := make(map[uuid.UUID]string, len(specRows))
	for _, row := range specRows {
		if _, exists := specs[row.Mode]; exists {
			return nil, fmt.Errorf("duplicate launch spec mode %q", row.Mode)
		}
		specs[row.Mode] = domainGame.LaunchSpec{
			ExecutablePathRelative: row.ExecutablePathRelative,
			Params:                 []apiGame.LaunchParameter{},
		}
		specsByID[row.ID] = row.Mode
	}

	sortedParamRows := append([]GameLaunchParamRow(nil), paramRows...)
	sort.Slice(sortedParamRows, func(i, j int) bool {
		if sortedParamRows[i].LaunchSpecID == sortedParamRows[j].LaunchSpecID {
			return sortedParamRows[i].OrderIndex < sortedParamRows[j].OrderIndex
		}
		return sortedParamRows[i].LaunchSpecID.String() < sortedParamRows[j].LaunchSpecID.String()
	})
	paramLocations := make(map[uuid.UUID]struct {
		Mode  string
		Index int
	}, len(sortedParamRows))
	for _, row := range sortedParamRows {
		mode, exists := specsByID[row.LaunchSpecID]
		if !exists {
			return nil, fmt.Errorf("launch parameter references missing launch spec %s", row.LaunchSpecID)
		}
		param := apiGame.LaunchParameter{
			Type:              row.Type,
			Name:              row.Name,
			Description:       row.Description,
			Argument:          row.Argument,
			DefaultValue:      row.DefaultValue,
			EnumValues:        []apiGame.LaunchOption{},
			Required:          row.Required,
			Enabled:           row.Enabled,
			ArgumentSeparator: row.ArgumentSeparator,
			ValueSeparator:    row.ValueSeparator,
			Category:          row.Category,
			FloatPrecision:    row.FloatPrecision,
			MinInt:            row.MinInt,
			MaxInt:            row.MaxInt,
			MinFloat:          row.MinFloat,
			MaxFloat:          row.MaxFloat,
		}
		spec := specs[mode]
		index := len(spec.Params)
		spec.Params = append(spec.Params, param)
		specs[mode] = spec
		paramLocations[row.ID] = struct {
			Mode  string
			Index int
		}{Mode: mode, Index: index}
	}

	sortedEnumRows := append([]GameLaunchParamEnumValueRow(nil), enumRows...)
	sort.Slice(sortedEnumRows, func(i, j int) bool {
		if sortedEnumRows[i].LaunchParamID == sortedEnumRows[j].LaunchParamID {
			return sortedEnumRows[i].OrderIndex < sortedEnumRows[j].OrderIndex
		}
		return sortedEnumRows[i].LaunchParamID.String() < sortedEnumRows[j].LaunchParamID.String()
	})
	for _, row := range sortedEnumRows {
		location, exists := paramLocations[row.LaunchParamID]
		if !exists {
			return nil, fmt.Errorf("enum value references missing launch parameter %s", row.LaunchParamID)
		}
		spec := specs[location.Mode]
		spec.Params[location.Index].EnumValues = append(spec.Params[location.Index].EnumValues, apiGame.LaunchOption{
			Value: row.Value,
			Label: row.Label,
		})
		specs[location.Mode] = spec
	}

	if err := domainGame.ValidateLaunchSpecs(specs); err != nil {
		return nil, fmt.Errorf("invalid stored launch specs: %w", err)
	}

	return specs, nil
}
