// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package generator

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sigs.k8s.io/yaml"

	"github.com/ARM-software/go-sdk-generator/generator/config"
	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/filesystem"
)

func TestNormaliseSkillNames(t *testing.T) {
	for _, binary := range []string{"tool", "My_Tool.EXE", "a--b", strings.Repeat("long-", 25)} {
		for _, name := range []string{runSkillName(binary), installSkillName(binary), agentCommandsSkillName(binary), githubActionSkillName(binary)} {
			assert.LessOrEqual(t, len(name), 64)
			assert.Regexp(t, `^[a-z0-9]+(-[a-z0-9]+)*$`, name)
		}
	}
	assert.NotEqual(t, runSkillName(strings.Repeat("a", 80)), runSkillName(strings.Repeat("a", 79)+"b"))
}

func TestManifestAgentSkills(t *testing.T) {
	const manifest = `specification:
  package_name: example
  main_module: example
  interface:
    methods: []
  global_configuration: []
`
	const cli = `  command_line_commands:
    functions: []
`
	require.Error(t, validateManifestContent(t.Context(), ".yml", []byte(fmt.Sprintf("%s  skills: {}\n", manifest))))
	require.Error(t, validateManifestContent(t.Context(), ".yml", []byte(fmt.Sprintf("%s%s  skills:\n    source_path: ../skills\n", manifest, cli))))

	content := []byte(fmt.Sprintf("%s%s  skills: {}\n", manifest, cli))
	require.NoError(t, validateManifestContent(t.Context(), ".yml", content))
	var sdk SDK
	require.NoError(t, unmarshalManifestContent(".yml", content, &sdk))
	require.NotNil(t, sdk.Specification.Skills)
	assert.False(t, sdk.Specification.Skills.Embed)
	assert.Equal(t, ".agents/skills", sdk.Specification.Skills.SourcePath)
	require.NoError(t, sdk.Specification.ValidateSkills())

	sdk.Specification.Skills.SourcePath = "../skills"
	require.ErrorContains(t, sdk.Specification.ValidateSkills(), "source_path")
	sdk.Specification.Skills.SourcePath = ""
	require.NoError(t, sdk.Specification.ValidateSkills())
	sdk.Specification.CommandLineCommands = nil
	require.ErrorContains(t, sdk.Specification.ValidateSkills(), "requires command_line_commands")
	sdk.Specification.CommandLineCommands = &CommandLineCommands{}
	require.NoError(t, sdk.Specification.ValidateSkills())
}

