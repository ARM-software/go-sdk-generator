// Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
// SPDX-License-Identifier: Apache-2.0
package generator

import (
	"fmt"
	"go/ast"
	"go/parser"
	"path"
	"slices"
	"strings"
	"text/template"
	"time"
	"unicode"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/ARM-software/golang-utils/utils/collection"
	"github.com/ARM-software/golang-utils/utils/field"
	"github.com/ARM-software/golang-utils/utils/reflection"
)

var documentationFuncMap = template.FuncMap{
	"lowerFirst":                 lowerFirstDescription,
	"descriptionWithDeprecation": descriptionWithDeprecation,
	"deprecationNoticeDetails":   deprecationNoticeDetails,
	"cobraDeprecationMessage":    cobraDeprecationMessage,
	"documentedAdditionalTypeFieldType": func(typeName string, fieldDef EntityField) string {
		return documentedAdditionalTypeFieldType(typeName, &fieldDef)
	},
	"documentedConfigFieldType": func(specName string, cfg ConfigurationOption) string {
		return documentedConfigFieldType(specName, &cfg)
	},
	"cliConfigTestImports":               cliConfigTestImports,
	"shouldAssignCLIConfigTestValue":     shouldAssignCLIConfigTestValue,
	"cliConfigTestForbiddenRule":         cliConfigTestForbiddenRule,
	"firstVisibleCLICommand":             firstVisibleCLICommand,
	"firstVisibleResultCLICommand":       firstVisibleResultCLICommand,
	"documentedInterfaceMethodSignature": documentedInterfaceMethodSignature,
	"documentedCLIOptions":               documentedCLIOptions,
	"documentedCLIOptionsFromConfig":     documentedCLIOptionsFromConfig,
}

type DocumentedCLIOption struct {
	FieldName    string
	FlagName     string
	ShortFlag    string
	EnvVar       string
	Description  string
	Required     bool
	Condition    string
	SharedAcross bool
}

type DocumentedCLIOptionSet []DocumentedCLIOption

func firstVisibleCLICommand(cmds *CommandLineCommands) *CliFunction {
	if cmds == nil {
		return nil
	}
	if cliFunc, found := collection.FirstRef(cmds.Functions, func(cliFunc *CliFunction) bool {
		return cliFunc != nil && !cliFunc.Hidden
	}); found {
		return &cliFunc
	}
	return nil
}

func firstVisibleResultCLICommand(cmds *CommandLineCommands) *CliFunction {
	if cmds == nil {
		return nil
	}
	if cliFunc, found := collection.FirstRef(cmds.Functions, func(cliFunc *CliFunction) bool {
		return cliFunc != nil && !cliFunc.Hidden && cliFunc.UsesResult()
	}); found {
		return &cliFunc
	}
	return nil
}

func ensureSentence(s string) string {
	s = normaliseDescription(s)
	if reflection.IsEmpty(s) {
		return ""
	}
	if collection.AnyFunc([]string{".", "!", "?"}, func(suffix string) bool {
		return strings.HasSuffix(s, suffix)
	}) {
		return s
	}
	return fmt.Sprintf("%s.", s)
}

func deprecationNoticeDetails(notice *DeprecationNotice) string {
	if notice == nil {
		return ""
	}

	parts := []string{fmt.Sprintf("Deprecated since %s.", notice.IssueDate.UTC().Format(time.RFC3339))}
	if notice.RemovalDate != nil {
		parts = append(parts, fmt.Sprintf("Planned removal date: %s.", notice.RemovalDate.UTC().Format(time.RFC3339)))
	}
	if reflection.IsNotEmpty(notice.Replacement) {
		parts = append(parts, fmt.Sprintf("Replacement: %s.", strings.TrimSpace(field.OptionalString(notice.Replacement, ""))))
	}
	if reflection.IsNotEmpty(notice.Description) {
		parts = append(parts, ensureSentence(field.OptionalString(notice.Description, "")))
	}

	return strings.Join(parts, " ")
}

func descriptionWithDeprecation(description string, notice *DeprecationNotice) string {
	description = normaliseDescription(description)
	deprecation := deprecationNoticeDetails(notice)
	if reflection.IsEmpty(deprecation) {
		return description
	}
	if reflection.IsEmpty(description) {
		return deprecation
	}
	return strings.TrimSpace(description + "\nDeprecated: " + deprecation)
}

