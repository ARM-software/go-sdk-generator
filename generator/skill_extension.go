// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package generator

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"sigs.k8s.io/yaml"

	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

var skillFuncMap = template.FuncMap{
	"skillDescription":       skillDescription,
	"runSkillName":           runSkillName,
	"agentCommandsSkillName": agentCommandsSkillName,
	"installSkillName":       installSkillName,
	"githubActionSkillName":  githubActionSkillName,
	"toolSkillsInstallPath":  toolSkillsInstallPath,
}

func (d *DataModel) GenerateAgentCommand() bool {
	return d.Specification.generateAgentCommand()
}

func (spec *SDKSpecification) generateAgentCommand() bool {
	cli := spec.CommandLineCommands
	return cli != nil && !slices.ContainsFunc(cli.Functions, func(command CliFunction) bool {
		return strings.EqualFold(command.Name, "agent")
	})
}

func (d *DataModel) EmbedAgentSkills() bool {
	return d.Specification.embedAgentSkills()
}

func (spec *SDKSpecification) embedAgentSkills() bool {
	return spec.Skills != nil && spec.Skills.Embed
}

func (d *DataModel) AgentSkillsSource() string {
	source := ".agents/skills"
	if d.Specification.Skills != nil && reflection.IsNotEmpty(d.Specification.Skills.SourcePath) {
		source = d.Specification.Skills.SourcePath
	}
	return fmt.Sprintf("../../../%s", source) // from <cli module>/internal/agents
}

func (d *DataModel) AgentSkillsEnvPrefix() string {
	cli := d.Specification.CommandLineCommands
	prefix := field.OptionalString(cli.RootEnvironmentVar, "")
	if reflection.IsEmpty(prefix) {
		prefix = field.OptionalString(cli.Binary, d.Specification.PackageName)
	}
	return strings.ToUpper(strings.NewReplacer(".", "_", "-", "_").Replace(prefix)) + "_AGENT"
}

func (d *DataModel) AgentSkillsFollowSymlinksEnv() string {
	return d.AgentSkillsEnvPrefix() + "_FOLLOW_SYMLINKS"
}

type agentCommand struct {
	Name        string
	Use         string
	Description string
}

func (d *DataModel) AgentCommands() []agentCommand {
	return []agentCommand{
		{Name: "Init", Use: "install", Description: "Install skills into .agents/skills by copying bundled skills or linking package-installed skills"},
		{Name: "List", Use: "list", Description: "List available skills"},
		{Name: "Copy", Use: "copy", Description: "Copy available skills and their files into .agents/skills, without creating links"},
		{Name: "Symlink", Use: "symlink", Description: "Create links in .agents/skills to package-installed skills only"},
		{Name: "Sync", Use: "sync", Description: "Copy missing skills and refresh CLI-installed copies without pruning local skills"},
		{Name: "Prompt", Use: "prompt", Description: "Print a skill catalogue for an agent prompt"},
		{Name: "Render", Use: "render NAME", Description: "Print the named skill's SKILL.md"},
		{Name: "Remove", Use: "remove NAME", Description: "Remove a named skill installed by this CLI"},
	}
}

// SkillInfo is read from the rendered frontmatter, keeping documentation and
// distribution tied to the same metadata as the installed skill.
type SkillInfo struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Path        string            `json:"-"`
	Metadata    map[string]string `json:"metadata"`
}

