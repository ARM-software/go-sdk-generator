/*
 * Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
 * SPDX-License-Identifier: Apache-2.0
 */
package generator

import (
	"fmt"
	"strings"
	"testing"
	"text/template"

	"github.com/go-faker/faker/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/ARM-software/golang-utils/utils/field"
)

func TestTemplateFunctionMapsDoNotOverlap(t *testing.T) {
	owners := map[string]int{}
	for index, functions := range []template.FuncMap{
		sharedFuncMap, additionalTypesFuncMap, configurationFuncMap,
		documentationFuncMap, enumFuncMap, gitHubFuncMap, importFuncMap,
		optionsFuncMap, secretFuncMap, skillFuncMap, validationFuncMap,
	} {
		for name := range functions {
			previous, exists := owners[name]
			require.False(t, exists, "template helper %q is registered in maps %d and %d", name, previous, index)
			owners[name] = index
			assert.Contains(t, templateFuncMap, name, "extension helper must be included in the merged map")
		}
	}
	assert.Len(t, templateFuncMap, len(owners), "all registrations must come from the declared maps")
}

func TestActiveTemplatesParseWithMergedFunctionMap(t *testing.T) {
	entries, err := fs.ReadDir("templates")
	require.NoError(t, err)
	require.NotEmpty(t, entries)
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".tmpl") {
			continue
		}
		// This legacy template is not registered in generate.go and already
		// references undefined showConfig marker helpers before this refactor.
		if entry.Name() == "wrapper.cli_test.go.tmpl" {
			continue
		}
		t.Run(entry.Name(), func(t *testing.T) {
			_, err := template.New("test").Funcs(templateFuncMap).ParseFS(fs, "templates/"+entry.Name())
			require.NoError(t, err)
		})
	}
}

func TestLangTypeValidationRule(t *testing.T) {
	assert.Equal(t, ", validationUtils.IsPort", argValidationRule("port"))
	assert.Equal(t, ", validationUtils.IsURI", argValidationRule("uri"))
	assert.Equal(t, ", validationUtils.IsPathParameter", argValidationRule("pathParameter"))
	assert.Equal(t, ", jsonutils.IsValidJSON", argValidationRule("validJSON"))
	assert.Equal(t, ", filesystem.NewOSPathValidationRule(true)", argValidationRule("filepath"))
	assert.Equal(t, ", filesystem.NewOSPathExistRule(true)", argValidationRule("existingFilepath"))
	assert.Equal(t, ", is.UUID", argValidationRule("uuid"))
	assert.Equal(t, ", is.URL", argValidationRule("host"))
	assert.Empty(t, argValidationRule("string"))
	assert.Empty(t, argValidationRule(faker.Word()))
}

func TestArgFlagType(t *testing.T) {
	assert.Equal(t, "StringSlice", argFlagType("[]string"))
	assert.Equal(t, "StringSlice", argFlagType(" []string "))
}

func TestZeros(t *testing.T) {
	assert.Equal(t, "0", determineZeroValue("port"))
	assert.Equal(t, `""`, determineZeroValue("uuid"))
	assert.Equal(t, `""`, determineZeroValue("host"))
	assert.Equal(t, `""`, determineZeroValue("email"))
	assert.Equal(t, `""`, determineZeroValue("string"))
	assert.Equal(t, "0.0", determineZeroValue("float64"))
	assert.Equal(t, "nil", determineZeroValue("any"))
	assert.Equal(t, `"{}"`, determineZeroValue("json"))
	assert.Equal(t, "[]byte{}", determineZeroValue("hex"))
	assert.Equal(t, "false", determineZeroValue("bool"))
	assert.Equal(t, "[]string{}", determineZeroValue("[]string"))
}

func TestNowYear(t *testing.T) {
	require.NotEmpty(t, nowYear())
}

func TestQuoteDescription(t *testing.T) {
	assert.Equal(t, "\"first line\\nsecond line\"", quoteDescription("first line\nsecond line\n"))
}

func TestGoComment(t *testing.T) {
	assert.Equal(t, "\t// Field is first line\n\t// second line", goComment("\t", "Field is first line\nsecond line\n"))
	assert.Equal(t, "//", goComment("", "\n\n"))
}

