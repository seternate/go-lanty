package game

type GameRepository interface {
	GetGame(slug string) (*Game, error)
	SaveGame(*Game, ...string) error
	DeleteGame(slug string) error
}
