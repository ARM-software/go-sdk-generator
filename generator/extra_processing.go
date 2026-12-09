// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package generator

import (
	"context"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/commonerrors"
	"github.com/ARM-software/golang-utils/utils/field"
	mapsUtils "github.com/ARM-software/golang-utils/utils/maps"
	"github.com/ARM-software/golang-utils/utils/parallelisation"
	"github.com/ARM-software/golang-utils/utils/reflection"
	validationUtils "github.com/ARM-software/golang-utils/utils/validation"
)

const (
	noKeyringArgument = "NoKeyring"

	showConfigArgument = "ShowConfig"

	stdoutArgumentValue = "-"
)

var (
	showConfigMapstructureTag = "show_config"

	summaryMapstructureTag = syntheticCLIMapstructureTagSummary.String()

	summaryFileMapstructureTag = syntheticCLIMapstructureTagSummaryFile.String()

	summaryArgument = syntheticCLIArgumentName(syntheticCLIMapstructureTagSummary)

	summaryFileArg = syntheticCLIArgumentName(syntheticCLIMapstructureTagSummaryFile)

	loggerMapstructureTag = syntheticCLIMapstructureTagLogger.String()

	loggerFileMapstructureTag = syntheticCLIMapstructureTagLoggerFile.String()

	loggerArgument = syntheticCLIArgumentName(syntheticCLIMapstructureTagLogger)

	loggerFileArg = syntheticCLIArgumentName(syntheticCLIMapstructureTagLoggerFile)

	annotationArgument = syntheticCLIArgumentName(syntheticCLIMapstructureTagAnnotation)

	resultOutputMapstructureTag = syntheticCLIMapstructureTagOutput.String()

	resultOutputFileMapstructureTag = syntheticCLIMapstructureTagOutputFile.String()

	resultOutputArgument = syntheticCLIArgumentName(syntheticCLIMapstructureTagOutput)

	resultOutputFileArgument = syntheticCLIArgumentName(syntheticCLIMapstructureTagOutputFile)

	syntheticCLIConfigurationNames = []string{showConfigArgument, loggerArgument, loggerFileArg, annotationArgument, summaryArgument, summaryFileArg, resultOutputArgument, resultOutputFileArgument}

	defaultCLILoggerMode = runtimeLoggerModeConsole.String()

	defaultCLIAnnotationMode = runtimeAnnotationModeNone.String()

	defaultActionLoggerMode = runtimeLoggerModeRich.String()

	defaultActionAnnotationMode = runtimeAnnotationModeGithub.String()

	defaultCLIResultOutputMode = resultOutputModeHuman.String()
)

func syntheticCLIArgumentName(tag syntheticCLIMapstructureTag) string {

	return toPascalCase(tag.String())

}

func isLoggerArgument(cfg *FunctionConfigFields) bool {

	return cfg != nil && cfg.Name == loggerArgument

}

func usualExtraImports() map[string]string {

	return map[string]string{

		"xdg": xdgImportPath,

		"filesystem": filesystemImportPath,

		"httpUtils": httpUtilsImportPath,

		"jsonutils": jsonUtilsImportPath,

		"platform": platformImportPath,

		"validationUtils": validationUtilsImportPath,
	}

}

func ProcessExtraImports(ctx context.Context, sdk *SDK) (err error) {

	err = parallelisation.DetermineContextError(ctx)

	if err != nil {

		return

	}

	if sdk == nil {

		err = commonerrors.UndefinedVariable("generator configuration")

		return

	}

	extra := usualExtraImports()

	collection.ForEachRef(sdk.Specification.ExtraImports, func(extraImport *ExtraImport) {

		if reflection.IsEmpty(extraImport.ImportUrl) {

			return

		}

		importPath := field.Optional(extraImport.ImportUrl, "")

		extra[field.OptionalString(extraImport.ImportRef, path.Base(importPath))] = importPath

	})

	extraImports := make(ExtraImports, 0, len(extra))

	for k, v := range extra {

		extraImports = append(extraImports, ExtraImport{

			ImportRef: field.ToOptionalStringOrNilIfEmpty(k),

			ImportUrl: field.ToOptionalStringOrNilIfEmpty(v),
		})

	}

	sdk.Specification.ExtraImports = extraImports

	return

}

func ProcessRepositoryAndModuleMetadata(ctx context.Context, sdk *SDK) (err error) {

	err = parallelisation.DetermineContextError(ctx)

	if err != nil {

		return

	}

	if sdk == nil {

		err = commonerrors.UndefinedVariable("generator configuration")

		return

	}

	sdk.Specification.Interface.Namespace = normaliseNamespace(sdk.Specification.Interface.Namespace)

	if sdk.Specification.CommandLineCommands != nil {
		sdk.Specification.CommandLineCommands.Package = normaliseCLIPackageName(sdk.Specification.CommandLineCommands.Package)
	}

	err = validation.Validate(sdk.Specification.MainModule,
		validationUtils.Required,
		validation.By(func(value any) error {
			return validateGeneratedMainModuleName(sdk.Specification.MainModule)
		}),
	)
	if err != nil {
		err = commonerrors.WrapError(commonerrors.ErrInvalid, err, "invalid main module metadata")
		return
	}

	repoURL := repositoryURL(&sdk.Specification)
	err = validateURL(repoURL)
	if err != nil {

		return

	}

	sdk.Specification.RepositoryUrl = field.ToOptionalString(repoURL)

	disableActionGenerationWhenNotHostedOnGitHub(&sdk.Specification)

	return

}

