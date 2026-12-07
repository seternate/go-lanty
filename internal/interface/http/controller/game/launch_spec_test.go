package game

import (
	"github.com/gin-gonic/gin"
	app "github.com/seternate/go-lanty/internal/application/game"
	model "github.com/seternate/go-lanty/pkg/api/models/game"
	"github.com/stretchr/testify/require"
	"net/http"
	"net/http/httptest"
	"testing"
)

type queryStub struct {
	app.QueryService
	view *app.GameView
}

func (s queryStub) GetGame(string) (*app.GameView, error) { return s.view, nil }
func TestLaunchSpec(t *testing.T) {
	gin.SetMode(gin.TestMode)
	ctl := EndpointController{Service: &app.Service{Query: queryStub{view: &app.GameView{LaunchSpecs: map[string]model.LaunchSpec{"play": {ExecutablePathRelative: "game.exe"}}}}}}
	for _, tc := range []struct {
		mode   string
		status int
		body   string
	}{{"play", 200, `"params":[]`}, {"host", 404, ""}, {"bad", 400, ""}} {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Params = gin.Params{{Key: "slug", Value: "game"}, {Key: "mode", Value: tc.mode}}
		ctl.GetLaunchSpec(c)
		if tc.status == http.StatusOK {
			require.Equal(t, tc.status, w.Code)
			require.Contains(t, w.Body.String(), tc.body)
		} else {
			require.True(t, c.IsAborted())
			require.Len(t, c.Errors, 1)
		}
	}
}
