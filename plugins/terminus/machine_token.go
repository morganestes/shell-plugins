package terminus

import (
	"context"
	"os"
	"path/filepath"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func MachineToken() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.MachineToken,
		DocsURL:       sdk.URL("https://docs.pantheon.io/terminus/install#login-via-machine-token-required"),
		ManagementURL: sdk.URL("https://dashboard.pantheon.io/personal-settings/machine-tokens"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.MachineToken,
				MarkdownDescription: "The token used to authenticate your Pantheon account.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					Length: 45,
					Charset: schema.Charset{
						Uppercase: true,
						Lowercase: true,
						Digits:    true,
						Specific:  []rune{'_', '-'},
					},
				},
			},
		},
		DefaultProvisioner: provision.EnvVars(defaultEnvVarMapping),
		Importer: importer.TryAll(
			importer.TryEnvVarPair(defaultEnvVarMapping),
			TryTerminusTokenCache(),
			TryTerminusConfigFile(),
			importer.TryAllEnvVars(fieldname.MachineToken,
				"PANTHEON_TOKEN",
				"PANTHEON_MACHINE_TOKEN",
				"TERMINUS_MACHINE_TOKEN",
			),
		),
	}
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"TERMINUS_TOKEN": fieldname.MachineToken,
}

type Config struct {
	Token *string `yaml:"token"`
	User  *string `yaml:"user"`
}

type TokenCache struct {
	Token *string `json:"token"`
	Email *string `json:"email"`
	Date  *int    `json:"date"`
}

func (t TokenCache) hasRequiredFields() bool {
	return t.Token != nil && t.Email != nil && t.Date != nil
}

// TryTerminusConfigFile imports a Terminus machine token from ~/.terminus/config.yml.
func TryTerminusConfigFile() sdk.Importer {
	return importer.TryFile("~/.terminus/config.yml", func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var config Config
		if err := contents.ToYAML(&config); err != nil {
			out.AddError(err)
			return
		}

		if config.Token == nil || *config.Token == "" {
			return
		}

		nameHint := ""
		if config.User != nil {
			nameHint = importer.SanitizeNameHint(*config.User)
		}

		out.AddCandidate(sdk.ImportCandidate{
			Fields: map[sdk.FieldName]string{
				fieldname.MachineToken: *config.Token,
			},
			NameHint: nameHint,
		})
	})
}

func TokenCachePath(in sdk.ImportInput) string {
	if envPath, ok := os.LookupEnv("TERMINUS_TOKENS_DIR"); ok && envPath != "" {
		return envPath
	}
	return filepath.Join(in.HomeDir, ".terminus/cache/tokens")
}

// TryTerminusTokenCache imports a machine token from the Terminus cache directory.
//
// Terminus stores cached session tokens under ~/.terminus/cache/tokens, and each
// token file is evaluated separately. If the cache directory is missing, the
// importer simply returns no candidates.
func TryTerminusTokenCache() sdk.Importer {
	return func(ctx context.Context, in sdk.ImportInput, out *sdk.ImportOutput) {
		if _, err := os.Stat(TokenCachePath(in)); os.IsNotExist(err) {
			return
		}

		tokenDir := TokenCachePath(in)
		tokenFiles, err := os.ReadDir(tokenDir)
		if err != nil {
			return
		}

		for _, tokenFile := range tokenFiles {
			if tokenFile.IsDir() {
				continue
			}

			tokenFileName := tokenFile.Name()
			tokenPath := filepath.Join(tokenDir, tokenFileName)

			importer.TryFile(tokenPath, func(
				ctx context.Context,
				contents importer.FileContents,
				in sdk.ImportInput,
				out *sdk.ImportAttempt,
			) {
				var tokenCache TokenCache
				if err := contents.ToJSON(&tokenCache); err != nil {
					out.AddError(err)
					return
				}

				if !tokenCache.hasRequiredFields() || *tokenCache.Token == "" {
					return
				}

				nameHint := tokenFileName
				if tokenCache.Email != nil && *tokenCache.Email != "" {
					nameHint = importer.SanitizeNameHint(*tokenCache.Email)
				}

				out.AddCandidate(sdk.ImportCandidate{
					Fields: map[sdk.FieldName]string{
						fieldname.MachineToken: *tokenCache.Token,
					},
					NameHint: importer.SanitizeNameHint(nameHint),
				})
			})(ctx, in, out)
		}
	}
}