func ProcessAdditionalTypePackages(ctx context.Context, sdk *SDK) (err error) {

	err = parallelisation.DetermineContextError(ctx)

	if err != nil {

		return

	}

	if sdk == nil {

		err = commonerrors.UndefinedVariable("generator configuration")

		return

	}

	additionalTypesPackages, err := sdk.Specification.AdditionalTypes.NormalisePackages()

	if err != nil {

		return

	}

	sdk.Specification.RewriteAdditionalTypeReferences(additionalTypesPackages)

	return

}

func ProcessOptionPackages(ctx context.Context, sdk *SDK) (err error) {

	err = parallelisation.DetermineContextError(ctx)

	if err != nil {

		return

	}

	if sdk == nil {

		err = commonerrors.UndefinedVariable("generator configuration")

		return

	}

	sdk.Specification.Options.NormalisePackages()

	additionalTypePackages := groupAdditionalTypesByPackage(sdk.Specification.AdditionalTypes)

	for _, pkg := range sortedOptionPackages(sdk.Specification.Options) {

		if _, found := additionalTypePackages[pkg]; found {

			err = commonerrors.Newf(commonerrors.ErrConflict, "option package %q conflicts with an additional type package; generated package paths must be distinct", pkg)

			return

		}

	}

	err = sdk.Specification.Options.ValidateGeneratedIdentifiers()

	if err != nil {

		return

	}

	return

}

func validateURL(value string) error {

	err := validation.Validate(value, validation.Required, is.URL)

	if err != nil {

		return commonerrors.WrapErrorf(commonerrors.ErrInvalid, err, "expected a URL, got %q", value)

	}

	return nil

}

func disableActionGenerationWhenNotHostedOnGitHub(spec *SDKSpecification) {

	if spec == nil || spec.CommandLineCommands == nil || isHostedOnGitHub(spec) {

		return

	}

	spec.CommandLineCommands.NoActions = true

	for i := range spec.CommandLineCommands.Functions {

		spec.CommandLineCommands.Functions[i].NoAction = true

	}

}

func ProcessBindings(ctx context.Context, sdk *SDK) (err error) {

	err = parallelisation.DetermineContextError(ctx)

	if err != nil {

		return

	}

	if sdk == nil {

		err = commonerrors.UndefinedVariable("generator configuration")

		return

	}

	bindings := mapset.NewSet[string]()

	collection.ForEach(sdk.Specification.ExtraValidTypes, func(extra string) {

		bindings.Add(extra)

	})

	collection.ForEach(sdk.Specification.GlobalConfiguration, func(cfg ConfigurationOption) {

		bindings.Add(cfg.LangType)

		collection.ForEach(cfg.Bindings, func(binding Binding) {

			bindings.Add(field.OptionalString(binding.LangType, ""))

		})

	})

	collection.ForEach(sdk.Specification.Interface.Methods, func(method InterfaceMethod) {

		collection.ForEach(method.Args, func(argument CommandArgument) {

			collection.ForEach(argument.Bindings, func(binding Binding) {

				bindings.Add(field.OptionalString(binding.LangType, ""))

			})

		})

	})

	if !reflection.IsEmpty(sdk.Specification.CommandLineCommands) {

		collection.ForEach(sdk.Specification.CommandLineCommands.Functions, func(fct CliFunction) {

			collection.ForEach(fct.Configuration, func(fctCfg FunctionConfigFields) {

				bindings.Add(fctCfg.LangType)

				collection.ForEach(fctCfg.Bindings, func(binding Binding) {

					bindings.Add(field.OptionalString(binding.LangType, ""))

				})

			})

		})

	}

	types := bindings.ToSlice()

	validTypes := make(ExtraValidTypes, 0, len(types))

	for i := range types {

		validTypes = append(validTypes, types[i])

	}

	sdk.Specification.ExtraValidTypes = validTypes

	return

}

type cliFlagNames struct {
	Long string

	Short string
}

func processArguments(arg *string, mapstructureTag *string) (err error) {

	if reflection.IsEmpty(arg) && reflection.IsEmpty(mapstructureTag) {

		err = commonerrors.New(commonerrors.ErrUndefined, "A parameter must have at least one long argument (or mapstructure tag) to bind to")

		return

	}

	return

}

func normalisedCLIArgumentName(cfg FunctionConfigFields, binding *Binding) string {

	if binding != nil {

		if reflection.IsNotEmpty(binding.Arg) {

			return field.OptionalString(binding.Arg, "")

		}

		if reflection.IsNotEmpty(binding.MapstructureTag) {

			return replaceUnderscores(field.OptionalString(binding.MapstructureTag, ""))

		}

		return replaceUnderscores(cfg.Name)

	}

	if reflection.IsNotEmpty(cfg.Arg) {

		return field.OptionalString(cfg.Arg, "")

	}

	return replaceUnderscores(cfg.MapstructureTag)

}

