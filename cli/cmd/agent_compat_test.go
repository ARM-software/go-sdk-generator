// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package cmd

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAgentInstallLegacyFlagParity(t *testing.T) {
	installed := func(args ...string) map[string]string {
		t.Helper()
		t.Chdir(t.TempDir())
		rootCmd.SetArgs(args)
		t.Cleanup(func() { rootCmd.SetArgs(nil) })
		require.NoError(t, rootCmd.ExecuteContext(t.Context()))

		skillsDir := filepath.Join(".agents", "skills")
		files := map[string]string{}
		require.NoError(t, filepath.WalkDir(skillsDir, func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() {
				return err
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files[filepath.ToSlash(path)] = string(data)
			return nil
		}))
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
