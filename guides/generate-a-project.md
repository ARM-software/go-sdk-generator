<!--
Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Generate and regenerate a Go project

## Inputs and first run

You need a manifest that follows the [schema](https://github.com/ARM-software/go-sdk-generator/blob/main/generator/schema/schema.yml), an output directory, and a target Go version matching the project. From the project directory:

```sh
go-sdk-generator generate -i generate.yml -o . --go-version 1.27.3
```

Replace the Go version with the version your project uses. `-i`/`--input` selects the manifest, `-o`/`--output` selects the destination, and `-g`/`--go-version` selects the target Go version. Use `go-sdk-generator generate --help` for current options. The generator validates the manifest before producing files.

The `generate` command writes a human-readable summary by default. Use `--summary=none` to suppress it while keeping normal logging and error reporting:

```sh
go-sdk-generator generate -i generate.yml -o . --go-version 1.27.3 --summary=none
```

CLI commands that support summaries accept the same value. Summary output is separate from normal logging (`--logger`) and machine-readable result output. To add reporting to your own command, see [Define command summaries and annotations](command-reporting.md). For workflow usage, see [GitHub Actions summary settings](use-github-actions.md#control-summary-output).

After generation, run these commands from each directory containing a generated `go.mod`:

```sh
go mod tidy
go generate ./...
go test ./...
```

`go mod tidy` resolves dependencies; `go generate ./...` runs generated directives, such as mock generation. Implement the generated operation stubs in Go and test the resulting behaviour. The manifest is the source of truth for the *surface*, not an implementation of the operations.

Also review generated repository automation files such as `pyproject.toml` and `.github/workflows/`. Top-level manifest settings like `tag_latest` and `update_copyright_headers` change those outputs. On an existing project, use `--overwrite` to update stateful generated files such as `pyproject.toml` and the workflows. If you turn off automatic copyright maintenance, remove any previously generated licensing workflow that remains in the project.

For a multi-module workspace, repeat the commands in each generated module rather than running `go mod tidy` from the workspace root. See [what the generator produces](what-it-generates.md) for the distinction between generated scaffolding and handwritten logic.

## Build a CLI with embedded skills

When `specification.skills.embed` is `true`, run `go generate ./internal/agents` from the CLI module after preparing its Go dependencies. This refreshes `internal/agents/skills/` with the skills whose `SKILL.md` frontmatter sets `metadata.scope: "tool"`, including their supporting files. Deleted files and skills whose scope changes are removed from the mirror. Build the CLI after refreshing that directory. Repeat both commands when the source skills change. If your release build does not run `go generate`, commit the refreshed mirror so it is available at build time.

If you regenerate an existing CLI whose `go.mod` still pins an older Agent Skills dependency, upgrade it from the CLI module with `go get github.com/ARM-software/golang-utils/utils/agent/skills@v1.178.0`. The build-time mirror skips skill directories and `SKILL.md` files that are symbolic links.

To run sync directly, use `go run ./.sync --source SOURCE --destination DESTINATION` from `internal/agents`. The destination defaults to `skills` and must contain a `.keep` marker. Sync resolves relative source and destination paths from the working directory.

For `go generate`, set `<APPNAME>_AGENT_SYNC_SOURCE_PATH` or `<APPNAME>_AGENT_SYNC_DESTINATION` to override the paths. `<APPNAME>` comes from the manifest's `root_environment_var` when set, or the CLI binary name otherwise. It is uppercased, with dots and hyphens replaced by underscores. If the manifest sets `conf_file`, you can also set `source_path` and `destination` in that file. Sync looks up a relative `conf_file` from the CLI module root when run from `internal/agents`. Flags take precedence over environment variables, which take precedence over the configuration file.

Run `<binary> agent --help` for the available subcommands. In a project where you want to use the skills, `agent install` (also `agent init`) copies embedded skills or links to native package skills, while `agent copy` always copies and `agent symlink` explicitly uses the Linux package. `agent list` and `agent prompt` show the catalogue, `agent render NAME` prints a `SKILL.md`, and `agent remove NAME` removes a skill installed by the command.

Run `agent sync` to copy missing skills and refresh CLI-installed copies from the current source. It preserves handwritten skills and existing symlinks. Skills that disappear from the source stay installed until you remove them explicitly.

Discovery follows symbolic links by default. Pass `--follow-symlinks=false` to a discovery command such as `agent list`, set `<APPNAME>_AGENT_FOLLOW_SYMLINKS=false`, or set `follow_symlinks: false` in the CLI's configuration file if the manifest sets `conf_file`. Flags take precedence over the environment, which takes precedence over the configuration file. The copy installer requires regular files and directories; use the opt-out to skip linked skill directories during discovery before copying.

## Change the contract later

To refresh selected files or preserve customised scaffolding, use the overwrite selection flags described in [granular generation](granular-generation.md).

1. Edit the manifest, checking [manifest authoring](write-a-manifest.md) for type and compatibility guidance.
2. Re-run `go-sdk-generator generate` with the same input, output, and Go version.
3. Review the file diff before accepting it. Generation preserves stateful files by default; `--overwrite` also regenerates them, including files such as `go.mod`. Use it only when you intend to replace and review that state.
4. Run `go mod tidy`, `go generate ./...`, and the project's tests again in each affected Go module. Keep handwritten operation logic and project-specific wiring when resolving changes.

This repository generates parts of itself from [`generate.yml`](https://github.com/ARM-software/go-sdk-generator/blob/main/generate.yml). Its [development guide](https://github.com/ARM-software/go-sdk-generator/blob/main/DEVELOPMENT.md#code-generation) covers the repository-specific workflow. For CLI configuration, logging, and the full generated interface, consult [`DOCUMENTATION.md`](https://github.com/ARM-software/go-sdk-generator/blob/main/DOCUMENTATION.md).