func validateCLIArgumentBindingUniqueness(fct CliFunction) error {

	bindings := []cliFlagNames{{Short: "h"}, {Short: "v"}}

	collection.ForEach(fct.Configuration, func(cfg FunctionConfigFields) {

		if len(cfg.Bindings) > 0 {

			collection.ForEach(cfg.Bindings, func(binding Binding) {

				bindings = append(bindings, cliFlagNames{

					Long: normalisedCLIArgumentName(cfg, &binding),

					Short: field.OptionalString(binding.ArgShort, ""),
				})

			})

			return

		}

		bindings = append(bindings, cliFlagNames{

			Long: normalisedCLIArgumentName(cfg, nil),

			Short: field.OptionalString(cfg.ArgShort, ""),
		})

	})

	longGroups := collection.GroupByRef(collection.Filter(bindings, func(binding cliFlagNames) bool {

		return reflection.IsNotEmpty(binding.Long)

	}), func(binding *cliFlagNames) string {

		return binding.Long

	})

	if err := collection.ForAll(slices.Sorted(maps.Keys(longGroups)), func(longName string) error {

		if len(longGroups[longName]) > 1 {

			return commonerrors.Newf(commonerrors.ErrConflict, "cannot specify duplicate argument %v", longName)

		}

		return nil

	}); err != nil {

		return err

	}

	shortGroups := collection.GroupByRef(collection.Filter(bindings, func(binding cliFlagNames) bool {

		return reflection.IsNotEmpty(binding.Short)

	}), func(binding *cliFlagNames) string {

		return binding.Short

	})

	if err := collection.ForAll(slices.Sorted(maps.Keys(shortGroups)), func(shortName string) error {

		if len(shortGroups[shortName]) > 1 {

			return commonerrors.Newf(commonerrors.ErrConflict, "cannot specify duplicate short argument %v", shortName)

		}

		return nil

	}); err != nil {

		return err

	}

	return nil

}

// processCallCloud enforces that

// callCloud at the root level commands sets the associated arguments as root for all functions except for those storing credentials to keyring (storeToKeyring true)

// callCloud at the function level sets the associated arguments as root for all functions that have callCloud true when all functions have either callCloud true or storeToKeyring true

// callCloud at the function level sets the associated arguments as non-root when some or all functions neither have callCloud true nor storeToKeyring true and root level callCloud is not set

func processCallCloud(cmds *CommandLineCommands) (err error) {

	if reflection.IsEmpty(cmds) {

		return

	}

	shouldPromoteCallCloudToRoot := cmds.HasCloudCommands()

	if shouldPromoteCallCloudToRoot {

		cmds.CallCloud = field.ToOptionalBool(true)

	}

	if hasMixedRootAuth(cmds) {

		err = commonerrors.New(commonerrors.ErrInvalid, "cannot mix function-level callCloud with explicit root APIKey/Host definitions; use top-level callCloud or make all relevant commands use callCloud")

		return

	}

	rootCallCloudEnabled := field.Optional(cmds.CallCloud, false)

	for i := range cmds.Functions {

		fct := cmds.Functions[i]

		if !shouldInjectCallCloudArgs(fct, rootCallCloudEnabled) {

			continue

		}

		subErr := updateCliFunctionArgumentsToCallCloud(&fct, rootCallCloudEnabled)

		if subErr != nil {

			err = subErr

			return

		}

		cmds.Functions[i] = fct

	}

	return

}

// shouldInjectCallCloudArgs reports whether cloud auth arguments should be injected for a command based on the active callCloud mode

func shouldInjectCallCloudArgs(fct CliFunction, callCloudPromotedToRoot bool) bool {

	if callCloudPromotedToRoot {

		return !fct.StoreToKeyring

	}

	return fct.CallCloud

}

// isCallCloudTrue checks if all functions either have CallCloud set to true or are storing credentials to keyring.

func isCallCloudTrue(fcts []CliFunction) bool {

	cmds := &CommandLineCommands{Functions: fcts}

	return cmds.HasCloudCommands()

}

// hasMixedRootAuth reports whether the CLI manifest mixes function-level callCloud usage with explicit root-scoped cloud auth configuration.

func hasMixedRootAuth(cmds *CommandLineCommands) bool {

	if cmds == nil || field.Optional(cmds.CallCloud, false) {

		return false

	}

	hasCallCloud := collection.AnyFunc(cmds.Functions, func(fct CliFunction) bool {

		return fct.CallCloud

	})

	hasExplicitAuth := collection.AnyFunc(cmds.Functions, func(fct CliFunction) bool {

		return collection.AnyFunc(fct.Configuration, func(cfg FunctionConfigFields) bool {

			if !cfg.IsRoot {

				return false

			}

			if cfg.Name == "APIKey" && cfg.MapstructureTag == "api_key" {

				return true

			}

			if cfg.Name == "Host" && cfg.MapstructureTag == "host" {

				return true

			}

			return false

		})

	})

	return hasCallCloud && hasExplicitAuth

}

// ProcessArguments enforces that commands expose long arguments and that the

// resulting long and short CLI argument names remain unique after preprocessing.

