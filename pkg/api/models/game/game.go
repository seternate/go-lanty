package gamemodel

import (
	"time"
)

type Game struct {
	InstalledFileSize int64                 `json:"installedFileSize"`
	DetectionHints    DetectionHints        `json:"detectionHints"`
	Capabilities      Capabilities          `json:"capabilities"`
	LaunchSpecs       map[string]LaunchSpec `json:"launchSpecs"`
	IconHash          string                `json:"iconHash"`
	BlobHash          string                `json:"blobHash"`
	Slug              string                `json:"slug"`
	Name              string                `json:"name"`
	CreatedAt         time.Time             `json:"createdat"`
}

type UpsertGameRequest struct {
	Slug           string                 `json:"slug"`
	Name           string                 `json:"name"`
	DetectionHints *DetectionHints        `json:"detectionHints"`
	LaunchSpecs    *map[string]LaunchSpec `json:"launchSpecs"`
}

type DetectionHints struct {
	FilePaths   []string `json:"filePaths"`
	FolderPaths []string `json:"folderPaths"`
}

type Capabilities struct {
	JoiningMultiplayer bool `json:"joiningMultiplayer"`
	HostingServer      bool `json:"hostingServer"`
}
