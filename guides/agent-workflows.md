<!--
Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Use Agent Skills in agentic workflows

Use `go-sdk-generator agent` either to install complete skill directories for a coding agent or to supply selected instructions directly to a workflow that assembles its own prompts. The examples use Go SDK Generator; substitute your CLI's binary name when it includes the built-in `agent` command.

## Give a coding agent skills in a project

From the project the agent will work in, run:

```sh
go-sdk-generator agent list
go-sdk-generator agent install
```

The generator copies bundled skills into the project's `.agents/skills/`. Open that project in your agent, then ask it to use a skill by name, for example: “Use `manifest-validation` to review `generate.yml` and report which constraints are missing.” If your agent needs a different directory or an explicit registration step, follow the [agent-specific setup guide](agent-skills.md#agent-specific-setup).

Choose the command that fits how you want the project to receive updates:

| Command | When to use it |
| --- | --- |
| `agent install` | Set up a project with the CLI's default method. It copies bundled skills when available and otherwise links to package-installed skills. `agent init` is an alias. |
| `agent copy` | Create independent copies for a workspace that should keep working if the native package is removed. |
| `agent symlink` | Link a workspace directly to native package skills so it follows package upgrades. Bundled skills inside the binary cannot be linked. |
| `agent sync` | After upgrading the CLI, add missing skills and refresh CLI-managed copies, including supporting files. It preserves handwritten skills and symlinks and keeps skills that disappeared from the source. |
| `agent remove NAME` | Remove a skill installed by the CLI, for example when retiring it from a workflow. |

For Go SDK Generator, the legacy `agent --init` flag runs the same installer as `agent install`.

## Supply skills to a prompt-building workflow

Use `agent prompt` to get an XML catalogue of available skills. Pass that catalogue to the step that selects a skill, or select a known name in your workflow configuration. Then run `agent render NAME` for the selected skill and give its output to the agent alongside the task.

For example, a shell step preparing a manifest review can write these two inputs:

```sh
go-sdk-generator agent prompt > available-skills.xml &&
  test -s available-skills.xml &&
  go-sdk-generator agent render manifest-validation > manifest-validation.md
```

- `agent list` is the human-readable view of the same catalogue.
- `agent prompt` provides names and descriptions for selection. Bundled skills have no host file location, so use their names with `agent render` rather than trying to open the XML `<location>` field.
- `agent render` returns the original `SKILL.md`, including frontmatter. If the instructions refer to scripts or other supporting files, use `agent install` or `agent copy` and give the agent the complete installed directory.

The catalogue comes from the CLI's bundled or package-installed skills. It does not enumerate handwritten skills in the target project's `.agents/skills/`. When there are no available skills, the CLI writes a hint to stderr; the size check keeps an empty catalogue from reaching the selection step.

## Keep discovery consistent across runs

Discovery follows symbolic links by default. When a workflow should skip linked entries in the source, pass `--follow-symlinks=false` to `agent list`, `agent prompt`, `agent render`, or the installation or sync command that uses the catalogue. For repeated calls, set `SDK_GENERATOR_AGENT_FOLLOW_SYMLINKS=false` for the workflow. An explicit flag takes precedence over the environment variable.

For build-time bundling rather than project installation, see [Embedded Agent Skills](embedded-agent-skills.md).