func ProcessArguments(ctx context.Context, sdk *SDK) (err error) {

	err = parallelisation.DetermineContextError(ctx)

	if err != nil {

		return

	}

	if sdk == nil {

		err = commonerrors.UndefinedVariable("generator configuration")

		return

	}

	err = processOptionObjectShapes(&sdk.Specification)
	if err != nil {
		return
	}
	err = validateCollectionParameters(sdk)

	if err != nil {

		return

	}

	if !reflection.IsEmpty(sdk.Specification.CommandLineCommands) {

		err = processCallCloud(sdk.Specification.CommandLineCommands)

		if err != nil {

			return

		}

		err = validateSecretParameters(sdk.Specification.CommandLineCommands)

		if err != nil {

			return

		}

		err = processCredentialsCommand(sdk.Specification.CommandLineCommands)

		if err != nil {

			return

		}

		hasCredentialCommands := collection.AnyFunc(sdk.Specification.CommandLineCommands.Functions, func(fct CliFunction) bool {
			return fct.StoreToKeyring
		})
		for i := range sdk.Specification.CommandLineCommands.Functions {

			fct := sdk.Specification.CommandLineCommands.Functions[i]

			for j := range fct.Configuration {

				addOptionCLIEnabledBindings(&sdk.Specification, &fct.Configuration[j])

			}

			if fct.StoreToKeyring && fct.LoadFromKeyring {

				return commonerrors.Newf(commonerrors.ErrInvalid, "Issue with function [%v]: CLI configuration can either be loaded from system's keyring or stored there but not both", fct.Name)

			}

			if !fct.StoreToKeyring {
				if subErr := updateCliFunctionArgumentsToSupportShowConfig(&fct); subErr != nil {
					return subErr
				}
				if subErr := updateCliFunctionArgumentsToSupportRuntimeLogging(&fct); subErr != nil {
					return subErr
				}
				if hasCredentialCommands {
					// Persistent flags would also be inherited by credentials commands.
					fct.Configuration = collection.Map(fct.Configuration, func(param FunctionConfigFields) FunctionConfigFields {
						if slices.Contains(syntheticCLIConfigurationNames, param.Name) {
							param.IsRoot = false
						}
						return param
					})
				}
			}

			if fct.UsesSummary(sdk.Specification.CommandLineCommands) {

				subErr := updateCliFunctionArgumentsToSupportSummary(&fct)

				if subErr != nil {

					return subErr

				}

			}

			if fct.UsesResult() {

				subErr := updateCliFunctionArgumentsToSupportResult(&fct)

				if subErr != nil {

					return subErr

				}

			}

			if fct.LoadFromKeyring {

				subErr := updateCliFunctionArgumentsToLoadFromKeyring(&fct)

				if subErr != nil {

					return subErr

				}

			}

			subErr := collection.ForAll(fct.Configuration, func(param FunctionConfigFields) error {

				subErr := collection.ForAll(param.Bindings, func(binding Binding) error {

					return processArguments(binding.Arg, binding.MapstructureTag)

				})

				if subErr != nil {

					return subErr

				}

				return processArguments(param.Arg, &param.MapstructureTag)

			})

			if subErr != nil {

				return subErr

			}

			if subErr = validateCLIArgumentBindingUniqueness(fct); subErr != nil {

				return subErr

			}

			sdk.Specification.CommandLineCommands.Functions[i] = fct

		}

	}

	return

}

func ProcessConstraintMirrors(ctx context.Context, sdk *SDK) (err error) {

	err = parallelisation.DetermineContextError(ctx)

	if err != nil {

		return

	}

	if sdk == nil {

		err = commonerrors.UndefinedVariable("generator configuration")

		return

	}

	sdk.Specification.ApplyConstraintMirrors()

	return

}

func updateCliFunctionArgumentsToLoadFromKeyring(fct *CliFunction) error {

	args := map[string]FunctionConfigFields{

		noKeyringArgument: {

			ArgShort: nil,

			Description: "Disable loading configuration from the system keyring",

			IsRoot: false,

			LangType: "bool",

			MapstructureTag: toSnakeCase(noKeyringArgument),

			Name: noKeyringArgument,

			Pattern: nil,

			Reference: false,

			Required: false,
		},
	}

	return updateCliFunctionArguments(fct, args)

}

func updateCliFunctionArgumentsToSupportShowConfig(fct *CliFunction) error {

	args := map[string]FunctionConfigFields{

		showConfigArgument: {

			Description: "Show the effective configuration used by this command before execution.",

			IsRoot: true,

			LangType: string(BuiltInLangTypeBool),

			MapstructureTag: showConfigMapstructureTag,

			Name: showConfigArgument,

			Required: false,
		},
	}

	return updateCliFunctionArguments(fct, args)

}

func updateCliFunctionArgumentsToSupportSummary(fct *CliFunction) error {

	args := map[string]FunctionConfigFields{

		summaryArgument: {

			Description: "Write a human-readable summary to the selected destination.",

			DefaultValue: field.ToOptionalString(SummaryDestinationOutput.String()),

			Enum: []string{SummaryDestinationFile.String(), SummaryDestinationGithub.String(), SummaryDestinationOutput.String(), SummaryDestinationNone.String()},

			IsRoot: false,

			LangType: string(BuiltInLangTypeString),

			MapstructureTag: summaryMapstructureTag,

			Name: summaryArgument,

			Required: false,
		},

		summaryFileArg: {

			Description: "Path to the summary file when summary is set to file",

			IsRoot: false,

			LangType: string(BuiltInLangTypeFilepath),

			MapstructureTag: summaryFileMapstructureTag,

			Name: summaryFileArg,

			Required: false,

			Constraints: &ParameterConstraints{

				DependentRequired: []string{summaryArgument},

				RequiredWhen: &ParameterValueConstraint{

					Operator: ParameterValueConstraintOperatorEquals,

					Parameter: summaryArgument,

					Value: SummaryDestinationFile.String(),
				},
			},
		},
	}

	return updateCliFunctionArguments(fct, args)

}

