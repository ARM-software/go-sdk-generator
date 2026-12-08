/*
 * Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */
package generator

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os/exec"
	"strings"
	"testing"
	"text/template"

	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/stretchr/testify/require"
)

// See testdata/json-logger/README.md for the rendered-code fixture lifecycle.
func TestGeneratedJSONLoggerEmitsOnlyJSON(t *testing.T) {
	tmpl, err := template.New("sdk").Funcs(templateFuncMap).ParseFS(fs, "templates/wrapper.cli.go.tmpl", "templates/go.mod.cli.tmpl")
	require.NoError(t, err)

	data := &DataModel{SDK: SDK{Specification: SDKSpecification{
		PackageName:         "json-logger-sdk",
		MainModule:          "jsonlogger",
		CommandLineCommands: &CommandLineCommands{Functions: []CliFunction{{Name: "Inspect"}}},
	}}}
	var rendered strings.Builder
	require.NoError(t, tmpl.ExecuteTemplate(&rendered, "wrapper.cli.go.tmpl", data))

	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "wrappers.go", rendered.String(), 0)
	require.NoError(t, err)

	// Compile the rendered JSON logger independently of unrelated CLI helpers,
	// using this module's pinned dependencies in Go's file-list test mode.
	var source bytes.Buffer
	source.WriteString("package jsonlogger\nimport \"github.com/ARM-software/golang-utils/utils/logs\"\n")
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Name.Name == "newJSONLogger" {
			require.NoError(t, format.Node(&source, fileSet, declaration))
			source.WriteString("\n")
		}
	}

	localFs := filesystem.GetGlobalFileSystem()
	var module strings.Builder
	require.NoError(t, tmpl.ExecuteTemplate(&module, "go.mod.cli.tmpl", data))
	manifest, err := localFs.ReadFile("go.mod")
	require.NoError(t, err)
	loggingDependency := ""
	for _, line := range strings.Split(string(manifest), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "github.com/ARM-software/golang-utils/utils/logs" {
			loggingDependency = strings.Join(fields[:2], " ")
			break
		}
	}
	require.NotEmpty(t, loggingDependency)
	require.Contains(t, module.String(), loggingDependency, "generated CLIs need the same structured-logging API")
	directory := t.TempDir()
	loggerPath := filesystem.FilePathJoin(localFs, directory, "logger.go")
	testPath := filesystem.FilePathJoin(localFs, directory, "logger_test.go")
	fixture, err := localFs.ReadFile("testdata/json-logger/logger_test.go.txt")
	require.NoError(t, err)
	require.NoError(t, localFs.WriteFile(loggerPath, source.Bytes(), 0o600))
	require.NoError(t, localFs.WriteFile(testPath, fixture, 0o600))

	command := exec.CommandContext(t.Context(), "go", "test", "-count=1", "-v", loggerPath, testPath) //nolint:gosec // Fixed executable and arguments derived only from rendered test fixtures.
	output, err := command.CombinedOutput()
	require.NoError(t, err, "generated JSON logger regression failed: %s", output)
}
