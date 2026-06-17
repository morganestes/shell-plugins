package terminus

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func NeedsAuth_NotSelfCommands() sdk.NeedsAuthentication {
	return needsauth.IfAll(
		needsauth.NotWhenContainsArgs("self:clear-cache"),
		needsauth.NotWhenContainsArgs("self:cc"),
		needsauth.NotWhenContainsArgs("self:config:dump"),
		needsauth.NotWhenContainsArgs("self:console"),
		needsauth.NotWhenContainsArgs("self:info"),
		needsauth.NotWhenContainsArgs("self:plugin:add"),
		needsauth.NotWhenContainsArgs("self:plugin:create"),
		needsauth.NotWhenContainsArgs("self:plugin:delete"),
		needsauth.NotWhenContainsArgs("self:plugin:find"),
		needsauth.NotWhenContainsArgs("self:plugin:install"),
		needsauth.NotWhenContainsArgs("self:plugin:locate"),
		needsauth.NotWhenContainsArgs("self:plugin:list"),
		needsauth.NotWhenContainsArgs("self:plugin:migrate"),
		needsauth.NotWhenContainsArgs("self:plugin:refresh"),
		needsauth.NotWhenContainsArgs("self:plugin:reload"),
		needsauth.NotWhenContainsArgs("self:plugin:remove"),
		needsauth.NotWhenContainsArgs("self:plugin:rm"),
		needsauth.NotWhenContainsArgs("self:plugin:search"),
		needsauth.NotWhenContainsArgs("self:plugin:update"),
		needsauth.NotWhenContainsArgs("self:plugin:upgrade"),
		needsauth.NotWhenContainsArgs("self:plugin:new"),
		needsauth.NotWhenContainsArgs("self:update"),
		needsauth.NotWhenContainsArgs("self-update"),
		needsauth.NotWhenContainsArgs("plugin:add"),
		needsauth.NotWhenContainsArgs("plugin:create"),
		needsauth.NotWhenContainsArgs("plugin:delete"),
		needsauth.NotWhenContainsArgs("plugin:find"),
		needsauth.NotWhenContainsArgs("plugin:install"),
		needsauth.NotWhenContainsArgs("plugin:locate"),
		needsauth.NotWhenContainsArgs("plugin:list"),
		needsauth.NotWhenContainsArgs("plugin:migrate"),
		needsauth.NotWhenContainsArgs("plugin:refresh"),
		needsauth.NotWhenContainsArgs("plugin:reload"),
		needsauth.NotWhenContainsArgs("plugin:remove"),
		needsauth.NotWhenContainsArgs("plugin:rm"),
		needsauth.NotWhenContainsArgs("plugin:search"),
		needsauth.NotWhenContainsArgs("plugin:update"),
		needsauth.NotWhenContainsArgs("plugin:upgrade"),
		needsauth.NotWhenContainsArgs("plugin:new"),
		needsauth.NotWhenContainsArgs("plugin:up"),
		needsauth.NotWhenContainsArgs("plugins"),
		needsauth.NotWhenContainsArgs("plugin:show"),
		needsauth.NotWhenContainsArgs("update"),
	)
}

func NeedsAuth_NotAuthCommands() sdk.NeedsAuthentication {
	return needsauth.IfAll(
		needsauth.NotWhenContainsArgs("auth:whoami"),
		needsauth.NotWhenContainsArgs("whoami"),
		needsauth.NotWhenContainsArgs("auth:logout"),
		needsauth.NotWhenContainsArgs("logout"),
	)
}

func NeedsAuth_NotArtCommands() sdk.NeedsAuthentication {
	return needsauth.IfAll(
		needsauth.NotWhenContainsArgs("art"),
		needsauth.NotWhenContainsArgs("art:list"),
	)
}

func NeedsAuth_AuthCommands() sdk.NeedsAuthentication {
	return needsauth.IfAll(
		needsauth.ForCommand("auth:login"),
		needsauth.ForCommand("login"),
	)
}

func TerminusCLI() schema.Executable {
	return schema.Executable{
		Name:    "Pantheon Terminus CLI",
		Runs:    []string{"terminus"},
		DocsURL: sdk.URL("https://docs.pantheon.io/terminus"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsauth.NotWithoutArgs(),
			needsauth.NotWhenContainsArgs("list"),
			needsauth.NotWhenContainsArgs("completion"),
			NeedsAuth_NotArtCommands(),
			NeedsAuth_NotSelfCommands(),
			NeedsAuth_NotAuthCommands(),
			needsauth.IfAny(
				NeedsAuth_AuthCommands(),
			),
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.MachineToken,
			},
		},
	}
}
