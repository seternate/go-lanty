package game

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	domainerr "github.com/seternate/go-lanty/internal/domain/error"
	domainGame "github.com/seternate/go-lanty/internal/domain/game"
)

func TestGameRow_Assemble(t *testing.T) {
	t.Run("valid game row without assets", func(t *testing.T) {
		row := GameRow{Slug: "test-game", Name: "Test Game"}
		assembled, err := row.Assemble(nil)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if assembled.Slug != "test-game" || assembled.Name != "Test Game" {
			t.Fatalf("unexpected game: %+v", assembled)
		}
		if len(assembled.Assets) != 0 {
			t.Errorf("expected no assets, got %d", len(assembled.Assets))
		}
	})

	t.Run("valid game row with assets", func(t *testing.T) {
		row := GameRow{Slug: "test-game", Name: "Test Game"}
		assetID := uuid.New()
		assembled, err := row.Assemble([]GameAssetRow{{GameSlug: "test-game", AssetID: assetID, Role: "icon"}})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(assembled.Assets) != 1 || assembled.Assets[domainGame.GAME_ASSET_ROLE_ICON].AssetID != assetID {
			t.Fatalf("unexpected assets: %+v", assembled.Assets)
		}
	})

	for _, test := range []struct {
		name string
		row  GameRow
	}{
		{name: "invalid slug", row: GameRow{Name: "Test Game"}},
		{name: "invalid name", row: GameRow{Slug: "test-game"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			assembled, err := test.row.Assemble(nil)
			if err == nil || assembled != nil {
				t.Fatalf("expected rehydration error, got game=%+v err=%v", assembled, err)
			}
			var trustedErr *domainerr.TrustedInvariantViolationError
			if !errors.As(err, &trustedErr) {
				t.Errorf("expected TrustedInvariantViolationError, got %T: %v", err, err)
			}
		})
	}
}

func TestDisassemble(t *testing.T) {
	g, err := domainGame.RehydrateGame("test-game", "Test Game")
	if err != nil {
		t.Fatalf("failed to create test game: %v", err)
	}
	assetID := uuid.New()
	asset, err := domainGame.RehydrateGameAsset(assetID, "icon")
	if err != nil {
		t.Fatalf("failed to create test asset: %v", err)
	}
	g.SetAsset(*asset)

	disassembled := Disassemble(g)
	if disassembled.GameRow.Slug != g.Slug || disassembled.GameRow.Name != g.Name {
		t.Fatalf("game row did not retain game identity: %+v", disassembled.GameRow)
	}
	if len(disassembled.AssetRows) != 1 || disassembled.AssetRows[0].AssetID != assetID {
		t.Fatalf("unexpected asset rows: %+v", disassembled.AssetRows)
	}

	reassembled, err := disassembled.GameRow.Assemble(disassembled.AssetRows)
	if err != nil {
		t.Fatalf("failed to reassemble: %v", err)
	}
	if reassembled.Slug != g.Slug || reassembled.Name != g.Name || len(reassembled.Assets) != 1 {
		t.Fatalf("unexpected reassembled game: %+v", reassembled)
	}
}

func TestClientContractRoundTrip(t *testing.T) {
	g, err := domainGame.NewGame("example", "Example")
	if err != nil {
		t.Fatal(err)
	}
	g.InstalledFileSize = 1234
	g.DetectionHints = domainGame.DetectionHints{FilePaths: []string{"game.exe"}, FolderPaths: []string{"data"}}
	g.LaunchSpecs = map[string]domainGame.LaunchSpec{
		"play": {ExecutablePathRelative: "game.exe"},
		"join": {ExecutablePathRelative: "game.exe"},
	}
	rows := Disassemble(g)
	got, err := rows.GameRow.AssembleWithLaunchSpecRows(rows.AssetRows, rows.LaunchSpecRows, rows.LaunchParamRows, rows.LaunchEnumRows)
	if err != nil {
		t.Fatal(err)
	}
	if got.InstalledFileSize != 1234 || !got.Capabilities.JoiningMultiplayer || got.DetectionHints.FilePaths[0] != "game.exe" || got.LaunchSpecs["play"].ExecutablePathRelative != "game.exe" {
		t.Fatalf("contract data lost: %+v", got)
	}
}
