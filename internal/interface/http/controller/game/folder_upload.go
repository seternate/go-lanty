package game

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"

	errorx "github.com/seternate/go-lanty/internal/interface/http/error"
)

func archiveFolderUpload(request *http.Request) (archive *os.File, checksum string, err error) {
	reader, err := request.MultipartReader()
	if err != nil {
		return nil, "", errorx.ErrBadRequest("failed to read folder upload").WithCause(err)
	}

	archive, err = os.CreateTemp("", "lanty-game-folder-*.zip")
	if err != nil {
		return nil, "", fmt.Errorf("failed to create temporary archive: %w", err)
	}
	temporaryArchive := archive
	tempPath := archive.Name()
	keepArchive := false
	defer func() {
		if !keepArchive {
			_ = temporaryArchive.Close()
			_ = os.Remove(tempPath)
		}
	}()

	hasher := sha256.New()
	zipWriter := zip.NewWriter(io.MultiWriter(archive, hasher))
	seenPaths := make(map[string]struct{})
	fileCount := 0

	for {
		part, nextErr := reader.NextPart()
		if errors.Is(nextErr, io.EOF) {
			break
		}
		if nextErr != nil {
			return nil, "", errorx.ErrBadRequest("invalid multipart folder upload").WithCause(nextErr)
		}

		fieldName := part.FormName()
		if !strings.HasPrefix(fieldName, "file:") || part.FileName() == "" {
			_ = part.Close()
			return nil, "", errorx.ErrBadRequest("folder upload must contain file parts with relative paths")
		}

		relativePath, pathErr := url.PathUnescape(strings.TrimPrefix(fieldName, "file:"))
		if pathErr != nil {
			_ = part.Close()
			return nil, "", errorx.ErrBadRequest("invalid folder file path").WithCause(pathErr)
		}
		entryPath, pathErr := cleanArchivePath(relativePath)
		if pathErr != nil {
			_ = part.Close()
			return nil, "", errorx.ErrBadRequest("invalid folder file path: %s", pathErr)
		}
		if _, exists := seenPaths[entryPath]; exists {
			_ = part.Close()
			return nil, "", errorx.ErrBadRequest("duplicate folder file path: %s", entryPath)
		}
		seenPaths[entryPath] = struct{}{}

		entry, createErr := zipWriter.CreateHeader(&zip.FileHeader{Name: entryPath, Method: zip.Deflate})
		if createErr != nil {
			_ = part.Close()
			return nil, "", fmt.Errorf("failed to create ZIP entry %q: %w", entryPath, createErr)
		}
		if _, copyErr := io.Copy(entry, part); copyErr != nil {
			_ = part.Close()
			return nil, "", fmt.Errorf("failed to read folder file %q: %w", entryPath, copyErr)
		}
		if closeErr := part.Close(); closeErr != nil {
			return nil, "", fmt.Errorf("failed to close folder file %q: %w", entryPath, closeErr)
		}
		fileCount++
	}

	if fileCount == 0 {
		return nil, "", errorx.ErrBadRequest("folder upload contains no files")
	}
	if err := zipWriter.Close(); err != nil {
		return nil, "", fmt.Errorf("failed to finish game ZIP archive: %w", err)
	}
	if err := archive.Sync(); err != nil {
		return nil, "", fmt.Errorf("failed to flush game ZIP archive: %w", err)
	}
	if _, err := archive.Seek(0, io.SeekStart); err != nil {
		return nil, "", fmt.Errorf("failed to rewind game ZIP archive: %w", err)
	}

	keepArchive = true
	return archive, base64.StdEncoding.EncodeToString(hasher.Sum(nil)), nil
}

func cleanArchivePath(filePath string) (string, error) {
	filePath = strings.ReplaceAll(filePath, "\\", "/")
	if filePath == "" || strings.ContainsRune(filePath, '\x00') || strings.HasPrefix(filePath, "/") || path.IsAbs(filePath) {
		return "", fmt.Errorf("path must be relative")
	}
	if len(filePath) >= 2 && ((filePath[0] >= 'a' && filePath[0] <= 'z') || (filePath[0] >= 'A' && filePath[0] <= 'Z')) && filePath[1] == ':' {
		return "", fmt.Errorf("path must not contain a drive prefix")
	}
	for _, segment := range strings.Split(filePath, "/") {
		if segment == ".." {
			return "", fmt.Errorf("path must not traverse parent directories")
		}
	}

	filePath = path.Clean(filePath)
	if filePath == "." || filePath == ".." || strings.HasPrefix(filePath, "../") {
		return "", fmt.Errorf("path must name a file inside the selected folder")
	}
	return filePath, nil
}
