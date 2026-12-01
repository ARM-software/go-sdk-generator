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
	rules, err := localFs.ReadFile(filesystem.FilePathJoin(localFs, tmpDir, ".github", "update-go-rules.json"))
	require.NoError(t, err)
	assert.NotContains(t, string(rules), "README.md")

	protected := []byte("custom public owners\n")
	path := filesystem.FilePathJoin(localFs, tmpDir, ".github", "CODEOWNERS")
	require.NoError(t, localFs.WriteFile(path, protected, 0600))

	cfg.ToolVersion = field.ToOptionalString("0.31.1")
	require.NoError(t, Generate(ctx, nil, cfg))

	preserved, err := localFs.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, protected, preserved)
}

func TestAutomationCommitterDefaultsAndOverridesInGeneratedWorkflows(t *testing.T) {
	localFs := filesystem.GetGlobalFileSystem()
	fixture, err := localFs.ReadFile(filesystem.FilePathJoin(localFs, "testdata", "verify.yml"))
	require.NoError(t, err)

	for _, tc := range []struct {
		name                string
		automationCommitter map[string]any
		wantName            string
		wantEmail           string
		invalid             bool
	}{
		{name: "default", wantName: defaultAutomationCommitterName, wantEmail: defaultAutomationCommitterEmail},
		{name: "override", automationCommitter: map[string]any{"name": "Custom Bot", "email": "custom@example.com"}, wantName: "Custom Bot", wantEmail: "custom@example.com"},
		{name: "missing email rejected", automationCommitter: map[string]any{"name": "Custom Bot"}, invalid: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var manifest map[string]any
			require.NoError(t, yamlutils.Unmarshal(fixture, &manifest))
			if tc.automationCommitter != nil {
				manifest["specification"].(map[string]any)["automation_committer"] = tc.automationCommitter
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

			ciPath := filesystem.FilePathJoin(localFs, t.TempDir(), "ci.yml")
			require.NoError(t, populateTemplate(t.Context(), data, ciWorkflowPublicFile, ciPath, nil))
			ciContent, err := localFs.ReadFile(ciPath)
			require.NoError(t, err)
			ciText := strings.ReplaceAll(string(ciContent), "\r\n", "\n")
			assert.Contains(t, ciText, "uses: ARM-software/update-go-action@v1")
			assert.Contains(t, ciText, "          rules: .github/update-go-rules.json")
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
		})
	}
}
