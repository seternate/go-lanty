package game

import model "github.com/seternate/go-lanty/pkg/api/models/game"

type Capabilities = model.Capabilities

func CapabilitiesFromLaunchSpecs(specs map[string]LaunchSpec) Capabilities {
	_, joining := specs["join"]
	_, hosting := specs["host"]
	return Capabilities{JoiningMultiplayer: joining, HostingServer: hosting}
}
