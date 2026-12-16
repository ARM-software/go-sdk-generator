// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package generator

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"text/template"

	"github.com/stretchr/testify/require"
	"golang.org/x/mod/modfile"

	"github.com/ARM-software/golang-utils/utils/filesystem"
)

// See testdata/json-logger/README.md for the rendered-code fixture lifecycle.
func TestGeneratedJSONLoggerEmitsOnlyJSON(t *testing.T) {
	tmpl, err := template.New("sdk").Funcs(templateFuncMap).ParseFS(fs, "templates/wrapper.cli.go.tmpl", "templates/go.mod.cli.tmpl")
	require.NoError(t, err)

	localFs := filesystem.GetGlobalFileSystem()
	manifest, err := localFs.ReadFile("go.mod")
	require.NoError(t, err)
	generatorModule, err := modfile.Parse("go.mod", manifest, nil)
	require.NoError(t, err)

	data := &DataModel{
		SDK: SDK{Specification: SDKSpecification{
			PackageName:         "json-logger-sdk",
			MainModule:          "jsonlogger",
			CommandLineCommands: &CommandLineCommands{Package: "cli", Functions: []CliFunction{{Name: "Inspect"}}},
		}},
		TargetedGoVersion: generatorModule.Go.Version,
	}
	var rendered strings.Builder
	require.NoError(t, tmpl.ExecuteTemplate(&rendered, "wrapper.cli.go.tmpl", data))

	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "wrappers.go", rendered.String(), 0)
	require.NoError(t, err)

	// Extract the logger so the regression test can compile it without the
	// rest of the CLI.
	const logsModule = "github.com/ARM-software/golang-utils/utils/logs"
	const testifyModule = "github.com/stretchr/testify"
	var source bytes.Buffer
	fmt.Fprintf(&source, "package jsonlogger\nimport %q\n", logsModule)
	for _, declaration := range file.Decls {
		if function, ok := declaration.(*ast.FuncDecl); ok && function.Name.Name == "newJSONLogger" {
			require.NoError(t, format.Node(&source, fileSet, declaration))
			source.WriteString("\n")
		}
	}

	var module strings.Builder
	require.NoError(t, tmpl.ExecuteTemplate(&module, "go.mod.cli.tmpl", data))
	cliModule, err := modfile.Parse("go.mod.cli.tmpl", []byte(module.String()), nil)
	require.NoError(t, err)

	// Use the CLI template's logging pin in an isolated module. Otherwise the Go
	// workspace can select a newer version from another module.
	directory := t.TempDir()
	fixtureModule := fmt.Sprintf("module example.com/jsonlogger\n\ngo %s\n\nrequire (\n\t%s %s\n\t%s %s\n)\n",
		generatorModule.Go.Version,
		logsModule, requiredModuleVersion(t, cliModule, logsModule),
		testifyModule, requiredModuleVersion(t, generatorModule, testifyModule),
	)
	require.NoError(t, localFs.WriteFile(filesystem.FilePathJoin(localFs, directory, "go.mod"), []byte(fixtureModule), 0o600))
	loggerPath := filesystem.FilePathJoin(localFs, directory, "logger.go")
	testPath := filesystem.FilePathJoin(localFs, directory, "logger_test.go")
	fixture, err := localFs.ReadFile("testdata/json-logger/logger_test.go.txt")
	require.NoError(t, err)
	require.NoError(t, localFs.WriteFile(loggerPath, source.Bytes(), 0o600))
	require.NoError(t, localFs.WriteFile(testPath, fixture, 0o600))

	output, err := runGeneratedGoCommand(t.Context(), t, directory, "off", "test", "-mod=mod", "-count=1", "-v", ".")
	require.NoError(t, err, "generated JSON logger regression failed: %s", output)
}

func requiredModuleVersion(t *testing.T, module *modfile.File, modulePath string) string {
	t.Helper()
	for _, dependency := range module.Require {
		if dependency.Mod.Path == modulePath {
			return dependency.Mod.Version
		}
	}
	t.Fatalf("%s does not require %s", module.Module.Mod.Path, modulePath)
	return ""
}
