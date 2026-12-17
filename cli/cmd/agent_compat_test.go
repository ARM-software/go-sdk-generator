// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package cmd

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestAgentInstallLegacyFlagParity(t *testing.T) {
	installed := func(args ...string) map[string]string {
		t.Helper()
		project := t.TempDir()
		t.Chdir(project)
		rootCmd.SetArgs(args)
		t.Cleanup(func() { rootCmd.SetArgs(nil) })
		require.NoError(t, rootCmd.ExecuteContext(t.Context()))

		projectFS, err := filesystem.NewOsBasePathFs(project)
		require.NoError(t, err)
		defer func() { require.NoError(t, projectFS.Close()) }()

		paths, err := projectFS.LsRecursive(t.Context(), ".agents/skills", false)
		require.NoError(t, err)
		files := make(map[string]string, len(paths))
		for _, path := range paths {
			data, err := projectFS.ReadFileWithContext(t.Context(), path)
			require.NoError(t, err)
			files[filesystem.FilePathToSlash(projectFS, path)] = string(data)
		}
		return files
	}

	legacyFlag := builtInAgentCmd.Flags().Lookup("init")
	t.Cleanup(func() {
		_ = legacyFlag.Value.Set("false")
		legacyFlag.Changed = false
	})
	current := installed("agent", "install")
	assert.Contains(t, current, ".agents/skills/manage-go-sdk-generator-agent-skills/SKILL.md")
	assert.Contains(t, current, ".agents/skills/manifest-authoring/SKILL.md")
	assert.NotContains(t, current, ".agents/skills/change-manifest-schema/SKILL.md")
	assert.Equal(t, current, installed("agent", "--init"))
}