func cobraDeprecationMessage(notice *DeprecationNotice) string {
	if notice == nil {
		return ""
	}

	parts := []string{}
	if reflection.IsNotEmpty(notice.Replacement) {
		parts = append(parts, fmt.Sprintf("use %s instead", strings.TrimSpace(field.OptionalString(notice.Replacement, ""))))
	}
	parts = append(parts, fmt.Sprintf("deprecated since %s", notice.IssueDate.UTC().Format(time.RFC3339)))
	if notice.RemovalDate != nil {
		parts = append(parts, fmt.Sprintf("planned removal date %s", notice.RemovalDate.UTC().Format(time.RFC3339)))
	}
	if reflection.IsNotEmpty(notice.Description) {
		parts = append(parts, strings.TrimSpace(field.OptionalString(notice.Description, "")))
	}
	return strings.Join(parts, "; ")
}

func lowerFirstDescription(s string) string {
	s = normaliseDescription(s)
	if reflection.IsEmpty(s) {
		return s
	}
	leading := firstDescriptionToken(s)
	if len(leadingUppercasePrefix(leading)) >= 2 {
		return s
	}
	if len(leading) >= 2 && leading == strings.ToUpper(leading) {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToLower(runes[0])
	return string(runes)
}

func firstDescriptionToken(s string) string {
	parts := strings.Fields(normaliseDescription(s))
	if len(parts) == 0 {
		return ""
	}
	return parts[0]
}

func leadingUppercasePrefix(s string) string {
	var token []rune
	for _, r := range s {
		if !unicode.IsUpper(r) {
			break
		}
		token = append(token, r)
	}
	return string(token)
}

func documentedAdditionalTypeFieldType(typeName string, fieldDef *EntityField) string {
	if fieldDef == nil {
		return ""
	}
	if hasEnum(fieldDef.EffectiveEnum()) {
		return parameterTypeFromBase(fieldDef.Reference, fieldDef.List, fieldDef.Iterator, enumValueType(typeName, fieldDef.Name, fieldDef.LangType, fieldDef.List, fieldDef.Iterator, fieldDef.EffectiveEnum()))
	}
	return parameterType(fieldDef.Reference, fieldDef.List, fieldDef.Iterator, fieldDef.LangType)
}

func documentedConfigFieldType(specName string, cfg *ConfigurationOption) string {
	if cfg == nil {
		return ""
	}
	if hasEnum(cfg.EffectiveEnum()) {
		return parameterTypeFromBase(cfg.Reference, cfg.List, cfg.Iterator, enumValueType(specName, cfg.Name, cfg.LangType, cfg.List, cfg.Iterator, cfg.EffectiveEnum()))
	}
	return parameterType(cfg.Reference, cfg.List, cfg.Iterator, cfg.LangType)
}

func documentedInterfaceMethodSignature(method InterfaceMethod) string {
	functionName := toPascalCase(method.Name)
	arguments := append([]string{"ctx context.Context"}, collection.Map(method.Args, func(arg CommandArgument) string {
		argType := parameterType(arg.Reference, arg.List, arg.Iterator, arg.LangType)
		if hasEnum(arg.EffectiveEnum()) {
			argType = parameterTypeFromBase(arg.Reference, arg.List, arg.Iterator, enumValueType(functionName, arg.Name, arg.LangType, arg.List, arg.Iterator, arg.EffectiveEnum()))
		}
		return fmt.Sprintf("%s %s", toCamelCase(arg.Name), argType)
	})...)

	returns := collection.Map(method.Returns, func(ret CommandArgument) string {
		retType := parameterType(ret.Reference, ret.List, ret.Iterator, ret.LangType)
		if hasEnum(ret.EffectiveEnum()) {
			retType = parameterTypeFromBase(ret.Reference, ret.List, ret.Iterator, enumValueType(functionName, ret.Name, ret.LangType, ret.List, ret.Iterator, ret.EffectiveEnum()))
		}
		return fmt.Sprintf("%s %s", toCamelCase(ret.Name), retType)
	})

	signature := fmt.Sprintf("%s(%s)", functionName, strings.Join(arguments, ", "))
	if len(returns) == 0 {
		return signature
	}
	if len(returns) == 1 {
		return fmt.Sprintf("%s (%s)", signature, returns[0])
	}
	return fmt.Sprintf("%s (%s)", signature, strings.Join(returns, ", "))
}

func isSyntheticCLIConfigurationName(name string) bool {
	return collection.AnyFunc(syntheticCLIConfigurationNames, func(syntheticName string) bool {
		return syntheticName == name
	})
}

type cliConfigTestImportGroups struct {
	Standard []string
	External []string
}

func cliConfigTestImports(spec *SDKSpecification, toolVersion string, additionalTypesPackages map[string]string) cliConfigTestImportGroups {
	qualifiers := cliConfigTestQualifiers(spec, toolVersion, additionalTypesPackages)
	qualifiers.Append("testing", "errortest", "assert", "require")

	aliases := map[string]string{
		httpUtilsImportPath:       "httpUtils",
		validationUtilsImportPath: "validationUtils",
	}
	usedImports := func(paths []string) []string {
		used := collection.Filter(paths, func(importPath string) bool {
			qualifier := aliases[importPath]
			if reflection.IsEmpty(qualifier) {
				qualifier = path.Base(importPath)
			}
			return qualifiers.Contains(qualifier)
		})
		slices.Sort(used)
		return collection.Map(used, func(importPath string) string {
			return renderImport(aliases[importPath], importPath, false)
		})
	}

	return cliConfigTestImportGroups{
		Standard: usedImports([]string{"crypto/rand", "encoding/hex", "os", "testing", "time"}),
		External: usedImports([]string{
			"github.com/ARM-software/golang-utils/utils/commonerrors",
			"github.com/ARM-software/golang-utils/utils/commonerrors/errortest",
			fieldImportPath,
			filesystemImportPath,
			httpUtilsImportPath,
			"github.com/ARM-software/golang-utils/utils/idgen",
			platformImportPath,
			validationUtilsImportPath,
			xdgImportPath,
			"github.com/stretchr/testify/assert",
			"github.com/stretchr/testify/require",
		}),
	}
}

func cliConfigTestQualifiers(spec *SDKSpecification, toolVersion string, additionalTypesPackages map[string]string) mapset.Set[string] {
	imports := mapset.NewThreadUnsafeSet[string]()
	if spec == nil || spec.CommandLineCommands == nil {
		return imports
	}
	collection.ForEach(spec.CommandLineCommands.Functions, func(fct CliFunction) {
		if !fct.CanGenerateSummaryValidationTest(spec.CommandLineCommands) {
			return
		}
		owner := toPascalCase(fct.Name)
		collection.ForEach(fct.Configuration, func(cfg FunctionConfigFields) {
			testValue := configFieldTestValue(additionalTypesPackages, "", spec.PackageName, toolVersion, owner, cfg)
			if shouldAssignCLIConfigTestValue(cfg, testValue) {
				recordCLIConfigTestSelectors(imports, testValue)
			}
			if rule := cliConfigTestForbiddenRule(fct, cfg); reflection.IsNotEmpty(rule) {
				recordCLIConfigTestSelectors(imports, rule)
				recordCLIConfigTestSelectors(imports, cliConfigFieldType(cfg))
			}
		})
	})
	return imports
}

func recordCLIConfigTestSelectors(imports mapset.Set[string], expression string) {
	expr, err := parser.ParseExpr(expression)
	if err != nil {
		return
	}
	ast.Inspect(expr, func(node ast.Node) bool {
		if selector, ok := node.(*ast.SelectorExpr); ok {
			if qualifier, ok := selector.X.(*ast.Ident); ok {
				imports.Add(qualifier.Name)
			}
		}
		return true
	})
}

func shouldAssignCLIConfigTestValue(cfg FunctionConfigFields, testValue string) bool {
	if !cfg.IsRequired() && cfg.DefaultValue != nil && len(cfg.Bindings) > 0 {
		return false
	}
	if hasEnum(cfg.EffectiveEnum()) || reflection.IsEmpty(testValue) {
		return false
	}
	return !isSyntheticCLIConfigurationName(cfg.Name)
}

// cliConfigTestForbiddenRule reuses the runtime predicate to clear test values
// only when they are forbidden, after all controlling fields are initialised.
func cliConfigTestForbiddenRule(fct CliFunction, cfg FunctionConfigFields) string {
	if cfg.Constraints == nil || cfg.Constraints.ForbiddenWhen == nil || isSyntheticCLIConfigurationName(cfg.Name) {
		return ""
	}
	parameters := collection.Map(fct.Configuration, func(cfg FunctionConfigFields) constrainedParameter {
		parameter := cfg.constrainedParameter()
		parameter.OwnerName = fct.Name
		return parameter
	})
	refs := parameterRefs(parameters)
	return cfg.Constraints.ForbiddenWhen.ValidationRuleLine(refs, parameterPresenceRefs(parameters), parameterByName(parameters),
		fmt.Sprintf("validationUtils.ForbiddenFieldsBy(%s)", refs[cfg.Name]), true)
}

func documentedCLIOptions(cmds *CommandLineCommands, cliFunc CliFunction) DocumentedCLIOptionSet {
	if cmds == nil {
		return nil
	}

	options := DocumentedCLIOptionSet{}
	seen := mapset.NewSet[string]()
	collection.ForEach(cmds.Functions, func(fct CliFunction) {
		collection.ForEach(fct.Configuration, func(cfg FunctionConfigFields) {
			if !cfg.IsRoot || cfg.Hidden {
				return
			}
			collection.ForEach(documentedCLIOptionsFromConfig(field.OptionalString(cmds.RootEnvironmentVar, ""), cfg, true), func(option DocumentedCLIOption) {
				key := option.FlagName + "|" + option.EnvVar
				if seen.Contains(key) {
					return
				}
				seen.Add(key)
				options = append(options, option)
			})
		})
	})

	collection.ForEach(cliFunc.Configuration, func(cfg FunctionConfigFields) {
		if cfg.IsRoot || cfg.Hidden {
			return
		}
		collection.ForEach(documentedCLIOptionsFromConfig(field.OptionalString(cmds.RootEnvironmentVar, ""), cfg, false), func(option DocumentedCLIOption) {
			key := option.FlagName + "|" + option.EnvVar
			if seen.Contains(key) {
				return
			}
			seen.Add(key)
			options = append(options, option)
		})
	})

	return options
}

func (options DocumentedCLIOptionSet) HasAny() bool {
	return len(options) > 0
}

func (options DocumentedCLIOptionSet) First() *DocumentedCLIOption {
	if option, ok := collection.First(options); ok {
		return &option
	}
	return nil
}

func documentedCLIOptionsFromConfig(rootPrefix string, cfg FunctionConfigFields, shared bool) []DocumentedCLIOption {
	if len(cfg.Bindings) == 0 {
		return []DocumentedCLIOption{{
			FieldName:    cfg.Name,
			FlagName:     normalisedCLIArgumentName(cfg, nil),
			ShortFlag:    field.OptionalString(cfg.ArgShort, ""),
			EnvVar:       documentedCLIEnvVar(rootPrefix, documentedCLIEnvSuffix(cfg, nil)),
			Description:  documentedCLIOptionDescription(cfg.Description, cfg.Condition, cfg.EffectiveEnum(), cfg.Example, cfg.Examples, cfg.DeprecationNotice),
			Required:     cfg.IsRequired(),
			Condition:    cfg.Condition,
			SharedAcross: shared,
		}}
	}

	options := make([]DocumentedCLIOption, 0, len(cfg.Bindings))
	collection.ForEach(cfg.Bindings, func(binding Binding) {
		if binding.Hidden {
			return
		}
		description := cfg.Description
		if reflection.IsNotEmpty(binding.Description) {
			description = *binding.Description
		}
		example := cfg.Example
		if reflection.IsNotEmpty(binding.Example) {
			example = binding.Example
		}
		examples := cfg.Examples
		if len(binding.Examples) > 0 {
			examples = binding.Examples
		}
		fieldName := cfg.Name
		if reflection.IsNotEmpty(binding.Name) {
			fieldName = fmt.Sprintf("%s.%s", cfg.Name, *binding.Name)
		}
		options = append(options, DocumentedCLIOption{
			FieldName:    fieldName,
			FlagName:     normalisedCLIArgumentName(cfg, &binding),
			ShortFlag:    field.OptionalString(binding.ArgShort, field.OptionalString(cfg.ArgShort, "")),
			EnvVar:       documentedCLIEnvVar(rootPrefix, documentedCLIEnvSuffix(cfg, &binding)),
			Description:  documentedCLIOptionDescription(description, cfg.Condition, cfg.EffectiveEnum(), example, examples, cfg.DeprecationNotice),
			Required:     cfg.IsRequired(),
			Condition:    cfg.Condition,
			SharedAcross: shared,
		})
	})
	slices.SortFunc(options, func(a, b DocumentedCLIOption) int {
		return strings.Compare(a.FlagName, b.FlagName)
	})
	return options
}

func documentedCLIEnvSuffix(cfg FunctionConfigFields, binding *Binding) string {
	if cfg.IsRoot {
		if binding != nil && reflection.IsNotEmpty(binding.MapstructureTag) {
			return *binding.MapstructureTag
		}
		return cfg.MapstructureTag
	}
	var bindingTag *string
	if binding != nil {
		bindingTag = binding.MapstructureTag
	}
	return getBindingEnv(cfg.MapstructureTag, bindingTag, fmt.Sprintf("%v_", cfg.MapstructureTag))
}

func documentedCLIEnvVar(prefix, suffix string) string {
	if reflection.IsEmpty(suffix) {
		return ""
	}
	parts := collection.Filter([]string{strings.TrimSpace(prefix), strings.TrimSpace(suffix)}, func(part string) bool {
		return reflection.IsNotEmpty(part)
	})
	joined := strings.Join(parts, "_")
	joined = strings.ReplaceAll(joined, "-", "_")
	return strings.ToUpper(joined)
}

func documentedCLIOptionDescription(description, condition string, enum []string, example *string, examples []string, notice *DeprecationNotice) string {
	desc := descriptionWithDeprecation(descriptionWithMetadata(description, enum, example, examples), notice)
	if reflection.IsEmpty(condition) {
		return desc
	}
	return fmt.Sprintf("%s Required when %s.", desc, condition)
}
