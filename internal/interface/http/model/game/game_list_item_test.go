package game

import (
	"encoding/json"
	"testing"
	"time"

	app "github.com/seternate/go-lanty/internal/application/game"
)

func TestCatalogItemIncludesCreatedAt(t *testing.T) {
	createdAt := time.Date(2026, time.December, 7, 9, 0, 0, 0, time.UTC)
	item := NewGameListItem(app.GameView{CreatedAt: createdAt})
	data, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	var response struct {
		CreatedAt time.Time `json:"createdat"`
	}
	if err := json.Unmarshal(data, &response); err != nil {
		t.Fatal(err)
	}
	if !response.CreatedAt.Equal(createdAt) {
		t.Fatalf("createdat = %v, want %v", response.CreatedAt, createdAt)
	}
}