func TestNormaliseDescriptionWindowsLineEndings(t *testing.T) {
	assert.Equal(t, "first line\nsecond line", normaliseDescription("  first line\r\nsecond line\r\n"))
	assert.Equal(t, "single line", normaliseDescription("single line\r\n"))
}

func TestToURIEncoded(t *testing.T) {
	assert.Equal(t, "Apache%202.0", toURIEncoded("Apache 2.0"))
}

func TestNormaliseActionName(t *testing.T) {
	assert.Equal(t, "go-sdk-generator-action", normaliseActionName("Go SDK Generator"))
	assert.Equal(t, "verify-cmsis-example-sdk-action", normaliseActionName("verify_cmsis example.sdk"))
	assert.Equal(t, "go-sdk-generator-action", normaliseActionName("go-sdk-generator-action"))
	assert.Equal(t, "go-sdk-generator-action", normaliseActionName("Go SDK Generator Action"))
	assert.Equal(t, "action", normaliseActionName("   ---   "))
}

func TestNormaliseActionDirectoryName(t *testing.T) {
	assert.Equal(t, "go-sdk-generator", normaliseActionDirectoryName("Go SDK Generator"))
	assert.Equal(t, "verify-cmsis-example-sdk", normaliseActionDirectoryName("verify_cmsis example.sdk"))
	assert.Equal(t, "go-sdk-generator-action", normaliseActionDirectoryName("go-sdk-generator-action"))
	assert.Equal(t, "action", normaliseActionDirectoryName("   ---   "))
}

