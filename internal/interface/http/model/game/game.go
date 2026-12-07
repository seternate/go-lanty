package game

import (
	appGameSrv "github.com/seternate/go-lanty/internal/application/game"
	apimodel "github.com/seternate/go-lanty/pkg/api/models/game"
)

func NewGame(gameView *appGameSrv.GameView) *apimodel.Game {
	return &apimodel.Game{
		InstalledFileSize: gameView.InstalledFileSize, DetectionHints: gameView.DetectionHints, Capabilities: gameView.Capabilities, LaunchSpecs: gameView.LaunchSpecs, IconHash: gameView.IconHash, BlobHash: gameView.BlobHash,
		Slug:      gameView.Slug,
		Name:      gameView.Name,
		CreatedAt: gameView.CreatedAt,
	}
}

func ToCommand(req *apimodel.UpsertGameRequest, slug string) appGameSrv.UpsertGameCommand {
	return appGameSrv.UpsertGameCommand{
		Slug:           slug,
		NewSlug:        req.Slug,
		DetectionHints: req.DetectionHints, LaunchSpecs: req.LaunchSpecs,
		Name: req.Name,
	}
}
