package game

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
	appGameSrv "github.com/seternate/go-lanty/internal/application/game"
	domainGame "github.com/seternate/go-lanty/internal/domain/game"
	"github.com/seternate/go-lanty/internal/interface/http/adapter/header"
	errorx "github.com/seternate/go-lanty/internal/interface/http/error"
	errormodel "github.com/seternate/go-lanty/pkg/api/models/error"
)

var _ = errormodel.Error{}

// @Summary Get a Games blob
// @Description Get the blob for a Game
// @Tags games
// @Param slug path string true "Slug"
// @Produce application/octet-stream, application/json
// @Success 200 {file} file "Blob binary data"
// @Header 200 {string} Content-Digest "Checksum (RFC 9530: algorithm=base64_checksum)"
// @Failure 404 {object} errormodel.Error
// @Failure 500 {object} errormodel.Error
// @Router /games/{slug}/blob [get]
func (ctl *EndpointController) GetBlob(ctx *gin.Context) {
	slug := ctx.Param("slug")

	assetContent, err := ctl.Service.Query.FetchBlob(slug)
	if err != nil {
		errorx.AbortWithError(ctx, fmt.Errorf("failed to fetch blob: %w", err))
		return
	}
	defer assetContent.Data.Close()

	digestHeader, err := header.EncodeContentDigestHeader(assetContent.Algorithm, assetContent.Checksum)
	if err != nil {
		errorx.AbortWithError(ctx, fmt.Errorf("failed to encode content-digest header: %w", err))
		return
	}

	ctx.DataFromReader(http.StatusOK, int64(assetContent.Size), assetContent.MimeType, assetContent.Data, map[string]string{
		"Content-Digest": digestHeader,
	})
}

// @Summary Update a Games blob
// @Description Updates a Games blob from either a raw ZIP archive or a selected folder.
// @Description Folder uploads use multipart/form-data with file parts named "file:<URL-escaped relative path>"; the server packages them into a ZIP archive.
// @Description Content-Digest is optional for raw ZIP uploads; when omitted, the server calculates SHA-256 while saving the archive.
// @Tags games
// @Param slug path string true "Slug"
// @Param Content-Digest header string false "Optional checksum (RFC 9530: algorithm=base64_checksum); omitted raw ZIP checksums are calculated by the server"
// @Param request body string false "ZIP archive binary data"
// @Param file formData file false "Folder file; include its URL-escaped relative path in the multipart field name"
// @Accept application/octet-stream, multipart/form-data
// @Produce json
// @Success 201 "Blob created"
// @Success 202 "Blob updated"
// @Failure 400 {object} errormodel.Error
// @Failure 404 {object} errormodel.Error
// @Failure 500 {object} errormodel.Error
// @Router /games/{slug}/blob [put]
func (ctl *EndpointController) PutBlob(ctx *gin.Context) {
	slug := ctx.Param("slug")

	contentType := ctx.GetHeader("Content-Type")
	algorithm, checksum := "sha-256", ""
	var data io.Reader = ctx.Request.Body
	var archive *os.File
	if strings.HasPrefix(strings.ToLower(contentType), "multipart/form-data") {
		var err error
		archive, checksum, err = archiveFolderUpload(ctx.Request)
		if err != nil {
			errorx.AbortWithError(ctx, fmt.Errorf("failed to package uploaded game folder: %w", err))
			return
		}
		defer func() {
			_ = archive.Close()
			_ = os.Remove(archive.Name())
		}()
		algorithm = "sha-256"
		data = archive
	} else {
		digestHeader := ctx.GetHeader("Content-Digest")
		if digestHeader != "" {
			var err error
			algorithm, checksum, err = header.DecodeContentDigestHeader(digestHeader)
			if err != nil {
				errorx.AbortWithError(ctx, errorx.ErrBadRequest("invalid Content-Digest header").WithCause(err))
				return
			}
		}
	}

	created, err := ctl.Service.Command.StoreNewAsset(
		appGameSrv.StoreNewAssetCommand{
			Slug:      slug,
			Role:      domainGame.GAME_ASSET_ROLE_BLOB,
			Checksum:  checksum,
			Algorithm: algorithm,
			Data:      data,
		},
	)
	if err != nil {
		errorx.AbortWithError(ctx, fmt.Errorf("failed to store new asset: %w", err))
		return
	}

	if created {
		ctx.Status(http.StatusCreated)
		return
	}
	ctx.Status(http.StatusAccepted)
}