func TestGenerateEmbeddedAgentSkills(t *testing.T) {
	const manifest = `specification:
  package_name: example
  main_module: example
  name: Example
  description: Example project with embedded skills.
  licence: Apache-2.0
  conf_file: settings.yml
  interface:
    methods: []
  global_configuration: []
  command_line_commands:
    package: tools
    binary: example
    description: Example CLI.
    no_actions: true
    functions:
      - name: Inspect
        description: Inspect the example project.
        configuration: []
  skills:
    embed: true
    source_path: docs/skills
`
	cfg := config.DefaultSDKGeneratorManagerConfiguration()
	localFS := filesystem.GetGlobalFileSystem()
	cfg.Input = filesystem.FilePathJoin(localFS, t.TempDir(), "generate.yml")
	cfg.Output = t.TempDir()
	require.NoError(t, localFS.WriteFile(cfg.Input, []byte(manifest), 0o600))
	require.NoError(t, Generate(t.Context(), nil, cfg))

	cliDir := filesystem.FilePathJoin(localFS, cfg.Output, "tools")
	command, err := localFS.ReadFile(filesystem.FilePathJoin(localFS, cliDir, "cmd", "agent.skills.go"))
	require.NoError(t, err)
	assert.Contains(t, string(command), "var builtInAgentCmd = &cobra.Command")
	assert.Contains(t, string(command), "builtInAgentCmd.AddCommand(")
	assert.Contains(t, string(command), `"follow-symlinks"`)
	assert.Contains(t, string(command), `agentconfig.EnvironmentPrefix + "_FOLLOW_SYMLINKS"`)
	assert.Equal(t, 7, strings.Count(string(command), `configUtils.BindFlagToEnv(viperSession, agentconfig.EnvironmentPrefix, "follow_symlinks", cmd.Flags().Lookup(agentFollowSymlinksFlag))`))
	assert.Contains(t, string(command), "skills.FollowSymlink()")
	assert.Contains(t, string(command), "skills.DoNotFollowSymlink()")
	assert.Contains(t, string(command), "agents.Install(ctx, false, discovery)")
	assert.Contains(t, string(command), "agents.Symlink(ctx, discovery)")
	assert.Contains(t, string(command), "agents.SyncProject(ctx, discovery)")
	assert.Contains(t, string(command), "agents.Remove(ctx, cfg.Name)")
	assert.Equal(t, 8, strings.Count(string(command), "configUtils.WithViperSession(viperSession)"))
	assert.Equal(t, 8, strings.Count(string(command), "configUtils.LoadUsing(&cfg, cfgLoadOptions...)"))
	assert.Equal(t, 8, strings.Count(string(command), "configUtils.WithConfigFile(confFile)"))
	assert.NotContains(t, string(command), "os.LookupEnv")
	assert.NotContains(t, string(command), "runAgentAction")
	skillPath := ".agents/skills/manage-example-agent-skills/SKILL.md"
	skill, err := localFS.ReadFile(filepath.Join(cfg.Output, filepath.FromSlash(skillPath)))
	require.NoError(t, err)
	assert.Contains(t, string(skill), `scope: "tool"`)
	assert.Contains(t, string(skill), "EXAMPLE_AGENT_FOLLOW_SYMLINKS")
	for _, use := range []string{"install", "list", "copy", "symlink", "sync", "prompt", "render NAME", "remove NAME"} {
		assert.Regexp(t, fmt.Sprintf(`Use:\s+%q`, use), string(command))
		assert.Contains(t, string(skill), "`example agent "+use+"`")
	}
	packaging, err := localFS.ReadFile(filepath.Join(cfg.Output, ".goreleaser.yml"))
	require.NoError(t, err)
	assert.Contains(t, string(packaging), "src: ./"+skillPath)
	registration, err := localFS.ReadFile(filesystem.FilePathJoin(localFS, cliDir, "cmd", "example.go"))
	require.NoError(t, err)
	assert.Contains(t, string(registration), "rootCmd.AddCommand(builtInAgentCmd)")

	agentConfig, err := localFS.ReadFile(filesystem.FilePathJoin(localFS, cliDir, "cmd", "config", "agentconfig", "config.go"))
	require.NoError(t, err)
	assert.Contains(t, string(agentConfig), `const EnvironmentPrefix = "EXAMPLE_AGENT"`)
	for _, name := range []string{"Init", "List", "Copy", "Symlink", "Prompt", "Render", "Remove", "Sync", "EmbedSync"} {
		assert.Contains(t, string(agentConfig), "type "+name+"Configuration struct")
		if name != "EmbedSync" {
			assert.Contains(t, string(command), "configUtils.WithDefaultConfiguration(agentconfig.Default"+name+"Configuration())")
		}
	}
	assert.Regexp(t, `SourcePath:\s+"../../../docs/skills"`, string(agentConfig))
	assert.Contains(t, string(agentConfig), "validation.Field(&cfg.SourcePath, validationUtils.Required)")
	assert.Contains(t, string(agentConfig), "validation.Field(&cfg.Destination, validationUtils.Required)")
	rootCommand, err := localFS.ReadFile(filesystem.FilePathJoin(localFS, cliDir, "cmd", "root.go"))
	require.NoError(t, err)
	assert.Contains(t, string(rootCommand), "cliutil.AddInterruptHandlerToContext")
	assert.FileExists(t, filesystem.FilePathJoin(localFS, cliDir, "cliutil", "interrupt.go"))

	agentsDir := filesystem.FilePathJoin(localFS, cliDir, "internal", "agents")
	helper, err := localFS.ReadFile(filesystem.FilePathJoin(localFS, agentsDir, "skills.go"))
	require.NoError(t, err)
	assert.Contains(t, string(helper), `//go:generate go run ./.sync`)
	assert.Contains(t, string(helper), "//go:embed all:skills")
	assert.NotContains(t, string(helper), "type Registry struct")
	assert.Contains(t, string(helper), "func SyncSkills(ctx context.Context, fs filesystem.FS, source, destination string) error")
	assert.Contains(t, string(helper), "skills.SyncSkills(ctx, fs, source, fs, parent,")
	sync, err := localFS.ReadFile(filesystem.FilePathJoin(localFS, agentsDir, ".sync", "main.go"))
	require.NoError(t, err)
	assert.Contains(t, string(sync), "cliutil.AddInterruptHandlerToContext")
	assert.Contains(t, string(sync), "configUtils.WithViperSession(viperSession)")
	assert.Contains(t, string(sync), `confFile := "settings.yml"`)
	assert.Contains(t, string(sync), "configUtils.WithConfigFile(confFile)")
	assert.Contains(t, string(sync), "configUtils.LoadUsing(&cfg, cfgLoadOptions...)")
	assert.Contains(t, string(sync), `agentconfig.EnvironmentPrefix + "_SYNC"`)
	assert.Contains(t, string(sync), `configUtils.BindFlagsToEnv(viperSession, envPrefix, "source_path", cmd.Flags().Lookup(sourceFlag))`)
	assert.Contains(t, string(sync), `configUtils.BindFlagsToEnv(viperSession, envPrefix, "destination", cmd.Flags().Lookup(destinationFlag))`)
	assert.Contains(t, string(sync), `cmd.Flags().String(destinationFlag, defaults.Destination,`)
	assert.Contains(t, string(sync), `agents.SyncSkills(cmd.Context(), localFS, source, destination)`)
	assert.FileExists(t, filesystem.FilePathJoin(localFS, agentsDir, "skills", ".keep"))
}

