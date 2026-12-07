package game

import (
	"io"
	"time"

	"github.com/seternate/go-lanty/internal/domain/game"
)

type CommandService interface {
	UpsertGame(cmd UpsertGameCommand) (*game.Game, bool, error)
	DeleteGame(slug string) error
	StoreNewAsset(cmd StoreNewAssetCommand) (bool, error)
}

type UpsertGameCommand struct {
	Slug              string
	NewSlug           string
	Name              string
	DetectionHints    *game.DetectionHints
	LaunchSpecs       *map[string]game.LaunchSpec
}

type StoreNewAssetCommand struct {
	Slug      string
	Role      game.GameAssetRole
	Checksum  string
	Algorithm string
	Data      io.Reader
}

type QueryService interface {
	GetGames() (GamesView, error)
	GetGame(slug string) (*GameView, error)
	FetchIcon(slug string) (*AssetContent, error)
	FetchBlob(slug string) (*AssetContent, error)
}

type GameView struct {
	InstalledFileSize int64
	DetectionHints    game.DetectionHints
	Capabilities      game.Capabilities
	LaunchSpecs       map[string]game.LaunchSpec
	IconHash          string
	BlobHash          string
	Slug              string
	Name              string
	CreatedAt         time.Time
}

type GamesView []GameView

type AssetContent struct {
	Size      uint64
	Checksum  string
	Algorithm string
	MimeType  string
	Data      io.ReadCloser
}

type Service struct {
	Query   QueryService
	Command CommandService
}

func NewService(query QueryService, command CommandService) *Service {
	return &Service{
		Query:   query,
		Command: command,
	}
}