func updateCliFunctionArgumentsToSupportResult(fct *CliFunction) error {

	args := map[string]FunctionConfigFields{

		resultOutputArgument: {

			Description: "Select the output format for the command result.",

			DefaultValue: field.ToOptionalString(defaultCLIResultOutputMode),

			Enum: []string{resultOutputModeHuman.String(), resultOutputModeJSON.String(), resultOutputModeYAML.String()},

			IsRoot: false,

			LangType: string(BuiltInLangTypeString),

			MapstructureTag: resultOutputMapstructureTag,

			Name: resultOutputArgument,

			Required: false,
		},

		resultOutputFileArgument: {

			Description: "Write machine-readable result output to the selected destination. Use `-` to write to standard output explicitly. This is only valid when output format is json or yaml. When a file path is used, the destination file is created or truncated immediately before writing the result, so an existing file is reset even if the later write fails.",

			IsRoot: false,

			LangType: string(BuiltInLangTypeFilepath),

			MapstructureTag: resultOutputFileMapstructureTag,

			Name: resultOutputFileArgument,

			Required: false,

			Constraints: &ParameterConstraints{

				DependentRequired: []string{resultOutputArgument},

				ForbiddenWhen: &ParameterValueConstraint{

					Operator: ParameterValueConstraintOperatorEquals,

					Parameter: resultOutputArgument,

					Value: resultOutputModeHuman.String(),
				},

				ParameterValue: &ParameterValueComparisonConstraint{

					Parameter: loggerFileArg,

					Operator: ParameterValueComparisonConstraintOperatorNotEquals,

					When: ParameterValueComparisonConstraintWhenNotEmpty,
				},
			},
		},
	}

	if err := updateCliFunctionArguments(fct, args); err != nil {

		return err

	}

	fct.Configuration = collection.MapRef(fct.Configuration, func(cfg *FunctionConfigFields) *FunctionConfigFields {

		if !isLoggerArgument(cfg) {

			return cfg

		}

		if cfg.Constraints == nil {

			cfg.Constraints = &ParameterConstraints{}

		}

		cfg.Constraints.RequiredValuesWhen = []ParameterRequiredValuesConstraint{

			{

				Parameter: resultOutputFileArgument,

				Operator: ParameterRequiredValuesConstraintOperatorAbsent,

				RequiredValues: []any{runtimeLoggerModeConsole.String(), runtimeLoggerModePlain.String(), runtimeLoggerModeRich.String(), runtimeLoggerModeJSON.String(), runtimeLoggerModeQuiet.String(), runtimeLoggerModeFile.String(), runtimeLoggerModeNone.String(), runtimeLoggerModeCustom.String(), runtimeLoggerModeStderr.String()},
			},

			{

				Parameter: resultOutputFileArgument,

				Operator: ParameterRequiredValuesConstraintOperatorEquals,

				Value: stdoutArgumentValue,

				RequiredValues: []any{runtimeLoggerModeConsole.String(), runtimeLoggerModePlain.String(), runtimeLoggerModeRich.String(), runtimeLoggerModeJSON.String(), runtimeLoggerModeQuiet.String(), runtimeLoggerModeFile.String(), runtimeLoggerModeNone.String(), runtimeLoggerModeCustom.String(), runtimeLoggerModeStderr.String()},
			},
		}

		return cfg

	})

	return nil

}

func updateCliFunctionArgumentsToSupportRuntimeLogging(fct *CliFunction) error {

	args := map[string]FunctionConfigFields{

		loggerArgument: {

			Description: "Select the implementation used for normal runtime logs. `console` writes standard human-readable logs. `plain` writes plain log lines without prefixes. `rich` writes styled human-readable logs with timestamps. `json` writes structured JSON logs. `quiet` only writes errors while otherwise behaving like the console logger. `file` writes logs to `logger_file`. `none` disables normal runtime logs. `custom` uses the application-registered logger. `stderr` writes console logs to standard error and keeps them enabled alongside JSON or YAML results on stdout.",

			DefaultValue: field.ToOptionalString(defaultCLILoggerMode),

			Enum: []string{runtimeLoggerModeConsole.String(), runtimeLoggerModePlain.String(), runtimeLoggerModeRich.String(), runtimeLoggerModeJSON.String(), runtimeLoggerModeQuiet.String(), runtimeLoggerModeFile.String(), runtimeLoggerModeNone.String(), runtimeLoggerModeCustom.String(), runtimeLoggerModeStderr.String()},

			IsRoot: true,

			LangType: string(BuiltInLangTypeString),

			MapstructureTag: loggerMapstructureTag,

			Name: loggerArgument,

			Required: false,
		},

		loggerFileArg: {

			Description: "Path to write normal runtime logs when logger is set to file.",

			IsRoot: true,

			LangType: string(BuiltInLangTypeFilepath),

			MapstructureTag: loggerFileMapstructureTag,

			Name: loggerFileArg,

			Required: false,

			Constraints: &ParameterConstraints{

				RequiredWhen: &ParameterValueConstraint{

					Operator: ParameterValueConstraintOperatorEquals,

					Parameter: loggerArgument,

					Value: runtimeLoggerModeFile.String(),
				},

				ForbiddenWhen: &ParameterValueConstraint{

					Operator: ParameterValueConstraintOperatorNotEquals,

					Parameter: loggerArgument,

					Value: runtimeLoggerModeFile.String(),
				},
			},
		},

		annotationArgument: {

			Description: "Select the implementation used for structured annotations such as errors, warnings, and notices.",

			DefaultValue: field.ToOptionalString(defaultCLIAnnotationMode),

			Enum: []string{runtimeAnnotationModeGithub.String(), runtimeAnnotationModeNone.String()},

			IsRoot: true,

			LangType: string(BuiltInLangTypeString),

			MapstructureTag: syntheticCLIMapstructureTagAnnotation.String(),

			Name: annotationArgument,

			Required: false,
		},
	}

	return updateCliFunctionArguments(fct, args)

}

