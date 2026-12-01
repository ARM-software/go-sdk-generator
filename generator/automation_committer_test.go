/*
 * Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */
package generator

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/go-sdk-generator/generator/config"
	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	yamlutils "github.com/ARM-software/golang-utils/utils/serialisation/yaml"
)

func TestPublicRepoGeneratesCodeOwners(t *testing.T) {
	localFs := filesystem.GetGlobalFileSystem()
	ctx := context.Background()
	tmpDir := t.TempDir()

	cfg := config.DefaultSDKGeneratorManagerConfiguration()
	cfg.Input = filesystem.FilePathJoin(localFs, "testdata", "verify.yml")
	cfg.Output = tmpDir
	cfg.ToolVersion = field.ToOptionalString("0.31.0")

	require.NoError(t, Generate(ctx, nil, cfg))

	content, err := localFs.ReadFile(filesystem.FilePathJoin(localFs, tmpDir, ".github", "CODEOWNERS"))
	require.NoError(t, err)
	text := strings.ReplaceAll(string(content), "\r\n", "\n")
	assert.NotContains(t, text, "@Arm-Debug/services")
	assert.Contains(t, text, "**/go.mod\n**/go.sum\n**/go.work\n/changes/\ndocs/\nmodule.properties\nCHANGELOG.md\n")
	security, err := localFs.ReadFile(filesystem.FilePathJoin(localFs, tmpDir, "SECURITY.md"))
	require.NoError(t, err)
	assert.Contains(t, string(security), "support@arm.com")
	conduct, err := localFs.ReadFile(filesystem.FilePathJoin(localFs, tmpDir, "CODE_OF_CONDUCT.md"))
	require.NoError(t, err)
	assert.Contains(t, string(conduct), "support@arm.com")

	protected := []byte("custom public owners\n")
	path := filesystem.FilePathJoin(localFs, tmpDir, ".github", "CODEOWNERS")
	require.NoError(t, localFs.WriteFile(path, protected, 0600))

	cfg.ToolVersion = field.ToOptionalString("0.31.1")
	require.NoError(t, Generate(ctx, nil, cfg))

	preserved, err := localFs.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, protected, preserved)
}