// AdditionalSkillCatalogue documents handwritten skills alongside the generated
// catalogue. Metadata describes their audience, not their packaging policy.
func (d *DataModel) AdditionalSkillCatalogue() ([]SkillInfo, error) {
	if d.OutputDirectory == "" || d.Specification.CommandLineCommands == nil {
		return nil, nil
	}
	localFs := filesystem.GetGlobalFileSystem()
	root := filesystem.FilePathJoin(localFs, d.OutputDirectory, ".agents", "skills")
	if !localFs.Exists(root) {
		return nil, nil
	}
	product, err := d.SkillCatalogue()
	if err != nil {
		return nil, err
	}
	names := make(map[string]bool, len(product))
	for _, skill := range product {
		names[skill.Name] = true
	}
	files, err := localFs.LsRecursive(context.Background(), root, false)
	if err != nil {
		return nil, err
	}
	slices.Sort(files)
	var additional []SkillInfo
	for _, file := range files {
		if filesystem.FilePathBase(localFs, file) != "SKILL.md" {
			continue
		}
		// Product templates may be regenerated later in this pass. Their old
		// on-disk contents are not additional repository-maintained metadata.
		if names[filesystem.FilePathBase(localFs, filesystem.FilePathDir(localFs, file))] {
			continue
		}
		content, readErr := localFs.ReadFile(file)
		if readErr != nil {
			return nil, readErr
		}
		parts := strings.SplitN(strings.ReplaceAll(string(content), "\r\n", "\n"), "---\n", 3)
		if len(parts) != 3 || parts[0] != "" {
			return nil, fmt.Errorf("%s must start with YAML frontmatter", file)
		}
		var skill SkillInfo
		if err = yaml.Unmarshal([]byte(parts[1]), &skill); err != nil {
			return nil, err
		}
		if names[skill.Name] {
			continue
		}
		relative, relErr := localFs.ConvertToRelativePath(d.OutputDirectory, filesystem.FilePathDir(localFs, file))
		if relErr != nil {
			return nil, relErr
		}
		skill.Path = filesystem.FilePathToSlash(localFs, relative[0])
		skill.Description = strings.ReplaceAll(strings.Join(strings.Fields(skill.Description), " "), "|", "&#124;")
		additional = append(additional, skill)
	}
	return additional, nil
}

var skillNameSeparators = regexp.MustCompile(`[^a-z0-9]+`)

func runSkillName(binary string) string {
	return normaliseSkillName(fmt.Sprintf("run-%s", binary))
}

func installSkillName(binary string) string {
	return normaliseSkillName(fmt.Sprintf("install-%s", binary))
}

func agentCommandsSkillName(binary string) string {
	return normaliseSkillName(fmt.Sprintf("manage-%s-agent-skills", binary))
}

func githubActionSkillName(binary string) string {
	return normaliseSkillName(fmt.Sprintf("using-%s-in-a-github-action", binary))
}

func normaliseSkillName(name string) string {
	normalised := strings.Trim(skillNameSeparators.ReplaceAllString(strings.ToLower(name), "-"), "-")
	if len(normalised) <= 64 {
		return normalised
	}
	return fmt.Sprintf("%s-%x", strings.TrimRight(normalised[:55], "-"), sha256.Sum256([]byte(name)))[:64]
}

func skillDescription(kind, binary string) string {
	var description string
	switch kind {
	case "install":
		description = fmt.Sprintf("Install, upgrade, or troubleshoot the %s CLI. Use when setting up the tool or checking its installed version.", binary)
	case "action":
		description = fmt.Sprintf("Use %s in GitHub Actions. Use when writing workflows that install a release, build from source, or invoke the tool's generated actions.", binary)
	case "agent":
		description = fmt.Sprintf("Manage Agent Skills with the %s CLI. Use agent install to choose the install method, agent copy for independent copies, agent symlink to link only package-installed skills, and agent sync to add missing skills and refresh CLI-installed copies. Also covers listing, inspecting, and removing skills.", binary)
	default:
		description = fmt.Sprintf("Run and configure the %s CLI. Use when selecting commands, supplying arguments, configuring authentication, or interpreting tool output.", binary)
	}
	return normaliseSkillDescription(description)
}

func normaliseSkillDescription(description string) string {
	runes := []rune(description)
	return string(runes[:min(len(runes), 1024)])
}