func updateCliFunctionArgumentsToCallCloud(fct *CliFunction, isRoot bool) error {

	if fct == nil {

		return commonerrors.UndefinedVariable("command line function")

	}

	fct.LoadFromKeyring = !fct.StoreToKeyring

	args := map[string]FunctionConfigFields{

		"APIKey": {

			ArgShort: field.ToOptionalStringOrNilIfEmpty("k"),

			Description: "An API key enabling the use of the online services",

			IsRoot: isRoot,

			LangType: "string",

			MapstructureTag: "api_key",

			Name: "APIKey",

			Pattern: field.ToOptionalStringOrNilIfEmpty(`^[!-~\w]+[!-~\w\s]*$`),

			Reference: false,

			Required: true,

			Secret: true,
		},

		"Host": {

			Arg: nil,

			ArgShort: nil,

			Bindings: nil,

			Condition: "",

			DefaultValue: field.ToOptionalStringOrNilIfEmpty("https://all.api.keil.arm.com"),

			Description: "The host to use for accessing the online services",

			Hidden: false,

			IsRoot: isRoot,

			JsonTag: nil,

			LangType: "host",

			MapstructureTag: "host",

			Name: "Host",

			Pattern: nil,

			Reference: false,

			Required: true,
		},
	}

	return updateCliFunctionArguments(fct, args)

}

func updateCliFunctionArguments(fct *CliFunction, additionalArguments map[string]FunctionConfigFields) error {

	if fct == nil {

		return commonerrors.UndefinedVariable("command line function")

	}

	if additionalArguments == nil {

		additionalArguments = make(map[string]FunctionConfigFields)

	}

	existingArguments := collection.Reduce(fct.Configuration, map[string]FunctionConfigFields{}, func(acc map[string]FunctionConfigFields, cfg FunctionConfigFields) map[string]FunctionConfigFields {

		acc[cfg.Name] = cfg

		return acc

	})

	mergedArguments := mapsUtils.Merge(additionalArguments, existingArguments)

	fct.Configuration = slices.Collect(maps.Values(mergedArguments))

	slices.SortFunc(fct.Configuration, func(a, b FunctionConfigFields) int {

		return compareArgs(a.Name, b.Name)

	})

	return nil

}

type ArgDefinition struct {
	Name string

	Value string

	NoLint bool
}

type FlagRegistration struct {
	FlagLine string

	BindingEnv string

	ArgVar string
}

type ArgFlagBindingInfo struct {
	EnvVar string

	FlagBindings []string
}

// FlagConstraintRegistration describes one generated Cobra flag-constraint call.

type FlagConstraintRegistration struct {
	CommandVar string

	Method string

	FlagArgs []string
}

// Statement renders the Cobra flag-constraint registration as Go source.

func (registration *FlagConstraintRegistration) Statement() string {

	if registration == nil {

		return ""

	}

	if reflection.IsEmpty(registration.CommandVar) || reflection.IsEmpty(registration.Method) || reflection.IsEmpty(registration.FlagArgs) {

		return ""

	}

	return fmt.Sprintf("%s.%s(%s)", registration.CommandVar, registration.Method, strings.Join(registration.FlagArgs, ", "))

}

func getArgName(prefix, cfgName, bindingName string, isRoot bool) string {

	if isRoot {

		return fmt.Sprintf("root%vArg", bindingName)

	}

	return fmt.Sprintf("%v%v%vArg", toCamelCase(prefix), toPascalCase(cfgName), toPascalCase(bindingName))

}

func buildFlagLine(isRoot, hidden bool, funcName, flagType, argName, argShort, zeroVal, desc, deprecationMessage string) string {

	cmdPrefix := "rootCmd.PersistentFlags()"

	if !isRoot {

		cmdPrefix = fmt.Sprintf("%v.Flags()", funcName)

	}

	postRegistrationLines := []string{}

	if hidden {

		postRegistrationLines = append(postRegistrationLines, fmt.Sprintf("_ = %v.MarkHidden(%v)", cmdPrefix, argName))

	}

	if reflection.IsNotEmpty(deprecationMessage) {

		postRegistrationLines = append(postRegistrationLines, fmt.Sprintf("_ = %v.MarkDeprecated(%v, %v)", cmdPrefix, argName, withQuote(deprecationMessage)))

	}

	var registration string

	if reflection.IsNotEmpty(argShort) {

		registration = fmt.Sprintf(`%v.%vP(%v, "%v", %v, %v)`, cmdPrefix, flagType, argName, argShort, zeroVal, withQuote(desc))

	} else {

		registration = fmt.Sprintf(`%v.%v(%v, %v, %v)`, cmdPrefix, flagType, argName, zeroVal, withQuote(desc))

	}

	if len(postRegistrationLines) == 0 {

		return registration

	}

	var builder strings.Builder

	builder.WriteString(registration)

	builder.WriteString("\n")

	builder.WriteString(strings.Join(postRegistrationLines, "\n"))

	return builder.String()

}

func getBindingEnv(cfgMapstructureTag string, bindingMapstructureTag *string, prefix string) string {

	if !reflection.IsEmpty(bindingMapstructureTag) {

		return fmt.Sprintf("%v%v", prefix, *bindingMapstructureTag)

	}

	return cfgMapstructureTag

}

func addFlagLookup(flagLookupMap map[string][]string, envVar, flagPtr string) {

	flagLookupMap[envVar] = append(flagLookupMap[envVar], flagPtr)

}

func determineNameFromPointer(arg *string, variableName string) (name string, err error) {

	name = field.Optional(arg, "")

	if reflection.IsEmpty(name) {

		err = commonerrors.UndefinedVariable(variableName)

		return

	}

	return

}

func determineName(name string, variableName string) (nameOut string, err error) {

	if reflection.IsEmpty(name) {

		err = commonerrors.UndefinedVariable(variableName)

		return

	}

	nameOut = name

	return

}

