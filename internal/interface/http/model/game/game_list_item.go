package game

import (
	app "github.com/seternate/go-lanty/internal/application/game"
	model "github.com/seternate/go-lanty/pkg/api/models/game"
)

func NewGameListItem(g app.GameView) model.GameListItem {
	hints := g.DetectionHints
	if hints.FilePaths == nil {
		hints.FilePaths = []string{}
	}
	if hints.FolderPaths == nil {
		hints.FolderPaths = []string{}
	}
	return model.GameListItem{Slug: g.Slug, Name: g.Name, IconHash: g.IconHash, InstalledFileSize: g.InstalledFileSize, DetectionHints: hints, Capabilities: g.Capabilities, CreatedAt: g.CreatedAt}
}
