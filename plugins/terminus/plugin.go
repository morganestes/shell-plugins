package terminus

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/schema"
)

func New() schema.Plugin {
	return schema.Plugin{
		Name: "terminus",
		Platform: schema.PlatformInfo{
			Name:     "Pantheon Terminus",
			Homepage: sdk.URL("https://pantheon.io"),
		},
		Credentials: []schema.CredentialType{
			MachineToken(),
		},
		Executables: []schema.Executable{
			TerminusCLI(),
		},
	}
}