func parseBindingToFlag(cliFunc CliFunction, cfg FunctionConfigFields, binding Binding) (flagLine, envVar, flagString, argName string, err error) {

	funcName := fmt.Sprintf("%vCmd", strings.ToLower(cliFunc.Name))

	prefix := fmt.Sprintf("%v_", cfg.MapstructureTag)

	bindingName, err := determineNameFromPointer(binding.Name, "name")

	if err != nil {

		return

	}

	langType, err := determineNameFromPointer(binding.LangType, "lang_type")

	if err != nil {

		return

	}

	flagType, zeroVal := cliFlagTypeAndZeroValue(langType, binding.List)

	description := binding.Description

	if cfg.IsRoot {

		description = &cfg.Description

	}

	desc, err := determineNameFromPointer(description, "description")

	if err != nil {

		return

	}

	example := cfg.Example

	if !reflection.IsEmpty(binding.Example) {

		example = binding.Example

	}

	examples := cfg.Examples

	if reflection.IsNotEmpty(binding.Examples) {

		examples = binding.Examples

	}

	desc = descriptionWithMetadata(desc, cfg.EffectiveEnum(), example, examples)

	argShort := field.Optional(binding.ArgShort, "")

	argName = getArgName(cliFunc.Name, cfg.Name, bindingName, cfg.IsRoot)

	flagLine = buildFlagLine(cfg.IsRoot, binding.Hidden, funcName, flagType, argName, argShort, zeroVal, desc, cobraDeprecationMessage(cfg.DeprecationNotice))

	if cfg.IsRoot {

		envVar, err = determineNameFromPointer(binding.MapstructureTag, "mapstructure_tag")

		if err != nil {

			return

		}

	} else {

		envVar = getBindingEnv(cfg.MapstructureTag, binding.MapstructureTag, prefix)

	}

	flagString = fmt.Sprintf("%v.Flags().Lookup(%v)", funcName, argName)

	return

}

func parseNonBindingToFlag(cliFunc CliFunction, cfg FunctionConfigFields) (envVar, flagLine, flagString, argName string, err error) {

	langType, err := determineName(cfg.LangType, "lang_type")

	if err != nil {

		return

	}

	flagType, zeroVal := cliFlagTypeAndZeroValue(langType, cfg.List)

	desc, err := determineName(cfg.Description, "description")

	if err != nil {

		return

	}

	desc = descriptionWithMetadata(desc, cfg.EffectiveEnum(), cfg.Example, cfg.Examples)

	argShort := ""

	if cfg.ArgShort != nil {

		argShort = *cfg.ArgShort

	}

	funcName := fmt.Sprintf("%vCmd", strings.ToLower(cliFunc.Name))

	argName = getArgName(cliFunc.Name, "", cfg.Name, cfg.IsRoot)

	flagLine = buildFlagLine(cfg.IsRoot, cfg.Hidden, funcName, flagType, argName, argShort, zeroVal, desc, cobraDeprecationMessage(cfg.DeprecationNotice))

	envVar = cfg.MapstructureTag

	if !cfg.IsRoot {

		envVar, err = determineName(cfg.MapstructureTag, "mapstructure_tag")

		if err != nil {

			return

		}

	}

	flagString = fmt.Sprintf("%v.Flags().Lookup(%v)", funcName, argName)

	return

}

func cliFlagTypeAndZeroValue(langType string, list bool) (flagType string, zeroVal string) {
	if list && convertLangType(baseLangType(langType)) == stringLangType {
		return "StringSlice", "[]string{}"
	}

	if !isBuiltInManifestLangType(langType) {

		return "String", `""`

	}

	return argFlagType(langType), determineZeroValue(langType)

}

func preComputeArgNames(cmds *CommandLineCommands, isRoot bool) (out []ArgDefinition, err error) {

	if cmds == nil {

		return

	}

	seen := make(map[string]bool)

	for _, cliFunc := range cmds.Functions {

		for _, cfg := range cliFunc.Configuration {

			if cfg.IsRoot != isRoot {

				continue

			}

			parentName := replaceUnderscores(cfg.Name)

			if len(cfg.Bindings) > 0 {

				for _, binding := range cfg.Bindings {

					bindingName, subErr := determineNameFromPointer(binding.Name, "name")

					if subErr != nil {

						err = subErr

						return

					}

					argName := getArgName(cliFunc.Name, cfg.Name, bindingName, isRoot)

					if seen[argName] {

						continue

					}

					seen[argName] = true

					var value string

					switch {

					case !reflection.IsEmpty(binding.Arg):

						value = *binding.Arg

					case !reflection.IsEmpty(binding.MapstructureTag):

						value = replaceUnderscores(*binding.MapstructureTag)

					default:

						value = parentName

					}

					if reflection.IsEmpty(value) {

						err = commonerrors.UndefinedVariable("value")

						return

					}

					out = append(out, ArgDefinition{

						Name: argName,

						Value: value,

						NoLint: binding.Secret || ignoreLintingError(argName) || ignoreLintingError(value),
					})

				}

			} else {

				argName := getArgName(cliFunc.Name, "", cfg.Name, isRoot)

				if seen[argName] {

					continue

				}

				seen[argName] = true

				var value string

				if !reflection.IsEmpty(cfg.Arg) {

					value = *cfg.Arg

				} else {

					value = replaceUnderscores(cfg.MapstructureTag)

				}

				if reflection.IsEmpty(value) {

					err = commonerrors.UndefinedVariable("value")

					return

				}

				out = append(out, ArgDefinition{

					Name: argName,

					Value: value,

					NoLint: cfg.Secret || ignoreLintingError(argName) || ignoreLintingError(value),
				})

			}

		}

	}

	slices.SortFunc(out, func(a, b ArgDefinition) int {

		return compareArgs(a.Name, b.Name)

	})

	return

}

