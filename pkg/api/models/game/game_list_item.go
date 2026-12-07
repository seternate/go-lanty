package gamemodel

import "time"

type GameListItem struct {
	Slug              string         `json:"slug"`
	Name              string         `json:"name"`
	IconHash          string         `json:"iconHash"`
	InstalledFileSize int64          `json:"installedFileSize"`
	DetectionHints    DetectionHints `json:"detectionHints"`
	Capabilities      Capabilities   `json:"capabilities"`
	CreatedAt         time.Time      `json:"createdat"`
}