func TestAdditionalSkillCatalogue(t *testing.T) {
	d := &DataModel{OutputDirectory: t.TempDir(), SDK: SDK{Specification: SDKSpecification{
		PackageName: "example", MainModule: "example", Licence: "MIT",
		CommandLineCommands: &CommandLineCommands{Binary: field.ToOptionalString("example")},
	}}}
	root := filepath.Join(d.OutputDirectory, ".agents", "skills", "custom")
	require.NoError(t, os.MkdirAll(root, 0755))
	require.NoError(t, os.WriteFile(filepath.Join(root, "SKILL.md"), []byte("---\nname: custom\ndescription: Use when maintaining examples.\nmetadata:\n  scope: repo\n---\nInstructions.\n"), 0600))
	catalogue, err := d.AdditionalSkillCatalogue()
	require.NoError(t, err)
	require.Len(t, catalogue, 1)
	assert.Equal(t, SkillInfo{Name: "custom", Description: "Use when maintaining examples.", Path: ".agents/skills/custom", Metadata: map[string]string{"scope": "repo"}}, catalogue[0])
	product, err := d.SkillCatalogue()
	require.NoError(t, err)
	assert.Len(t, product, 3, "handwritten skills have their own catalogue alongside generated skills")
}

func TestSkillQualityUsesSharedAction(t *testing.T) {
	for _, tc := range []struct {
		name, packageName, repository string
		cli, workflow                 bool
	}{
		{"generator-name", "go-sdk-generator", "https://github.com/ARM-software/go-sdk-generator", true, true},
		{"downstream", "example", "https://github.com/example/tool", true, true},
		{"non-github", "example", "https://gitlab.example.com/example/tool", true, false},
		{"library", "example", "https://github.com/example/library", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := SDKSpecification{PackageName: tc.packageName, MainModule: "example", RepositoryUrl: field.ToOptionalString(tc.repository)}
			if tc.cli {
				spec.CommandLineCommands = &CommandLineCommands{Binary: field.ToOptionalString("example"), NoActions: true}
			}
			root := t.TempDir()
			var selected templates
			selected.addAgentFiles(&spec, root, nil, true)
			groups := resolveGeneratedFileGroups(&spec, nil)
			for _, file := range []string{"action.yml", "validate_skills.py", "requirements.txt"} {
				relative := "actions/validate-skills/" + file
				group := "agent"
				if file == "action.yml" {
					group = "ci"
				}
				assert.NotContains(t, selected.toTrack, filepath.Join(root, filepath.FromSlash(relative)))
				assert.NotContains(t, groups[group], relative)
			}
			workflowPath := filepath.Join(root, ".github", "workflows", "skills.yml")
			if !tc.workflow {
				assert.NotContains(t, selected.toTrack, workflowPath)
				assert.NotContains(t, groups["ci"], ".github/workflows/skills.yml")
				return
			}
			assert.Contains(t, selected.toTrack, workflowPath)
			assert.Contains(t, groups["ci"], ".github/workflows/skills.yml")
			data := &DataModel{SDK: SDK{Specification: spec}, ToolVersion: "0.31.0"}
			require.NoError(t, populateTemplate(t.Context(), data, skillsWorkflowFile, workflowPath, nil))
			content, err := os.ReadFile(workflowPath)
			require.NoError(t, err)
			var workflow struct {
				Jobs map[string]struct{ Steps []struct{ Uses string } }
			}
			require.NoError(t, yaml.Unmarshal(content, &workflow))
			steps := workflow.Jobs["skills"].Steps
			require.GreaterOrEqual(t, len(steps), 2)
			assert.Equal(t, "ARM-software/go-sdk-generator/actions/validate-skills@latest", steps[1].Uses)
			assert.Len(t, steps, 2, "generator-specific fixture tests belong only in its handwritten workflow")
		})
	}
}

