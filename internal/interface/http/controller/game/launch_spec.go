package game

import (
	"fmt"
	"github.com/gin-gonic/gin"
	errorx "github.com/seternate/go-lanty/internal/interface/http/error"
	model "github.com/seternate/go-lanty/pkg/api/models/game"
	"net/http"
)

// GetLaunchSpec returns the selected client launch specification.
// @Summary Get a game launch specification
// @Tags games
// @Param slug path string true "Slug"
// @Param mode path string true "play, join, or host"
// @Produce json
// @Success 200 {object} gamemodel.LaunchSpec
// @Failure 400 {object} errormodel.Error
// @Failure 404 {object} errormodel.Error
// @Failure 500 {object} errormodel.Error
// @Router /games/{slug}/launch-specs/{mode} [get]
func (ctl *EndpointController) GetLaunchSpec(ctx *gin.Context) {
	mode := ctx.Param("mode")
	if mode != "play" && mode != "join" && mode != "host" {
		errorx.AbortWithError(ctx, errorx.ErrBadRequest("invalid launch mode"))
		return
	}
	g, err := ctl.Service.Query.GetGame(ctx.Param("slug"))
	if err != nil {
		errorx.AbortWithError(ctx, fmt.Errorf("failed to get game: %w", err))
		return
	}
	spec, ok := g.LaunchSpecs[mode]
	if !ok {
		errorx.AbortWithError(ctx, errorx.ErrNotFound("launch specification not found"))
		return
	}
	if spec.Params == nil {
		spec.Params = []model.LaunchParameter{}
	} // replaced below
	for i := range spec.Params {
		if spec.Params[i].EnumValues == nil {
			spec.Params[i].EnumValues = []model.LaunchOption{}
		}
	}
	ctx.JSON(http.StatusOK, spec)
}
