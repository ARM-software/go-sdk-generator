<!--
Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Define command summaries and annotations

Use a **summary** to tell a person what the whole command did. Use an **annotation** to call attention to one diagnostic, such as a warning on a file or an error a reviewer should fix.

For agent-assisted implementation, use the [implement-command-reporting skill](https://github.com/ARM-software/go-sdk-generator/blob/main/.agents/skills/implement-command-reporting/SKILL.md).

| Channel | Use it for | Example |
| --- | --- | --- |
| Summary | Outcome, counts, and output paths in a short report | “Verified 12 files; 1 needs attention.” |
| Annotation | An individual error, warning, or notice that CI can surface | “The manifest is missing a required field.” |
| Normal log | Progress and troubleshooting details | “Reading workspace configuration.” |
| Result | Structured data that another command or an agent consumes | A JSON list of findings from a command with `with_result: true` |

## Enable a summary in the manifest

Set `with_summary: true` on a function under `specification.command_line_commands.functions`. For example:

```yaml
specification:
  command_line_commands:
    functions:
      - name: Verify
        description: Verify a project manifest.
        with_summary: true
        configuration:
          - name: Input
            lang_type: string
            mapstructure_tag: input
            description: Manifest file to verify.
            required: true
```

If you omit `with_summary`, it defaults to enabled for commands that have a generated GitHub Action and disabled for other commands. Set it explicitly when the CLI should offer summaries independently of whether it has an action. Commands that store credentials in the keyring do not support summaries.

Annotations have no corresponding manifest opt-in. The CLI exposes `--annotation=github` or `--annotation=none` for ordinary commands; what gets annotated is defined by your Go implementation.

## Implement the reporting

Regenerate the project. In the CLI command package, implement the `WithSummaryAndAnnotations` variant and bind it in `init()`. The wrapper supplies the summary and annotation loggers for the caller's selected destinations. In this example, `verifyManifest` is your project's validation function:

```go
func VerifyWithSummaryAndAnnotations(
    ctx context.Context,
    reporter annotations.IAnnotationLogger,
    report summary.ISummaryLogger,
    cfg *config.VerifyConfiguration,
) error {
    if err := verifyManifest(ctx, cfg.Input); err != nil {
        _ = report.WriteStringF("## Manifest verification\n\nFailed for `%s`.", cfg.Input)
        _ = reporter.WriteError(err.Error(), annotations.WithFile(cfg.Input))
        return err
    }
    _ = report.WriteStringF("## Manifest verification\n\nVerified `%s`.", cfg.Input)
    return nil
}

func init() {
    VerifyWithSummaryAndAnnotationsImplFunc = VerifyWithSummaryAndAnnotations
}
```

The interfaces come from [`logs/annotations`](https://pkg.go.dev/github.com/ARM-software/golang-utils/utils/logs/annotations) and [`logs/summary`](https://pkg.go.dev/github.com/ARM-software/golang-utils/utils/logs/summary). Use `WriteWarning` for actionable nonfatal findings and `WriteNotice` for noteworthy events. Add `annotations.WithFile` and, when known, `annotations.WithLine` or `annotations.WithColumn` only for diagnostics tied to those locations. Return the underlying operation error even when you also report it.

Register only the variant you need:

- For a summary with ordinary logs, use `VerifyWithSummaryImplFunc`.
- For annotations without a summary, use `VerifyWithAnnotationsImplFunc`.
- If the command also declares `with_result: true`, use the corresponding `WithResult…ImplFunc` binding and return the result for the wrapper to serialise.

See the generator's [command implementation](https://github.com/ARM-software/go-sdk-generator/blob/main/cli/cmd/generator/implementations.go) for a working example: it summarises the manifest, destination, Go target, and outcome, and emits a separate notice or error annotation.

## Choose where the output goes

For the generator itself, run:

```sh
go-sdk-generator generate -i generate.yml -o ./out --go-version 1.27.3 \
  --summary=file --summary-file generation-summary.md
```

`--summary=output` is the CLI default and writes through the normal logger. `--summary=github` writes to the GitHub Actions step summary, and `--summary=none` disables the report. Use `--annotation=github` in GitHub Actions to surface diagnostics, or leave annotations disabled with `--annotation=none`. In a generated GitHub Action, the equivalent input names are `summary`, `summary-file`, and `annotation`; see [summary settings in workflows](use-github-actions.md#control-summary-output).

When a workflow or agent reads JSON/YAML from stdout, use a file or GitHub for the summary, or disable it. Keep normal logs and annotations out of that result stream.

## Return a result with `with_result`

Enable `with_result: true` when another program needs to consume the data produced by a command. The command implementation returns a Go value and an error; the CLI renders the value in the format selected by `--output-format`: `human`, `json` or `yaml`. Human output goes through the logger. JSON and YAML go to stdout by default, or to a file if you supply `--output-file=PATH`.

For example, this manifest defines an `inventory` command that returns the entries in a directory:

```yaml
specification:
  package_name: workspace-tool
  main_module: workspace
  name: Workspace Tool
  description: Inspect a workspace.
  interface:
    methods: []
  global_configuration: []
  command_line_commands:
    binary: workspace-tool
    root_environment_var: WORKSPACE_TOOL
    description: Inspect a workspace from the command line.
    no_actions: true
    functions:
      - name: Inventory
        description: List the entries in a directory.
        with_result: true
        with_summary: false
        configuration:
          - name: Directory
            lang_type: string
            mapstructure_tag: directory
            description: Directory to inspect.
            required: true
```

After generating the project, replace the `InventoryWithResult` stub in the CLI command package with the implementation below and register it in the existing `init` function. Use `context` and `os` from the standard library, the CLI's `cmd/config` package, and [`logs`](https://pkg.go.dev/github.com/ARM-software/golang-utils/utils/logs):

```go
type InventoryEntry struct {
	Name string `json:"name" yaml:"name"`
	Kind string `json:"kind" yaml:"kind"`
}

func InventoryWithResult(ctx context.Context, _ logs.Loggers, cfg *config.InventoryConfiguration) (any, error) {
	if err := context.Cause(ctx); err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(cfg.Directory)
	if err != nil {
		return nil, err
	}

	result := make([]InventoryEntry, 0, len(entries))
	for _, entry := range entries {
		kind := "other"
		switch {
		case entry.IsDir():
			kind = "directory"
		case entry.Type().IsRegular():
			kind = "file"
		}
		result = append(result, InventoryEntry{Name: entry.Name(), Kind: kind})
	}
	return result, nil
}

func init() {
	InventoryWithResultImplFunc = InventoryWithResult
}
```

Return data rather than printing JSON from the implementation. The `json` and `yaml` tags give consumers consistent field names, and the empty slice gives them `[]` when there are no entries. If you also want a summary and annotations, enable `with_summary: true` and register the `InventoryWithResultAndSummaryAndAnnotationsImplFunc` variant instead.

From the generated `cli` directory, run `go mod tidy`, `go generate ./...` and `go build -o workspace-tool .` to build the example. The following commands assume `workspace-tool` is on your `PATH`.

### Compose the result with POSIX shell commands

For a directory `./project` containing `README.md`, `go.mod` and a `src` subdirectory, `workspace-tool inventory --directory ./project --output-format=json` returns this data:

```json
[
  {"name": "README.md", "kind": "file"},
  {"name": "go.mod", "kind": "file"},
  {"name": "src", "kind": "directory"}
]
```

Use [`jq`](https://jqlang.org/) to interpret JSON before handing individual values to line-oriented POSIX tools. For example, to display just the regular files, sorted by name:

```sh
workspace-tool inventory --directory ./project --output-format=json |
  jq -r '.[] | select(.kind == "file") | .name' |
  LC_ALL=C sort
```

To keep the inventory as a build artefact and count entries by kind only after the command succeeds:

```sh
workspace-tool inventory --directory ./project --output-format=json --output-file=inventory.json &&
  jq -r '.[].kind' inventory.json | LC_ALL=C sort | uniq -c
```

The file form is useful in CI because a POSIX pipeline returns the status of its last command, which can hide a failure in the producer. For interactive use, the stdout form is convenient. Use `--logger=stderr` if you want live logs alongside a stdout result; when the command also supports summaries, use `--summary=none` or select a separate summary destination.
