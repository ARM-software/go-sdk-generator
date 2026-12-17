<!--
Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Embedded Agent Skills

Go SDK Generator uses the same [CLI skills settings](write-a-manifest.md#bundle-agent-skills-with-a-cli) as other projects. Its `generate.yml` sets `specification.skills.embed: true` and uses the built-in `agent` command.

## Source, mirror and installed copies

```text
.agents/skills/<skill>/
    | go generate ./internal/agents (from cli/)
    v
cli/internal/agents/skills/<skill>/
    | go:embed when building the CLI
    v
go-sdk-generator binary
    | agent install (from a target project)
    v
<target>/.agents/skills/<skill>/
```

The generation step copies complete skill directories marked `metadata.scope: "tool"`, including supporting files. It also removes stale files from the build mirror. Contributor skills marked `repo` stay in the source collection. Go embeds the mirror from within the CLI package, so the compiled binary can install skills offline.

## Rebuild and verify

1. Make changes in `.agents/skills/` or regenerate the product instructions from their templates.
2. From `cli/`, run `go generate ./internal/agents`. Review the changes to `cli/internal/agents/skills/` and include them with the source changes so direct builds and `go install` bundle the current skills.
3. Rebuild the CLI and run `go-sdk-generator agent install` from a temporary target project. `go-sdk-generator agent --init` is a compatibility spelling for the same command.
4. Run the [local skill validation commands](agent-skills.md#validation-and-maintenance). The validator checks that each embedded directory matches its tool-scoped source, including supporting files.

After upgrading the generator, run `go-sdk-generator agent sync` to refresh copies installed by the CLI. Handwritten skills and existing symlinks stay in place. See the [CLI reference](https://github.com/ARM-software/go-sdk-generator/blob/main/DOCUMENTATION.md#agent-skills) for the other agent commands.

## Regenerating the generator

When dogfooding, preserve the customised README, SDK/CLI reference, skills guide, and local validation workflow. Generate into a temporary directory to review changes before applying them, or use exact file exclusions:

```sh
--exclude-files README.md,DOCUMENTATION.md,guides/agent-skills.md,.github/workflows/skills.yml
```

The handwritten legacy flag lives in [`cli/cmd/agent_compat.go`](https://github.com/ARM-software/go-sdk-generator/blob/main/cli/cmd/agent_compat.go). The shared templates generate `agent install` and the `agent init` alias.
