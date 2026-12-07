package usermodel

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUser_JSON(t *testing.T) {
	t.Run("marshaling", func(t *testing.T) {
		user := User{
			IP:   "192.168.1.1",
			Name: "testuser",
		}

		data, err := json.Marshal(user)
		require.NoError(t, err)

		var jsonMap map[string]interface{}
		err = json.Unmarshal(data, &jsonMap)
		require.NoError(t, err)

		assert.Equal(t, "192.168.1.1", jsonMap["ip"])
		assert.Equal(t, "testuser", jsonMap["name"])
	})

	t.Run("unmarshaling", func(t *testing.T) {
		jsonData := `{"ip":"192.168.1.1","name":"testuser"}`

		var user User
		err := json.Unmarshal([]byte(jsonData), &user)
		require.NoError(t, err)

		assert.Equal(t, "192.168.1.1", user.IP)
		assert.Equal(t, "testuser", user.Name)
	})

	t.Run("round trip", func(t *testing.T) {
		original := User{
			IP:   "10.0.0.1",
			Name: "roundtrip",
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var unmarshaled User
		err = json.Unmarshal(data, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, original.IP, unmarshaled.IP)
		assert.Equal(t, original.Name, unmarshaled.Name)
	})
}

func TestUpsertUserRequest_JSON(t *testing.T) {
	t.Run("marshaling", func(t *testing.T) {
		req := UpsertUserRequest{
			Name: "newuser",
		}

		data, err := json.Marshal(req)
		require.NoError(t, err)

		var jsonMap map[string]interface{}
		err = json.Unmarshal(data, &jsonMap)
		require.NoError(t, err)

		assert.Equal(t, "newuser", jsonMap["name"])
	})

	t.Run("unmarshaling", func(t *testing.T) {
		jsonData := `{"name":"newuser"}`

		var req UpsertUserRequest
		err := json.Unmarshal([]byte(jsonData), &req)
		require.NoError(t, err)

		assert.Equal(t, "newuser", req.Name)
	})

	t.Run("round trip", func(t *testing.T) {
		original := UpsertUserRequest{
			Name: "roundtrip",
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var unmarshaled UpsertUserRequest
		err = json.Unmarshal(data, &unmarshaled)
		require.NoError(t, err)

		assert.Equal(t, original.Name, unmarshaled.Name)
	})
}