func TestDefaults(t *testing.T) {
	assert.Equal(t, "56", defaultValue("port", "56"))
	assert.Equal(t, "56", defaultValue("port", 56))
	assert.Equal(t, `"bf095257-14b5-4e4d-ac40-2134fe27f331"`, defaultValue("uuid", "bf095257-14b5-4e4d-ac40-2134fe27f331"))
	assert.Equal(t, `"https://blah.com"`, defaultValue("host", "https://blah.com"))
	assert.Equal(t, `"adrian.cabarbaye@arm.com"`, defaultValue("email", "adrian.cabarbaye@arm.com"))
	assert.Equal(t, `""`, defaultValue("string", ""))
	assert.Equal(t, `func() string{return ""}`, defaultValue("string", `func() string{return ""}`))
	assert.Equal(t, "0.0", defaultValue("float64", "0.0"))
	assert.Equal(t, "0.0", defaultValue("float64", 0.0))
	assert.Equal(t, "51.45494", defaultValue("float64", 51.45494))
	assert.Equal(t, "0.0", defaultValue("decimal", "0.0"))
	assert.Equal(t, "0.0", defaultValue("decimal", 0.0))
	assert.Equal(t, "51.45494", defaultValue("decimal", 51.45494))
	assert.Equal(t, "nil", defaultValue("any", "nil"))
	assert.Equal(t, `"{\"test\":1}"`, defaultValue("json", `{"test":1}`))
	assert.Equal(t, `[]byte("aaffbb77")`, defaultValue("[]byte", "aaffbb77"))
	assert.Equal(t, "func() []byte {\nvalues, _ := hex.DecodeString(\"aaffbb77\")\nreturn values\n}()", defaultValue("hex", "aaffbb77"))
	assert.Equal(t, "func() time.Duration {\nduration, _ := time.ParseDuration(\"5m\")\nreturn duration\n}()", defaultValue("duration", "5m"))
	assert.Equal(t, "5 * time.Minute", defaultValue("duration", "5 * time.Minute"))
	assert.Equal(t, "false", defaultValue("bool", "false"))
	assert.Equal(t, requestConfigurationType, convertLangType(connectionLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(onlineTargetLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(protectedConnectionLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(serviceLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(serverLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(protectedServiceLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(protectedServerLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(behindAuthConnectionLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(behindAuthServiceLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(behindAuthServerLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(serviceBehindAuthLangType))
	assert.Equal(t, requestConfigurationType, convertLangType(serverBehindAuthLangType))
	assert.Equal(t, "HALLink", convertLangType("HalLink"))
	assert.Equal(t, "[]HALLink", convertLangType("[]HalLink"))
	assert.Equal(t, "types.HALLink", convertLangType("types.HalLink"))
	assert.Equal(t, "*types.HALLink", convertLangType("*types.HalLink"))
	assert.Equal(t, "*encryption.HybridAESRSAEncryptedPayload", convertLangType("*encryption.HybridAESRSAEncryptedPayload"))
	assert.Equal(t, "credentials.IFPGAAgentCredentials", convertLangType("credentials.IFPGAAgentCredentials"))
}

func TestDefaultsWithMultilines(t *testing.T) {
	assert.Equal(t, `"test value"`, defaultValue("string", "test value\n"))
	assert.Equal(t, `"test value"`, defaultValue("string", "test value\n\n"))
	assert.Equal(t, `"test value"`, defaultValue("string", "  test value  \n"))
	assert.Equal(t, `"test value"`, defaultValue("string", "  test value\r\n"))
	assert.Equal(t, "func(){}", defaultValue("string", "func(){}\n"))
	assert.Equal(t, "123", defaultValue("int", "123\n"))
	assert.Equal(t, "42.5", defaultValue("float64", "42.5\n"))
	assert.Equal(t, "5 * time.Minute", defaultValue("duration", "5 * time.Minute\n"))
	assert.Equal(t, `"{\"test\":1}"`, defaultValue("json", "{\"test\":1}\n"))
}

func TestDefaultValueForStrings(t *testing.T) {
	assert.Equal(t, `func() string{return ""}`, defaultValueForStrings(`func() string{return ""}`))
	assert.Equal(t, "filesystem.TempDirectory()", defaultValueForStrings(" tempdir "))
	assert.Equal(t, "xdg.BinHome", defaultValueForStrings("bindir"))
	assert.Equal(t, "xdg.CacheHome", defaultValueForStrings("cache"))
	assert.Equal(t, "xdg.ConfigHome", defaultValueForStrings("configuration"))
	assert.Equal(t, "rand.Text()", defaultValueForStrings("random"))
	assert.Equal(t, "time.Now().UTC().Format(time.RFC3339)", defaultValueForStrings("now"))
	assert.Equal(t, `"literal"`, defaultValueForStrings("literal"))
	assert.Contains(t, defaultValueForStrings("hostname"), "os.Hostname()")
	assert.Contains(t, defaultValueForStrings("uuid"), "idgen.GenerateUUID4()")
	assert.Contains(t, defaultValueForStrings("here"), "filesystem.CurrentDirectory()")
	assert.Contains(t, defaultValueForStrings("cwd"), "filesystem.CurrentDirectory()")
	assert.Contains(t, defaultValueForStrings("home"), "os.UserHomeDir()")
	assert.Contains(t, defaultValueForStrings("      Maddy      's home"), `platform.GetHomeDirectory("Maddy")`)
}

func TestDefaultFieldValueForConnections(t *testing.T) {
	assert.Equal(t, "func() httpUtils.RequestConfiguration {\nrequest := *httpUtils.DefaultHTTPRequestConfiguration(\"example-tool/0.0.0\")\nrequest.Host = \"https://some-mcp.org/mcp\"\nreturn request\n}()", defaultFieldValue(nil, "", "example-tool", "0.0.0", "", "", connectionLangType, nil, "https://some-mcp.org/mcp", false))
	assert.Equal(t, "func() *httpUtils.RequestConfiguration {\nrequest := httpUtils.DefaultHTTPRequestWithAuthorisationConfigurationEnforced(\"example-tool/0.0.0\")\nrequest.Authorisation.Scheme = httpUtils.AuthorisationSchemeBearer\nrequest.Host = \"https://some-mcp.org/mcp\"\nreturn request\n}()", defaultFieldValue(nil, "", "example-tool", "0.0.0", "", "", protectedConnectionLangType, nil, "https://some-mcp.org/mcp", true))
	assert.Equal(t, "func() httpUtils.RequestConfiguration {\nrequest := *httpUtils.DefaultHTTPRequestConfiguration(\"example-tool/0.0.0\")\nrequest.Host = \"https://some-service.org/api\"\nreturn request\n}()", defaultFieldValue(nil, "", "example-tool", "0.0.0", "", "", serviceLangType, nil, "https://some-service.org/api", false))
	assert.Equal(t, "func() *httpUtils.RequestConfiguration {\nrequest := httpUtils.DefaultHTTPRequestWithAuthorisationConfigurationEnforced(\"example-tool/0.0.0\")\nrequest.Authorisation.Scheme = httpUtils.AuthorisationSchemeBearer\nrequest.Host = \"https://some-service.org/api\"\nreturn request\n}()", defaultFieldValue(nil, "", "example-tool", "0.0.0", "", "", behindAuthServiceLangType, nil, "https://some-service.org/api", true))
	assert.Equal(t, "func() *httpUtils.RequestConfiguration {\nrequest := httpUtils.DefaultHTTPRequestWithAuthorisationConfigurationEnforced(\"example-tool/0.0.0\")\nrequest.Authorisation.Scheme = httpUtils.AuthorisationSchemeBearer\nrequest.Host = \"https://some-service.org/api\"\nreturn request\n}()", defaultFieldValue(nil, "", "example-tool", "0.0.0", "", "", serviceBehindAuthLangType, nil, "https://some-service.org/api", true))
}

func TestDefaultFieldValueForEnums(t *testing.T) {
	enumValues := []string{"draft", "published"}
	assert.Equal(t, `DocumentStatusDraft`, defaultFieldValue(nil, "", "example-tool", "0.0.0", "Document", "Status", "string", enumValues, "draft", false))
	assert.Equal(t, "func() *DocumentStatus {\nvalue := DocumentStatusDraft\nreturn &value\n}()", defaultFieldValue(nil, "", "example-tool", "0.0.0", "Document", "Status", "string", enumValues, "draft", true))
}

func TestDefaultFieldValueForLocalAdditionalTypes(t *testing.T) {
	additionalTypesPackages := map[string]string{
		"DirectoryEntry": "models",
		"Page":           "results",
	}
	assert.Equal(t, "models.DefaultDirectoryEntry()", defaultFieldValue(additionalTypesPackages, "", "example-tool", "0.0.0", "", "Seed", "models.DirectoryEntry", nil, "", true))
	assert.Equal(t, "*results.DefaultPage()", defaultFieldValue(additionalTypesPackages, "", "example-tool", "0.0.0", "", "Page", "results.Page", nil, "", false))
	assert.Equal(t, "DefaultPage()", defaultFieldValue(additionalTypesPackages, "results", "example-tool", "0.0.0", "", "Page", "Page", nil, "", true))
}

func TestConfigFieldTestValueForBindingsBuildsCompositeLiteral(t *testing.T) {
	cfg := FunctionConfigFields{
		Name:     "OverrideBoard",
		LangType: "types.BoardID",
		Bindings: []Binding{
			{Name: field.ToOptionalString("Name"), LangType: field.ToOptionalString("string")},
			{Name: field.ToOptionalString("Vendor"), LangType: field.ToOptionalString("string")},
			{Name: field.ToOptionalString("Revision"), LangType: field.ToOptionalString("string")},
		},
	}

	assert.Equal(t, `types.BoardID{Name: "value", Vendor: "value", Revision: "value"}`,
		configFieldTestValue(nil, "", "example-tool", "0.0.0", "Verify", cfg))

	cfg.Reference = true
	assert.Equal(t, "func() *types.BoardID {\nvalue := types.BoardID{Name: \"value\", Vendor: \"value\", Revision: \"value\"}\nreturn &value\n}()",
		configFieldTestValue(nil, "", "example-tool", "0.0.0", "Verify", cfg))
}

func TestConfigFieldMarkerTestValue(t *testing.T) {
	cfg := FunctionConfigFields{Name: "APIKey", LangType: "string", Secret: true}
	assert.Equal(t, `secretutil.ProtectedString("super-secret-value")`, configFieldMarkerTestValue(nil, "", "example-tool", "0.0.0", "Verify", "super-secret-value", cfg))
}

func TestIsBuiltInManifestLangType(t *testing.T) {
	assert.True(t, isBuiltInManifestLangType("string"))
	assert.True(t, isBuiltInManifestLangType("*duration"))
	assert.True(t, isBuiltInManifestLangType("[]string"))
	assert.False(t, isBuiltInManifestLangType("types.Project"))
}

func TestCanGenerateSummaryValidationTestRejectsBoundCustomTypes(t *testing.T) {
	cmds := &CommandLineCommands{Functions: []CliFunction{{
		Name: "Verify",
		Configuration: []FunctionConfigFields{
			{
				Name:            summaryArgument,
				LangType:        stringLangType,
				MapstructureTag: summaryMapstructureTag,
				Enum:            []string{SummaryDestinationFile.String(), SummaryDestinationGithub.String(), SummaryDestinationOutput.String(), SummaryDestinationNone.String()},
				DefaultValue:    field.ToOptionalString(SummaryDestinationOutput.String()),
			},
			{
				Name:            summaryFileArg,
				LangType:        string(BuiltInLangTypeFilepath),
				MapstructureTag: summaryFileMapstructureTag,
			},
			{
				Name:     "Project",
				LangType: "types.Project",
				Bindings: []Binding{{Name: field.ToOptionalString("Path"), LangType: field.ToOptionalString("string")}},
			},
		},
	}}}

	assert.False(t, (&cmds.Functions[0]).CanGenerateSummaryValidationTest(cmds))
}

func TestCliFunctionUsesResultDefaultsToFalse(t *testing.T) {
	assert.False(t, (&CliFunction{}).UsesResult())
	assert.True(t, (&CliFunction{WithResult: true}).UsesResult())
	assert.False(t, (&CliFunction{WithResult: false}).UsesResult())
}

func Test_toCase(t *testing.T) {
	assert.Equal(t, "Port", toPascalCase("Port"))
	assert.Equal(t, "Port", toPascalCase("port"))
	assert.Equal(t, "List", toPascalCase("list"))
	assert.Equal(t, "IFPGAAgentCredentials", toPascalCase("ifpga_agent_credentials"))
	assert.Equal(t, "HybridAESRSAEncryptedPayload", toPascalCase("HybridAESRSAEncryptedPayload"))
	assert.Equal(t, "APITestAPIXMLTest", toPascalCase("ApiTestApiXMLTest"))
	assert.Equal(t, "ThisIsOneMessedUpStringCanWeReallyPascalCaseIt", toPascalCase("ThisIsOne___messed up string. Can we Really pascal-case It"))
	assert.Equal(t, "AdrienID", toPascalCase("adrien_id"))
	assert.Equal(t, "AdrienIdentifier", toPascalCase("adrien_identifier"))
	assert.Equal(t, "IdempotentRetry", toPascalCase("idempotent_retry"))
	assert.Equal(t, "IdentityProvider", toPascalCase("identity_provider"))
	assert.Equal(t, "NoKeyring", toPascalCase("NoKeyring"))
	assert.Equal(t, "port", toCamelCase("Port"))
	assert.Equal(t, "port", toCamelCase("port"))
	assert.Equal(t, "apiTestAPIXMLTest", toCamelCase("ApiTestApiXMLTest"))
	assert.Equal(t, "thisIsOneMessedUpStringCanWeReallyCamelCaseIt", toCamelCase("ThisIsOne___messed up string. Can we Really camel-case It"))
	assert.Equal(t, "sourceName", toCamelCase("sourceName"))
	assert.Equal(t, "sourceName", toCamelCase("SourceName"))
	assert.Equal(t, "adrienID", toCamelCase("adrien_id"))
	assert.Equal(t, "adrienIdentifier", toCamelCase("adrien_identifier"))
	assert.Equal(t, "idempotentRetry", toCamelCase("idempotent_retry"))
	assert.Equal(t, "noKeyring", toCamelCase("NoKeyring"))
	assert.Equal(t, "port", toSnakeCase("Port"))
	assert.Equal(t, "port", toSnakeCase("port"))
	assert.Equal(t, "no_keyring", toSnakeCase("NoKeyring"))
	assert.Equal(t, "this_is_one_messed_up_string_can_we_really_snake_case_it_test", toSnakeCase("ThisIsOne___messed up string. Can we Really Snake Case It,test"))
}

func Test_ignoreLintingError(t *testing.T) {
	assert.True(t, ignoreLintingError("afaas-store-token"))
	assert.True(t, ignoreLintingError("serveAFAASStoreTokenArg"))
	assert.True(t, ignoreLintingError("apiKey"))
	assert.False(t, ignoreLintingError("verifyNoKeyringArg"))
	assert.False(t, ignoreLintingError("noKeyring"))
	assert.False(t, ignoreLintingError("no-keyring"))
	assert.False(t, ignoreLintingError("turnkey"))
	assert.False(t, ignoreLintingError(faker.Paragraph()))
	assert.False(t, ignoreLintingError(faker.Password()))
}

func TestRenderImport(t *testing.T) {
	t.Parallel()

	assert.Equal(t, `"github.com/ARM-software/golang-utils/utils/filesystem"`, renderImport("filesystem", "github.com/ARM-software/golang-utils/utils/filesystem", false))
	//nolint:misspell
	assert.Equal(t, `jsonutils "github.com/ARM-software/golang-utils/utils/serialization/json" //nolint:misspell`, renderImport("jsonutils", "github.com/ARM-software/golang-utils/utils/serialization/json", true))
	//nolint:misspell
	assert.Equal(t, `"github.com/ARM-software/golang-utils/utils/serialization/yaml" //nolint:misspell`, renderImport("yaml", "github.com/ARM-software/golang-utils/utils/serialization/yaml", true))
	//nolint:misspell
	assert.Equal(t, `"github.com/ARM-software/golang-utils/utils/serialization/yaml"`, renderImport("yaml", "github.com/ARM-software/golang-utils/utils/serialization/yaml", false))
}

func Test_packageName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "already_valid",
			input:    "sdk",
			expected: "sdk",
		},
		{
			name:     "removes_dashes_and_upper_cases",
			input:    "My-SDK",
			expected: "mysdk",
		},
		{
			name:     "invalid_characters",
			input:    "sdk--tool!!",
			expected: "sdktool",
		},
		{
			name:     "leading_digit",
			input:    "123module",
			expected: "module",
		},
		{
			name:     "multiple_underscores",
			input:    "__sdk___module__",
			expected: "sdkmodule",
		},
		{
			name:     "default_only_invalid",
			input:    "----",
			expected: "main",
		},
		{
			name:     "default_empty",
			input:    "",
			expected: "main",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.expected, toPackageName(test.input))
		})
	}
}

func TestNormaliseNamespace(t *testing.T) {
	org := faker.Name()
	assert.Equal(t, fmt.Sprintf("github.com/%v/", org), normaliseNamespace(fmt.Sprintf("github.com/%v", org)))
	assert.Equal(t, fmt.Sprintf("github.com/%v/", org), normaliseNamespace(fmt.Sprintf("https://github.com/%v/", org)))
	assert.Equal(t, fmt.Sprintf("github.com/%v/", org), normaliseNamespace(fmt.Sprintf(" github.com/%v ", org)))
	assert.Equal(t, fmt.Sprintf("github.com/%v/", org), normaliseNamespace(fmt.Sprintf("http://github.com/%v", org)))
	assert.Equal(t, fmt.Sprintf("github.com/%v/", org), normaliseNamespace(fmt.Sprintf("github.com\\%v\\", org)))
}

func TestRepositoryURLDefaultsAndNonGitHub(t *testing.T) {
	spec := SDKSpecification{
		PackageName: "verify-cmsis-example-sdk",
		Interface: Interface{
			Namespace: "github.com/Arm-Debug/",
		},
	}
	assert.Equal(t, "https://github.com/Arm-Debug/verify-cmsis-example-sdk", repositoryURL(&spec))
	assert.True(t, isHostedOnGitHub(&spec))

	spec.RepositoryUrl = field.ToOptionalString("https://gitlab.example.com/arm/verify-cmsis-example-sdk")
	assert.False(t, isHostedOnGitHub(&spec))
	assert.Empty(t, repositoryLocationOnGitHub(&spec))
	assert.Empty(t, projectOwnGitHubActionsLocation(&spec))
	assert.Equal(t, `echo "nothing to do"`, githubAuthenticationForGoPrivateDependencies(&spec))
	assert.Empty(t, githubIssuesURL(&spec))
	assert.Empty(t, linkToFileOnGitHub(&spec, "schema.yml"))
}

func TestSecretStringHelpersSupportPointerStrings(t *testing.T) {
	cfg := FunctionConfigFields{
		LangType:     "*string",
		DefaultValue: field.ToOptionalString("hello"),
		Secret:       true,
	}

	assert.True(t, isSecretCompatibleLangType(cfg.LangType))
	assert.Contains(t, configFieldDefaultValue(nil, "", "", "", cfg), "field.ToOptional(")
	assert.Contains(t, configFieldDefaultValue(nil, "", "", "", cfg), `secretutil.ProtectedString("hello")`)
}
