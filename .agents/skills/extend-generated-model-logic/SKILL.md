---
name: extend-generated-model-logic
description: Use when generator behaviour depends on traversing generated manifest model types and the logic should live on those types instead of in large helper functions.
license: Apache-2.0
metadata:
  scope: "repo"
compatibility: Requires a Go SDK Generator source checkout and its Go toolchain.
---

# Skill: Extend Generated Model Logic

Use this skill when changing generator behaviour that depends on traversing the generated manifest model types such as:

- capability checks
- preprocessing decisions
- small derived maps or lookups
- rewrite or normalisation passes over nested schema values

Commands and edit targets refer to the target checkout, not this skill's installation directory. Read [write a manifest](https://github.com/ARM-software/go-sdk-generator/blob/main/guides/write-a-manifest.md) and the [manifest schema](https://github.com/ARM-software/go-sdk-generator/blob/main/generator/schema/schema.yml). If model changes alter user-visible output, update the relevant guide and follow [generate and regenerate a project](https://github.com/ARM-software/go-sdk-generator/blob/main/guides/generate-a-project.md) when checking generated results.

## Preferred Pattern

Prefer adding narrowly scoped methods to the generated model types rather than building one large helper with many nested loops.

Examples of good homes for logic:

- `ConfigurationOption`
- `FunctionConfigFields`
- `EntityField`
- `Type`
- `Types`
- `CliFunction`
- `CommandLineCommands`
- `SDKSpecification`

## Style Guidance

- keep read-only capability logic close to the types it describes
- use collection helpers where they naturally fit
- if mutation must happen in place, keep the traversal on the model type even if the internals cannot use the same helper as the read-only path
- prefer composing type methods from higher-level aggregate methods instead of repeating traversal logic in preprocessing functions

## In This Repository

The main reference file for this style is:

- [`generator/types_extended_logic.go`](https://github.com/ARM-software/go-sdk-generator/blob/main/generator/types_extended_logic.go)

When a preprocessing or validation helper starts growing several nested loops, consider whether the loops should become methods on the model types instead.

## Review Checklist

- does the logic belong on one of the generated schema model types?
- can aggregate types compose lower-level methods instead of reimplementing traversal?
- are collection helpers used where they improve clarity?
- is the remaining top-level preprocessing helper now small and delegating rather than traversing everything itself?
