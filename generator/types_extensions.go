// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package generator

import (
	"context"
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/filesystem"
	"github.com/ARM-software/golang-utils/utils/reflection"
	jsonutils "github.com/ARM-software/golang-utils/utils/serialisation/json"
	yamlutils "github.com/ARM-software/golang-utils/utils/serialisation/yaml"
	validationUtils "github.com/ARM-software/golang-utils/utils/validation"
	jsonschemavalidation "github.com/ARM-software/golang-utils/utils/validation/jsonschema"
)

// Match the source_path pattern in schema.yml for manifests constructed directly in Go.
var skillsSourcePathPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]*[A-Za-z0-9_-][A-Za-z0-9_.-]*(/[A-Za-z0-9_.-]*[A-Za-z0-9_-][A-Za-z0-9_.-]*)*$`)

// Validate checks the source path when supplied. An empty Go value uses the default.
func (skills *Skills) Validate() error {
	if skills == nil || reflection.IsEmpty(skills.SourcePath) {
		return nil
	}
	return validation.ValidateStruct(skills,
		validation.Field(&skills.SourcePath, validationUtils.Pattern(skillsSourcePathPattern)),
	)
}

// ValidateSkills checks the manifest's skills settings and their CLI dependency.
func (spec *SDKSpecification) ValidateSkills() error {
	if spec.Skills == nil {
		return nil
	}
	if err := validationUtils.Required.Validate(spec.CommandLineCommands); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "skills requires command_line_commands")
	}
	if err := spec.Skills.Validate(); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "invalid skills settings")
	}
	return nil
}

func (j *SDK) UnmarshalYAML(b []byte) error {
	data, err := yamlutils.ToJSON(b)
	if err != nil {
		return commonerrors.WrapError(commonerrors.ErrUnexpected, err, "could not convert YAML to JSON")
	}

	return j.UnmarshalJSON(data)
}

func validateManifestContent(ctx context.Context, extension string, content []byte) error {
	schemaFS, err := filesystem.NewEmbedFileSystem(&embeddedSchemaFS)
	if err != nil {
		return commonerrors.WrapError(commonerrors.ErrUnexpected, err, "could not prepare embedded schema filesystem for manifest validation")
	}

	options := []jsonschemavalidation.SchemaOption{
		jsonschemavalidation.WithFilesystem(schemaFS),
		jsonschemavalidation.WithLocalPath(embeddedSchemaFile),
		jsonschemavalidation.WithTitle("SDK"),
		jsonschemavalidation.IgnoreYAMLAliases(),
	}

	if yamlutils.IsYAMLFile(extension) {
		return jsonschemavalidation.ValidateRawYAMLAgainstSchemaOptions(ctx, content, options...)
	}
	return jsonschemavalidation.ValidateRawJSONAgainstSchemaOptions(ctx, content, options...)
}

func unmarshalManifestContent(extension string, content []byte, sdk *SDK) error {
	if sdk == nil {
		return commonerrors.UndefinedVariable("sdk")
	}
	if yamlutils.IsYAMLFile(extension) {
		return yamlutils.Unmarshal(content, sdk)
	}
	return jsonutils.Unmarshal(content, sdk)
}

func validateProtectedCLIArgumentNamesInManifest(extension string, content []byte) error {
	var sdk SDK
	if err := unmarshalManifestContent(extension, content, &sdk); err != nil {
		return nil
	}
	return validateProtectedCLIArgumentNames(sdk.Specification.CommandLineCommands)
}

func (destination SummaryDestination) String() string {
	return string(destination)
}

func Validate(ctx context.Context, path string) (validationErr, err error) {
	localFs := filesystem.GetGlobalFileSystem()

	data, err := filesystem.ReadFile(path)
	if err != nil {
		err = commonerrors.WrapErrorf(commonerrors.ErrUnexpected, err, "could not read file '%v'", path)
		return nil, err
	}

	ext := filesystem.FilePathExt(localFs, path)
	if err = validateProtectedCLIArgumentNamesInManifest(ext, data); err != nil {
		return err, nil
	}
	if err = validateManifestContent(ctx, ext, data); err != nil {
		return err, nil
	}

	var sdk SDK
	err = unmarshalManifestContent(ext, data, &sdk)
	if err != nil {
		return err, nil
	}
	if err = sdk.Specification.ValidateSkills(); err != nil {
		return err, nil
	}

	if err = ProcessExtraImports(ctx, &sdk); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "failed to validate manifest preprocessing for extra imports"), nil
	}
	if err = ProcessRepositoryAndModuleMetadata(ctx, &sdk); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "failed to validate manifest preprocessing for repository and module metadata"), nil
	}
	if err = ProcessAdditionalTypePackages(ctx, &sdk); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "failed to validate manifest preprocessing for additional type packages"), nil
	}
	if err = ProcessOptionPackages(ctx, &sdk); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "failed to validate manifest preprocessing for option packages"), nil
	}
	if err = ProcessBindings(ctx, &sdk); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "failed to validate manifest preprocessing for bindings"), nil
	}
	if err = ProcessArguments(ctx, &sdk); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "failed to validate manifest preprocessing for arguments"), nil
	}
	if err = ProcessConstraintMirrors(ctx, &sdk); err != nil {
		return commonerrors.WrapError(commonerrors.ErrInvalid, err, "failed to validate manifest preprocessing for constraint mirrors"), nil
	}

	return nil, nil
}
