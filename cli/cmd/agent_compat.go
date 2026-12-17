// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package cmd

import "github.com/spf13/cobra"

func init() {
	// Keep the generator's legacy `agent --init` spelling working by
	// delegating to `agent install` with the same command context.
	legacyInit := builtInAgentCmd.Flags().Bool("init", false, "Install skills into .agents/skills")
	builtInAgentCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if !*legacyInit {
			return cmd.Help()
		}
		previousContext := builtInAgentInitCmd.Context()
		builtInAgentInitCmd.SetContext(cmd.Context())
		defer builtInAgentInitCmd.SetContext(previousContext)
		return builtInAgentInitCmd.RunE(builtInAgentInitCmd, args)
	}
}
