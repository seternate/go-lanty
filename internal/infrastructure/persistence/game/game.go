package game

import (
	"fmt"
	"github.com/lib/pq"

	"github.com/seternate/go-lanty/internal/domain/game"
)

type GameRow struct {
	Slug                 string         `db:"slug"`
	Name                 string         `db:"name"`
	InstalledFileSize    int64          `db:"installed_file_size"`
	DetectionFilePaths   pq.StringArray `db:"detection_file_paths"`
	DetectionFolderPaths pq.StringArray `db:"detection_folder_paths"`
}

func (row GameRow) Assemble(assetrows []GameAssetRow) (*game.Game, error) {
	return row.AssembleWithLaunchSpecRows(assetrows, nil, nil, nil)
}

func (row GameRow) AssembleWithLaunchSpecRows(assetrows []GameAssetRow, specrows []GameLaunchSpecRow, paramrows []GameLaunchParamRow, enumrows []GameLaunchParamEnumValueRow) (*game.Game, error) {
	var err error

	g, err := game.RehydrateGame(row.Slug, row.Name)
	if err != nil {
		return nil, fmt.Errorf("failed to rehydrate game (database corruption): %w", err)
	}

	g.InstalledFileSize = row.InstalledFileSize
	g.DetectionHints = game.DetectionHints{FilePaths: row.DetectionFilePaths, FolderPaths: row.DetectionFolderPaths}
	g.LaunchSpecs, err = assembleLaunchSpecs(specrows, paramrows, enumrows)
	if err != nil {
		return nil, fmt.Errorf("failed to assemble launch specs: %w", err)
	}
	g.Capabilities = game.CapabilitiesFromLaunchSpecs(g.LaunchSpecs)

	for _, assetrow := range assetrows {
		asset, err := game.RehydrateGameAsset(assetrow.AssetID, assetrow.Role)
		if err != nil {
			return nil, fmt.Errorf("failed to rehydrate game asset for slug=%s (database corruption): %w", row.Slug, err)
		}
		g.SetAsset(*asset)
	}

	return g, nil
}

type DisassembledGame struct {
	GameRow         GameRow
	AssetRows       []GameAssetRow
	LaunchSpecRows  []GameLaunchSpecRow
	LaunchParamRows []GameLaunchParamRow
	LaunchEnumRows  []GameLaunchParamEnumValueRow
}

func Disassemble(g *game.Game) *DisassembledGame {
	disassembledGame := &DisassembledGame{}

	files := pq.StringArray(g.DetectionHints.FilePaths)
	if files == nil {
		files = pq.StringArray{}
	}
	folders := pq.StringArray(g.DetectionHints.FolderPaths)
	if folders == nil {
		folders = pq.StringArray{}
	}
	disassembledGame.GameRow = GameRow{
		InstalledFileSize: g.InstalledFileSize, DetectionFilePaths: files, DetectionFolderPaths: folders,
		Slug: g.Slug,
		Name: g.Name,
	}
	disassembledGame.LaunchSpecRows, disassembledGame.LaunchParamRows, disassembledGame.LaunchEnumRows = disassembleLaunchSpecs(g.Slug, g.LaunchSpecs)

	for _, asset := range g.Assets {
		disassembledGame.AssetRows = append(disassembledGame.AssetRows, *disassembleGameAsset(g.Slug, asset))
	}

	return disassembledGame
}
