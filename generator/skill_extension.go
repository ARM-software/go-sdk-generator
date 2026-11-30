/*
 * Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */
package generator

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"sigs.k8s.io/yaml"

	"github.com/ARM-software/go-sdk-generator/generator/options"
	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

var skillFuncMap = template.FuncMap{
	"skillDescription":      skillDescription,
	"runSkillName":          runSkillName,
	"installSkillName":      installSkillName,
	"githubActionSkillName": githubActionSkillName,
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

// copyGoSDKGeneratorSkillsForEmbedding refreshes the generator's build-time
// mirror after rendering its product skills. See guides/embedded-agent-skills.md.
func copyGoSDKGeneratorSkillsForEmbedding(outputDir string, generated []string, overwriteRules *overwrite) ([]string, error) {
	localFs := filesystem.GetGlobalFileSystem()
	skillsRoot := filesystem.FilePathJoin(localFs, outputDir, ".agents", "skills")
	if !localFs.Exists(skillsRoot) {
		return generated, nil
	}
	skillPaths, err := discoverEmbeddedSkillFiles(localFs, skillsRoot)
	if err != nil {
		return generated, err
	}
	if overwriteRules != nil {
		embeddedPaths := collection.Map(skillPaths, func(skillPath string) string {
			return path.Join("generator/skills", skillPath)
		})
		overwriteRules.addGeneratedGroups(map[string][]string{options.OverwriteOptionsExcludeGroupsAgent.String(): embeddedPaths})
	}
	for _, skillPath := range skillPaths {
		embeddedPath := filesystem.FilePathJoin(localFs, append([]string{outputDir, "generator", "skills"}, strings.Split(skillPath, "/")...)...)
		if overwriteRules.shouldExclude(embeddedPath) {
			generated = append(generated, embeddedPath)
			continue
		}
		sourcePath := filesystem.FilePathJoin(localFs, append([]string{skillsRoot}, strings.Split(skillPath, "/")...)...)
		if !localFs.Exists(sourcePath) {
			continue
		}
		if err = copyEmbeddedSkillFile(localFs, sourcePath, embeddedPath); err != nil {
			return generated, err
		}
		generated = append(generated, embeddedPath)
	}
	return generated, nil
}

// Each registered SKILL.md selects a complete directory, including resources.
func discoverEmbeddedSkillFiles(localFs filesystem.FS, skillsRoot string) ([]string, error) {
	var paths []string
	for _, entry := range embeddedAgentSkillPaths {
		root := filesystem.FilePathJoin(localFs, skillsRoot, path.Dir(entry))
		if !localFs.Exists(root) {
			continue
		}
		err := localFs.Walk(root, func(name string, info os.FileInfo, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if info.Mode().IsRegular() {
				relative, relErr := localFs.ConvertToRelativePath(skillsRoot, name)
				if relErr != nil {
					return relErr
				}
				paths = append(paths, filesystem.FilePathToSlash(localFs, relative[0]))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return paths, nil
}

func copyEmbeddedSkillFile(localFs filesystem.FS, sourcePath, embeddedPath string) error {
	skill, err := localFs.ReadFile(sourcePath)
	if err != nil {
		return commonerrors.WrapErrorf(commonerrors.ErrUnexpected, err, "could not read tool-related skill %q", sourcePath)
	}
	embeddedDir := filesystem.FilePathDir(localFs, embeddedPath)
	if !localFs.Exists(embeddedDir) {
		if err = localFs.MkDirAll(embeddedDir, 0755); err != nil {
			return commonerrors.WrapErrorf(commonerrors.ErrUnexpected, err, "could not create %q", embeddedDir)
		}
	}
	info, err := localFs.Stat(sourcePath)
	if err != nil {
		return err
	}
	if err = localFs.WriteFile(embeddedPath, skill, info.Mode().Perm()); err != nil {
		return commonerrors.WrapErrorf(commonerrors.ErrUnexpected, err, "could not write embedded skill %q", embeddedPath)
	}
	return nil
}
