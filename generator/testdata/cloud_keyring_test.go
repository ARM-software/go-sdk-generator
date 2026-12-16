// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ARM-software/golang-utils/utils/filesystem"
	keyringUtils "github.com/ARM-software/golang-utils/utils/keyring"
	"github.com/ARM-software/golang-utils/utils/logs/annotations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/zalando/go-keyring"

	"github.com/example/cloud-keyring-sdk/cli/cmd/cloudkeyring"
	"github.com/example/cloud-keyring-sdk/cli/cmd/config"
)

func TestCloudKeyring(t *testing.T) {
	keyring.MockInit()
	credentials := config.DefaultCredentialsConfiguration()
	credentials.APIKey = "fixture-value"
	credentials.Host = "https://stored.example.com"
	require.NoError(t, keyringUtils.Store(t.Context(), config.App, credentials))
	credentialsCmd.InheritedFlags()
	for _, name := range []string{"show-config", "logger", "logger-file", "annotation", "summary", "summary-file"} {
		assert.Nil(t, credentialsCmd.Flags().Lookup(name))
	}
	for _, name := range []string{"show_config", "logger", "logger_file", "annotation", "summary", "summary_file"} {
		_, err := keyring.Get(config.App, name)
		require.ErrorIs(t, err, keyring.ErrNotFound)
	}

	cloudkeyring.RunWithAnnotationsImplFunc = func(_ context.Context, logger annotations.IAnnotationLogger, cfg *config.RunConfiguration) error {
		assert.Equal(t, credentials.APIKey, cfg.APIKey)
		assert.Equal(t, credentials.Host, cfg.Host)
		assert.Equal(t, "binding-fixture-value", cfg.Service.Token)
		logger.Log("handler called")
		return nil
	}
	t.Cleanup(func() { cloudkeyring.RunWithAnnotationsImplFunc = nil })

	dir := t.TempDir()
	path := filepath.Join(dir, "stdout")
	output, err := os.Create(path)
	require.NoError(t, err)
	stdout := os.Stdout
	os.Stdout = output
	t.Cleanup(func() {
		os.Stdout = stdout
		_ = output.Close()
	})

	rootCmd.SetArgs([]string{"run", "--service-token", "binding-fixture-value", "--logger", "plain", "--show-config"})
	require.NoError(t, rootCmd.Execute())
	require.NoError(t, output.Close())

	content, err := filesystem.ReadFile(path)
	require.NoError(t, err)
	text := string(content)
	assert.Contains(t, text, "command configuration:\n")
	assert.Contains(t, text, "CLOUD_KEYRING_TEST_SHOW_CONFIG=true")
	assert.Contains(t, text, "CLOUD_KEYRING_TEST_LOGGER=plain")
	assert.Contains(t, text, "CLOUD_KEYRING_TEST_API_KEY=*****\n")
	assert.Contains(t, text, "CLOUD_KEYRING_TEST_SERVICE_TOKEN=*****\n")
	assert.Contains(t, text, "handler called\n")
	assert.NotContains(t, text, credentials.APIKey)
	assert.NotContains(t, text, "binding-fixture-value")
}

func TestShowConfigMasksShortAPIKey(t *testing.T) {
	cfg := config.DefaultRunConfiguration()
	cfg.APIKey = "x"
	output, err := cloudkeyring.DetermineCommandConfigurationEnvironmentVariablesForPrinting(t.Context(), config.App, cfg)
	require.NoError(t, err)
	for _, entry := range output {
		if entry.GetKey() == fmt.Sprintf("%s_API_KEY", config.App) {
			require.Equal(t, "*****", entry.GetValue())
			return
		}
	}
	t.Fatal("API key entry missing")
}
