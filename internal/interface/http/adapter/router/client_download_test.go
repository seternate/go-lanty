package router

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestClientDownload(t *testing.T) {
	gin.SetMode(gin.TestMode)
	archive := filepath.Join(t.TempDir(), "client.zip")
	t.Setenv("LANTY_CLIENT_ARCHIVE", archive)
	r := gin.New()
	addClientDownloadRoute(r)

	missing := httptest.NewRecorder()
	r.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/api/v1/client/download", nil))
	require.Equal(t, http.StatusNotFound, missing.Code)

	require.NoError(t, os.WriteFile(archive, []byte("client archive"), 0600))
	response := httptest.NewRecorder()
	r.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/client/download", nil))
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "client archive", response.Body.String())
	require.Contains(t, response.Header().Get("Content-Disposition"), "client.zip")
}
