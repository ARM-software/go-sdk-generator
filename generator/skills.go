/*
 * Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */
package generator

import (
	"context"
	"embed"
	iofs "io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

const embeddedSkillsDir = "skills"

var embeddedAgentSkillPaths = []string{
	"run-go-sdk-generator/SKILL.md",
	"using-go-sdk-generator-in-a-github-action/SKILL.md",
	"install-go-sdk-generator/SKILL.md",
}

var (
	//go:embed all:skills
	embeddedSkillsFS embed.FS
)

func EmbeddedAgentSkills() (skills map[string][]byte, err error) {
	skills = make(map[string][]byte, len(embeddedAgentSkillPaths))

	embeddedFs, err := filesystem.NewEmbedFileSystem(&embeddedSkillsFS)
	if err != nil {
		err = commonerrors.WrapError(commonerrors.ErrUnexpected, err, "could not initialise embedded skills filesystem")
		return
	}

	paths, err := embeddedFs.LsRecursive(context.Background(), embeddedSkillsDir, false)
	if err != nil {
		return nil, commonerrors.WrapError(commonerrors.ErrUnexpected, err, "could not list embedded skills")
	}
	for _, embeddedPath := range paths {
		skillPath, subErr := filesystem.FilePathRel(embeddedFs, embeddedSkillsDir, embeddedPath)
		if subErr != nil {
			return nil, commonerrors.WrapErrorf(commonerrors.ErrUnexpected, subErr, "could not resolve embedded skill path %q", embeddedPath)
		}
		skill, subErr := embeddedFs.ReadFile(embeddedPath)
		if subErr != nil {
			err = commonerrors.WrapErrorf(commonerrors.ErrUnexpected, subErr, "could not read embedded skill %q", embeddedPath)
			return
		}

		skills[filesystem.FilePathToSlash(embeddedFs, skillPath)] = skill
	}

	return
}

func InitialiseAgentSkills(ctx context.Context, outputDir string) (err error) {
	if err = parallelisation.DetermineContextError(ctx); err != nil {
		return
	}

	if reflection.IsEmpty(outputDir) {
		err = commonerrors.UndefinedVariable("output directory")
		return
	}

	localFs := filesystem.GetGlobalFileSystem()

	skills, err := EmbeddedAgentSkills()
	if err != nil {
		return
	}

	agentsDir := filesystem.FilePathJoin(localFs, outputDir, ".agents")
	if !filesystem.Exists(agentsDir) {
		err = filesystem.MkDir(agentsDir)
		if err != nil {
			err = commonerrors.WrapErrorf(commonerrors.ErrUnexpected, err, "could not create %q", agentsDir)
			return
		}
	}

	skillsDir := filesystem.FilePathJoin(localFs, agentsDir, "skills")
	if !filesystem.Exists(skillsDir) {
		err = filesystem.MkDir(skillsDir)
		if err != nil {
			err = commonerrors.WrapErrorf(commonerrors.ErrUnexpected, err, "could not create %q", skillsDir)
			return
		}
	}

	for _, skillPath := range slices.Sorted(maps.Keys(skills)) {
		if err = parallelisation.DetermineContextError(ctx); err != nil {
			return
		}

		skillFilePath := filesystem.FilePathJoin(localFs, append([]string{skillsDir}, strings.Split(skillPath, "/")...)...)
		skillDir := filesystem.FilePathDir(localFs, skillFilePath)
		if !filesystem.Exists(skillDir) {
			err = localFs.MkDirAll(skillDir, 0755)
			if err != nil {
				err = commonerrors.WrapErrorf(commonerrors.ErrUnexpected, err, "could not create %q", skillDir)
				return
			}
		}

		mode := iofs.FileMode(0644)
		if strings.Contains(skillPath, "/scripts/") && strings.HasPrefix(string(skills[skillPath]), "#!") {
			mode = 0755
		}
		err = filesystem.WriteFile(skillFilePath, skills[skillPath], mode)
		if err != nil {
			err = commonerrors.WrapErrorf(commonerrors.ErrUnexpected, err, "could not write skill %q", skillPath)
			return
		}
	}

	return
}

func InitialiseAgentSkillsInCurrentDirectory(ctx context.Context) (err error) {
	if err = parallelisation.DetermineContextError(ctx); err != nil {
		return
	}

	workingDir, err := filesystem.CurrentDirectory()
	if err != nil {
		err = commonerrors.WrapError(commonerrors.ErrUnexpected, err, "could not determine the current directory")
		return
	}

	err = InitialiseAgentSkills(ctx, workingDir)
	return
}