func TestAuthoringDefaultsAndOverridesInGeneratedFiles(t *testing.T) {
	localFs := filesystem.GetGlobalFileSystem()
	fixture, err := localFs.ReadFile(filesystem.FilePathJoin(localFs, "testdata", "verify.yml"))
	require.NoError(t, err)

	for _, tc := range []struct {
		name       string
		authoring  map[string]any
		wantOwners []string
		wantName   string
		wantEmail  string
		maintainer string
		contacts   []string
		invalid    bool
	}{
		{name: "default", wantName: defaultAuthoringBotName, wantEmail: defaultAuthoringBotEmail, maintainer: defaultMaintainerName + " <" + defaultMaintainerEmail + ">", contacts: []string{defaultSupportContact}},
		{name: "override", authoring: map[string]any{"codeowners": []string{"@example/team", "@example/reviewers"}, "support_contacts": []string{"security@example.com", "https://example.com/security"}, "maintainers": []map[string]any{{"name": "Package Maintainer", "email": "packages@example.com"}}, "bot": map[string]any{"name": "Custom Bot", "email": "custom@example.com", "slack": "#releng"}, "notes": "extended"}, wantOwners: []string{"@example/team", "@example/reviewers"}, wantName: "Custom Bot", wantEmail: "custom@example.com", maintainer: "Package Maintainer <packages@example.com>", contacts: []string{"security@example.com", "https://example.com/security"}},
		{name: "missing email rejected", authoring: map[string]any{"bot": map[string]any{"name": "Custom Bot"}}, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var manifest map[string]any
			require.NoError(t, yamlutils.Unmarshal(fixture, &manifest))
			if tc.authoring != nil {
				manifest["specification"].(map[string]any)["authoring"] = tc.authoring
			}
			content, err := yamlutils.Marshal(manifest)
			require.NoError(t, err)
			err = validateManifestContent(t.Context(), ".yml", content)
			if tc.invalid {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)

			var sdk SDK
			require.NoError(t, unmarshalManifestContent(".yml", content, &sdk))
			data := &DataModel{SDK: sdk, ToolVersion: "0.31.0", TargetedGoVersion: "1.27.3", ManifestFileName: "generate.yml"}

			codeOwnersPath := filesystem.FilePathJoin(localFs, t.TempDir(), "CODEOWNERS")
			require.NoError(t, populateTemplate(t.Context(), data, codeOwnersFile, codeOwnersPath, nil))
			codeOwnersContent, err := localFs.ReadFile(codeOwnersPath)
			require.NoError(t, err)
			codeOwnersText := strings.ReplaceAll(string(codeOwnersContent), "\r\n", "\n")
			for _, owner := range tc.wantOwners {
				assert.Contains(t, codeOwnersText, owner)
			}
			if len(tc.wantOwners) == 0 {
				assert.NotContains(t, codeOwnersText, "*    @")
			}

			ciPath := filesystem.FilePathJoin(localFs, t.TempDir(), "ci.yml")
			require.NoError(t, populateTemplate(t.Context(), data, ciWorkflowPublicFile, ciPath, nil))
			ciContent, err := localFs.ReadFile(ciPath)
			require.NoError(t, err)
			ciText := strings.ReplaceAll(string(ciContent), "\r\n", "\n")
			assert.Contains(t, ciText, "uses: ARM-software/update-go-action@v1")
			assert.Contains(t, ciText, "          no-commit: true")
			assert.Contains(t, ciText, "          commit_user_name: \""+tc.wantName+"\"")
			assert.Contains(t, ciText, "          commit_user_email: \""+tc.wantEmail+"\"")

			upgradePath := filesystem.FilePathJoin(localFs, t.TempDir(), "upgrade-generator.yml")
			require.NoError(t, populateTemplate(t.Context(), data, upgradeGeneratorWorkflowFile, upgradePath, nil))
			upgradeContent, err := localFs.ReadFile(upgradePath)
			require.NoError(t, err)
			upgradeText := strings.ReplaceAll(string(upgradeContent), "\r\n", "\n")
			assert.Contains(t, upgradeText, "git config user.name \""+tc.wantName+"\"")
			assert.Contains(t, upgradeText, "git config user.email \""+tc.wantEmail+"\"")
			assert.Contains(t, upgradeText, "          committer: \""+tc.wantName+" <"+tc.wantEmail+">\"")
			assert.Contains(t, upgradeText, "          author: \""+tc.wantName+" <"+tc.wantEmail+">\"")

			securityPath := filesystem.FilePathJoin(localFs, t.TempDir(), "SECURITY.md")
			require.NoError(t, populateTemplate(t.Context(), data, securityFile, securityPath, nil))
			securityContent, err := localFs.ReadFile(securityPath)
			require.NoError(t, err)
			securityText := strings.ReplaceAll(string(securityContent), "\r\n", "\n")
			for _, contact := range tc.contacts {
				assert.Contains(t, securityText, contact)
			}

			conductPath := filesystem.FilePathJoin(localFs, t.TempDir(), "CODE_OF_CONDUCT.md")
			require.NoError(t, populateTemplate(t.Context(), data, codeOfConductFile, conductPath, nil))
			conductContent, err := localFs.ReadFile(conductPath)
			require.NoError(t, err)
			conductText := strings.ReplaceAll(string(conductContent), "\r\n", "\n")
			for _, contact := range tc.contacts {
				assert.Contains(t, conductText, contact)
			}

			goreleaserPath := filesystem.FilePathJoin(localFs, t.TempDir(), "goreleaser.yml")
			require.NoError(t, populateTemplate(t.Context(), data, goreleaserFile, goreleaserPath, nil))
			goreleaserContent, err := localFs.ReadFile(goreleaserPath)
			require.NoError(t, err)
			assert.Contains(t, string(goreleaserContent), "maintainer: "+tc.maintainer)
		})
	}
}