// SkillCatalogue renders only skill templates; it never renders documentation.
func (d *DataModel) SkillCatalogue() ([]SkillInfo, error) {
	if d.Specification.CommandLineCommands == nil {
		return nil, nil
	}
	files := []string{installSkillFile, cliSkillFile}
	if d.GenerateAgentCommand() {
		files = append(files, agentCommandsSkillFile)
	}
	if d.InstallAction != nil {
		files = append(files, githubActionSkillFile)
	}
	var skills []SkillInfo
	for _, file := range files {
		t, err := template.New("skill").Funcs(templateFuncMap).ParseFS(fs, file)
		if err != nil {
			return nil, err
		}
		var rendered bytes.Buffer
		if err = t.ExecuteTemplate(&rendered, path.Base(file), d); err != nil {
			return nil, err
		}
		parts := strings.SplitN(strings.ReplaceAll(rendered.String(), "\r\n", "\n"), "---\n", 3)
		if len(parts) != 3 || parts[0] != "" {
			return nil, fmt.Errorf("%s must start with YAML frontmatter", file)
		}
		var skill SkillInfo
		if err = yaml.UnmarshalStrict([]byte(parts[1]), &map[string]any{}); err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		if err = yaml.Unmarshal([]byte(parts[1]), &skill); err != nil {
			return nil, err
		}
		skill.Path = path.Join(".agents/skills", skill.Name)
		// Descriptions are single-line table cells in generated documentation.
		skill.Description = strings.ReplaceAll(strings.Join(strings.Fields(skill.Description), " "), "|", "&#124;")
		skills = append(skills, skill)
	}
	return skills, nil
}

func toolSkillsInstallPath(spec *SDKSpecification) string {
	if spec == nil || spec.CommandLineCommands == nil {
		return ""
	}

	packageName := normalisePackageName(spec.PackageName)
	if reflection.IsEmpty(packageName) {
		return ""
	}

	return fmt.Sprintf("/etc/%s/.agents/skills", packageName)
}

// addAgentFiles selects agent-facing outputs independently of CLI source files.
func (t *templates) addAgentFiles(spec *SDKSpecification, outputDir string, actions []GeneratedAction, overwrite bool) {
	if spec.CommandLineCommands == nil {
		return
	}
	onGitHub := isHostedOnGitHub(spec)
	t.addSkillQualityFiles(outputDir, onGitHub, overwrite)
	localFs := filesystem.GetGlobalFileSystem()
	t.addStateFile(agentFile, filesystem.FilePathJoin(localFs, outputDir, "agent.md"), true, true)
	if onGitHub {
		t.addStateFile(copilotFile, filesystem.FilePathJoin(localFs, outputDir, ".github", "copilot-instructions.md"), true, true)
	}
	binary := field.OptionalString(spec.CommandLineCommands.Binary, "")
	t.addStateFile(cliSkillFile, filesystem.FilePathJoin(localFs, outputDir, ".agents", "skills", runSkillName(binary), "SKILL.md"), true, true)
	t.addStateFile(installSkillFile, filesystem.FilePathJoin(localFs, outputDir, ".agents", "skills", installSkillName(binary), "SKILL.md"), overwrite, true)
	if spec.generateAgentCommand() {
		t.addStateFile(agentCommandsSkillFile, filesystem.FilePathJoin(localFs, outputDir, ".agents", "skills", agentCommandsSkillName(binary), "SKILL.md"), true, true)
	}
	if len(actions) > 0 {
		t.addStateFile(githubActionSkillFile, filesystem.FilePathJoin(localFs, outputDir, ".agents", "skills", githubActionSkillName(binary), "SKILL.md"), true, true)
	}
}

// Skill quality tooling remains applicable when command actions are disabled.
func (t *templates) addSkillQualityFiles(outputDir string, onGitHub bool, overwrite bool) {
	localFs := filesystem.GetGlobalFileSystem()
	t.addStateFile(skillsGuideFile, filesystem.FilePathJoin(localFs, outputDir, "guides", "agent-skills.md"), overwrite, true)
	if onGitHub {
		t.addStateFile(skillsWorkflowFile, filesystem.FilePathJoin(localFs, outputDir, ".github", "workflows", "skills.yml"), overwrite, true)
	}
}