func TestGeneratorLatestTagConfiguration(t *testing.T) {
	manifest, err := os.ReadFile("../generate.yml")
	require.NoError(t, err)
	var sdk SDK
	require.NoError(t, unmarshalManifestContent(".yml", manifest, &sdk))
	require.True(t, sdk.Specification.TagLatest, "shared actions require stable releases to advance latest")
	projectConfig, err := os.ReadFile("../pyproject.toml")
	require.NoError(t, err)
	assert.Regexp(t, `(?m)^TAG_LATEST\s*=\s*true\s*$`, string(projectConfig))
	output := filepath.Join(t.TempDir(), "pyproject.toml")
	require.NoError(t, populateTemplate(t.Context(), &DataModel{SDK: sdk}, pyprojectFile, output, nil))
	rendered, err := os.ReadFile(output)
	require.NoError(t, err)
	assert.Regexp(t, `(?m)^TAG_LATEST\s*=\s*true\s*$`, string(rendered))
}

// These projects are generated through the public entrypoint, rather than by
// rendering isolated templates. CI applies the shared action's checked-out
// script to their output without depending on a published generator release.
func TestGeneratedSkillsQuality(t *testing.T) {
	checker, err := filepath.Abs(filepath.Join("..", "actions", "validate-skills", "validate_skills.py"))
	require.NoError(t, err)
	for _, tc := range []struct {
		name, packageName string
		cli, actions      bool
	}{
		{"with-actions", "different-package", true, true},
		{"without-actions", "different-package", true, false},
		{"generator-name", "go-sdk-generator", true, false},
		{"library", "different-package", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			content, err := os.ReadFile(filepath.Join("testdata", "cli-package.yml"))
			require.NoError(t, err)
			var sdk SDK
			require.NoError(t, unmarshalManifestContent(".yml", content, &sdk))
			sdk.Specification.PackageName = tc.packageName
			sdk.Specification.RepositoryUrl = field.ToOptionalString("https://github.com/example/skills-product")
			if tc.cli {
				sdk.Specification.CommandLineCommands.Binary = field.ToOptionalString("sample-tool")
				sdk.Specification.CommandLineCommands.NoActions = !tc.actions
			} else {
				sdk.Specification.CommandLineCommands = nil
			}
			input, err := yaml.Marshal(sdk)
			require.NoError(t, err)
			manifest := filepath.Join(t.TempDir(), "generate.yml")
			require.NoError(t, os.WriteFile(manifest, input, 0600))
			cfg := config.DefaultSDKGeneratorManagerConfiguration()
			cfg.Input, cfg.Output = manifest, t.TempDir()
			cfg.ToolVersion = field.ToOptionalString("0.31.0")
			require.NoError(t, Generate(t.Context(), nil, cfg))
			read := func(name string) string {
				data, readErr := os.ReadFile(filepath.Join(cfg.Output, filepath.FromSlash(name)))
				require.NoError(t, readErr)
				return string(data)
			}
			for _, file := range []string{".github/workflows/skills.yml", "guides/agent-skills.md"} {
				if tc.cli {
					require.FileExists(t, filepath.Join(cfg.Output, file))
				} else {
					assert.NoFileExists(t, filepath.Join(cfg.Output, file))
				}
			}
			assert.NoDirExists(t, filepath.Join(cfg.Output, "actions", "validate-skills"))
			if !tc.cli {
				assert.NoDirExists(t, filepath.Join(cfg.Output, ".agents", "skills"))
				assert.NotContains(t, read("README.md"), "## Agent Skills")
				assert.NotContains(t, read("DOCUMENTATION.md"), "## Agent Skills")
				assert.NotContains(t, read(".goreleaser.yml"), "/skills")
				return
			}
			assert.Contains(t, read("README.md"), "./DOCUMENTATION.md#agent-skills")
			assert.NotContains(t, read("README.md"), "<details>")
			assert.Contains(t, read("DOCUMENTATION.md"), "npx skills add https://github.com/example/skills-product --list")
			assert.Contains(t, read("DOCUMENTATION.md"), "/etc/"+tc.packageName+"/.agents/skills")
			for _, file := range []string{"README.md", "DOCUMENTATION.md", "guides/agent-skills.md"} {
				assert.NotContains(t, read(file), "go-sdk-generator agent --init", "repository-specific notes must remain handwritten: %s", file)
			}
			assert.Contains(t, read("guides/agent-skills.md"), "--agent claude-code")
			assert.Contains(t, read(".github/workflows/skills.yml"), "uses: ARM-software/go-sdk-generator/actions/validate-skills@latest")
			assert.NotContains(t, read(".github/workflows/skills.yml"), "uses: ./actions/validate-skills")
			assert.Contains(t, read("guides/agent-skills.md"), "git clone --depth 1 --branch latest")
			assert.Equal(t, "/etc/"+tc.packageName+"/.agents/skills", toolSkillsInstallPath(&sdk.Specification))
			actionPath := filepath.Join(cfg.Output, ".agents", "skills", "using-sample-tool-in-a-github-action", "SKILL.md")
			if tc.actions {
				assert.FileExists(t, actionPath)
			} else {
				assert.NoFileExists(t, actionPath)
				assert.NotContains(t, read("DOCUMENTATION.md"), "| [using-sample-tool-in-a-github-action]")
			}
			skills, err := filepath.Glob(filepath.Join(cfg.Output, ".agents", "skills", "*", "SKILL.md"))
			require.NoError(t, err)
			for _, skill := range skills {
				data, readErr := os.ReadFile(skill)
				require.NoError(t, readErr)
				require.True(t, strings.HasPrefix(strings.ReplaceAll(string(data), "\r\n", "\n"), "---\n"))
				var meta map[string]any
				require.NoError(t, yaml.Unmarshal([]byte(strings.SplitN(string(data), "---", 3)[1]), &meta))
				assert.Equal(t, filepath.Base(filepath.Dir(skill)), meta["name"])
				assert.Equal(t, "tool", meta["metadata"].(map[string]any)["scope"])
				for key, value := range meta["metadata"].(map[string]any) {
					assert.IsType(t, "", value, key)
				}
				assert.Contains(t, read("DOCUMENTATION.md"), meta["description"])
			}
			if os.Getenv("CHECK_GENERATED_SKILLS") == "1" {
				// Supporting files and a subsequently added skill must be discovered
				// and installed too, without changing the generated workflow.
				extra := filepath.Join(cfg.Output, ".agents", "skills", "maintainer-added")
				require.NoError(t, os.MkdirAll(filepath.Join(extra, "references", "examples"), 0755))
				require.NoError(t, os.WriteFile(filepath.Join(extra, "SKILL.md"), []byte("---\nname: maintainer-added\ndescription: Use when testing an additional skill with bundled resources.\n---\nSee [example](references/examples/input.txt).\n"), 0600))
				require.NoError(t, os.WriteFile(filepath.Join(extra, "references", "examples", "input.txt"), []byte("complete bundled example\n"), 0600))
				cmd := exec.CommandContext(t.Context(), "python", checker, cfg.Output, "--install")
				cmd.Dir = cfg.Output
				out, checkErr := cmd.CombinedOutput()
				require.NoError(t, checkErr, "%s", out)
				// Verify an escaped resource is rejected even though the frontmatter is valid.
				resources, openErr := os.OpenRoot(extra)
				require.NoError(t, openErr)
				t.Cleanup(func() { require.NoError(t, resources.Close()) })
				data, readErr := resources.ReadFile("SKILL.md")
				require.NoError(t, readErr)
				require.NoError(t, resources.WriteFile("SKILL.md", append(data, []byte("\n[missing](../outside.md)\n")...), 0600))
				cmd = exec.CommandContext(t.Context(), "python", checker, cfg.Output)
				cmd.Dir = cfg.Output
				out, checkErr = cmd.CombinedOutput()
				require.Error(t, checkErr, "%s", out)
				assert.Contains(t, string(out), "missing or non-portable resource")
				require.NoError(t, resources.WriteFile("SKILL.md", data, 0600))
				duplicate := filepath.Join(cfg.Output, "extra-skills", "maintainer-added")
				require.NoError(t, os.MkdirAll(duplicate, 0755))
				require.NoError(t, os.WriteFile(filepath.Join(duplicate, "SKILL.md"), []byte("---\nname: maintainer-added\ndescription: Use when checking a duplicate name.\n---\nInstructions.\n"), 0600))
				cmd = exec.CommandContext(t.Context(), "python", checker, cfg.Output)
				cmd.Dir = cfg.Output
				out, checkErr = cmd.CombinedOutput()
				require.Error(t, checkErr, "%s", out)
				assert.Contains(t, string(out), "Duplicate skill maintainer-added")
			}
		})
	}
}
