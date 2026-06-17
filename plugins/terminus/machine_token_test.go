package terminus

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestMachineTokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, MachineToken().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.MachineToken: "G4yGkAMdYczBroJh8nBh_examplerCXXYebGiPdPJZY3L",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"TERMINUS_TOKEN": "G4yGkAMdYczBroJh8nBh_examplerCXXYebGiPdPJZY3L",
				},
			},
		},
	})
}

func TestMachineTokenImporter(t *testing.T) {
	plugintest.TestImporter(t, MachineToken().Importer, map[string]plugintest.ImportCase{
		"environment": {
			Environment: map[string]string{
				"TERMINUS_TOKEN":         "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
				"PANTHEON_TOKEN":         "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
				"TERMINUS_MACHINE_TOKEN": "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
				"PANTHEON_MACHINE_TOKEN": "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.MachineToken: "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.MachineToken: "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.MachineToken: "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.MachineToken: "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
					},
				},
			},
		},
		"config file": {
			Environment: map[string]string{
				"TERMINUS_TOKEN":         "",
				"PANTHEON_TOKEN":         "",
				"TERMINUS_MACHINE_TOKEN": "",
				"PANTHEON_MACHINE_TOKEN": "",
			},
			Files: map[string]string{
				"~/.terminus/config.yml": plugintest.LoadFixture(t, "config.yml"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.MachineToken: "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
					},
					NameHint: "terminus@example.com",
				},
			},
		},
		"config file without token": {
			Environment: map[string]string{
				"TERMINUS_TOKEN":         "",
				"PANTHEON_TOKEN":         "",
				"TERMINUS_MACHINE_TOKEN": "",
				"PANTHEON_MACHINE_TOKEN": "",
			},
			Files: map[string]string{
				"~/.terminus/config.yml": "user: terminus@example.com\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
		"config file token only": {
			Environment: map[string]string{
				"TERMINUS_TOKEN":         "",
				"PANTHEON_TOKEN":         "",
				"TERMINUS_MACHINE_TOKEN": "",
				"PANTHEON_MACHINE_TOKEN": "",
			},
			Files: map[string]string{
				"~/.terminus/config.yml": "token: G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.MachineToken: "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
					},
				},
			},
		},
		"token cache": {
			Environment: map[string]string{
				"TERMINUS_TOKEN":         "",
				"PANTHEON_TOKEN":         "",
				"TERMINUS_MACHINE_TOKEN": "",
				"PANTHEON_MACHINE_TOKEN": "",
			},
			Files: map[string]string{
				"~/.terminus/cache/tokens/terminus@example.com": plugintest.LoadFixture(t, "terminus@example.com"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.MachineToken: "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
					},
					NameHint: "terminus@example.com",
				},
			},
		},
		"token cache missing fields": {
			Environment: map[string]string{
				"TERMINUS_TOKEN":         "",
				"PANTHEON_TOKEN":         "",
				"TERMINUS_MACHINE_TOKEN": "",
				"PANTHEON_MACHINE_TOKEN": "",
			},
			Files: map[string]string{
				"~/.terminus/cache/tokens/terminus@example.com": `{
					"token": "G4yGkAMdYczBroJh8nBhr_exampleCXXYebGiPdPJZY3L",
					"date": 1710411042
				}`,
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
	})
}