// PreComputeFlagsAndBindings will determine the arguments and how to bind them to the environment variables for the non-root command line functions

func PreComputeFlagsAndBindings(cmds *CommandLineCommands) (flagRegistrations []FlagRegistration, bindings []ArgFlagBindingInfo, err error) {

	if cmds == nil {

		return

	}

	flagLookupMap := make(map[string][]string)

	for _, cliFunc := range cmds.Functions {

		for _, cfg := range cliFunc.Configuration {

			if cfg.IsRoot {

				continue

			}

			if len(cfg.Bindings) > 0 {

				for _, binding := range cfg.Bindings {

					flagLine, envVar, flagName, _, subErr := parseBindingToFlag(cliFunc, cfg, binding)

					if subErr != nil {

						err = subErr

						return

					}

					flagRegistrations = append(flagRegistrations, FlagRegistration{FlagLine: flagLine})

					addFlagLookup(flagLookupMap, envVar, flagName)

				}

			} else {

				envVar, flagLine, flagString, _, subErr := parseNonBindingToFlag(cliFunc, cfg)

				if subErr != nil {

					err = subErr

					return

				}

				flagRegistrations = append(flagRegistrations, FlagRegistration{FlagLine: flagLine})

				addFlagLookup(flagLookupMap, envVar, flagString)

			}

		}

	}

	for envVar, flagBindings := range flagLookupMap {

		bindings = append(bindings, ArgFlagBindingInfo{

			EnvVar: envVar,

			FlagBindings: flagBindings,
		})

	}

	slices.SortFunc(flagRegistrations, func(a, b FlagRegistration) int {

		return compareArgs(a.ArgVar, b.ArgVar)

	})

	slices.SortFunc(bindings, func(a, b ArgFlagBindingInfo) int {

		return compareEnv(a.EnvVar, b.EnvVar)

	})

	return

}

// PreComputeRootFlagsAndBindings will determine the arguments and how to bind them to the environment variables for the root command line functions

func PreComputeRootFlagsAndBindings(cmds *CommandLineCommands) (flagRegistration []FlagRegistration, bindings []ArgFlagBindingInfo, err error) {

	if cmds == nil {

		return

	}

	flagLookupMap := make(map[string][]string)

	for _, cliFunc := range cmds.Functions {

		for _, cfg := range cliFunc.Configuration {

			if !cfg.IsRoot {

				continue

			}

			if len(cfg.Bindings) > 0 {

				for _, binding := range cfg.Bindings {

					flagLine, bindingEnv, _, argName, subErr := parseBindingToFlag(cliFunc, cfg, binding)

					if subErr != nil {

						err = subErr

						return

					}

					if !reflection.IsEmpty(flagLookupMap[bindingEnv]) {

						continue

					}

					flagRegistration = append(flagRegistration, FlagRegistration{

						FlagLine: flagLine,

						BindingEnv: bindingEnv,

						ArgVar: argName,
					})

					flagLookup := fmt.Sprintf("rootCmd.PersistentFlags().Lookup(%v)", argName)

					addFlagLookup(flagLookupMap, bindingEnv, flagLookup)

				}

			} else {

				bindingEnv, flagLine, _, argName, subErr := parseNonBindingToFlag(cliFunc, cfg)

				if subErr != nil {

					err = subErr

					return

				}

				if !reflection.IsEmpty(flagLookupMap[bindingEnv]) {

					continue

				}

				flagRegistration = append(flagRegistration, FlagRegistration{

					FlagLine: flagLine,

					BindingEnv: bindingEnv,

					ArgVar: argName,
				})

				flagLookup := fmt.Sprintf("rootCmd.PersistentFlags().Lookup(%v)", argName)

				addFlagLookup(flagLookupMap, bindingEnv, flagLookup)

			}

		}

	}

	for envVar, matchingArgs := range flagLookupMap {

		bindings = append(bindings, ArgFlagBindingInfo{

			EnvVar: envVar,

			FlagBindings: matchingArgs,
		})

	}

	slices.SortFunc(flagRegistration, func(a, b FlagRegistration) int {

		return compareArgs(a.ArgVar, b.ArgVar)

	})

	slices.SortFunc(bindings, func(a, b ArgFlagBindingInfo) int {

		return compareEnv(a.EnvVar, b.EnvVar)

	})

	return

}

// PreComputeFlagConstraintRegistrations determines Cobra flag-relationship

// registrations for CLI parameters that declare cross-parameter constraints.

func PreComputeFlagConstraintRegistrations(cmds *CommandLineCommands) (out []FlagConstraintRegistration, err error) {

	return cmds.FlagConstraintRegistrations()

}

// PrecomputeArgNames will determine the names of the command line arguments so they match the flag bindings for the non-root command line functions

func PrecomputeArgNames(cmds *CommandLineCommands) (out []ArgDefinition, err error) {

	return preComputeArgNames(cmds, false)

}

// PrecomputeRootArgNames will determine the names of the command line arguments so they match the flag bindings for the root command line functions

func PrecomputeRootArgNames(cmds *CommandLineCommands) (out []ArgDefinition, err error) {

	return preComputeArgNames(cmds, true)

}

func compareArgs(a, b string) int {

	return strings.Compare(toPascalCase(a), toPascalCase(b))

}

func compareEnv(a, b string) int {

	return strings.Compare(toSnakeCase(a), toSnakeCase(b))

}
