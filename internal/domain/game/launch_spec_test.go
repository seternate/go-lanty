package game

import (
	model "github.com/seternate/go-lanty/pkg/api/models/game"
	"github.com/stretchr/testify/require"
	"testing"
)

func TestValidateLaunchSpecs(t *testing.T) {
	spec := LaunchSpec{ExecutablePathRelative: "bin/game.exe", Params: []model.LaunchParameter{{Type: "enum", Name: "Connect", Required: true, Enabled: true}}}
	require.NoError(t, ValidateLaunchSpecs(map[string]LaunchSpec{"join": spec}))
	require.Error(t, ValidateLaunchSpecs(map[string]LaunchSpec{"invalid": spec}))
	spec.ExecutablePathRelative = "../outside.exe"
	require.Error(t, ValidateLaunchSpecs(map[string]LaunchSpec{"join": spec}))
	spec.ExecutablePathRelative = "game.exe"
	spec.Params[0].Enabled = false
	require.Error(t, ValidateLaunchSpecs(map[string]LaunchSpec{"join": spec}))
}

func TestValidateLaunchSpecsRejectsReversedBoundsWhenDisabled(t *testing.T) {
	minInt, maxInt := int64(10), int64(1)
	minFloat, maxFloat := 10.0, 1.0
	for _, param := range []model.LaunchParameter{
		{Type: "int", Name: "integer", MinInt: &minInt, MaxInt: &maxInt},
		{Type: "float", Name: "float", MinFloat: &minFloat, MaxFloat: &maxFloat},
	} {
		spec := LaunchSpec{ExecutablePathRelative: "game.exe", Params: []model.LaunchParameter{param}}
		require.Error(t, ValidateLaunchSpecs(map[string]LaunchSpec{"play": spec}))
	}
}
