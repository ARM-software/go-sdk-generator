<!--
Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Go SDK Generator: task guides

`go-sdk-generator` turns a validated YAML or JSON operation contract into a Go SDK, an optional CLI, and supporting project files. Use these guides to move from a manifest to a working project. The [generated command reference](https://github.com/ARM-software/go-sdk-generator/blob/main/DOCUMENTATION.md) lists every CLI option; the guides explain when and how to use them.

## Choose a task

- [Install and inspect the tool](install-and-inspect.md): choose a package or OCI image, check the CLI, and inspect the schema.
- [Write a manifest](write-a-manifest.md): define a focused project, choose types and constraints, and validate the contract.
- [What the generator produces](what-it-generates.md): SDK, CLI, action and documentation outputs, and what remains to implement.
- [Types, formats and defaults](types-and-defaults.md): choose built-in `lang_type` values and generated default behaviour.
- [Define validation constraints](validation-constraints.md): constrain arguments and fields, express relationships, and fail fast when CLI configuration loads.
- [Collections, lists and iterators](collections-and-streams.md): choose collection
  shapes, validate items and counts, and understand CLI parsing.
- [Configure functional options](configure-options.md): enable option values and expose them through CLI flags.
- [Generate and regenerate a project](generate-a-project.md): run generation, implement operations, and preserve handwritten work.
- [Generate selected parts of a project](granular-generation.md): combine file and group selections with exclusions for granular regeneration.
- [Use the GitHub Actions](use-github-actions.md): run generation in a workflow or install the binary for later steps.
- [Define command summaries and annotations](command-reporting.md): report outcomes to people, surface CI diagnostics, and keep structured results separate.
- [Check release licensing](licence-compliance.md): validate the packaged licence and record manually reviewed dependencies.
- [Use Agent Skills in agentic workflows](agent-workflows.md): install project-local skills or feed a skill catalogue and selected instructions into a prompt-building workflow.
- [Manage secrets in the CLI](secret-management.md): mark secret inputs, use keyring-backed commands and understand security boundaries.
- [Evolve a contract safely](evolving-a-contract.md): deprecate incompatible manifest and generated-surface changes.

## Further reference

- [Manifest schema reference](schema-reference.md): describes the schema, its fields and supported values.
- [Schema source](https://github.com/ARM-software/go-sdk-generator/blob/main/generator/schema/schema.yml): authoritative manifest field definitions.
- [This repository's manifest](https://github.com/ARM-software/go-sdk-generator/blob/main/generate.yml): a real generator input.
- [SDK and CLI reference](https://github.com/ARM-software/go-sdk-generator/blob/main/DOCUMENTATION.md): configuration, commands, and Go interfaces.
- [Repository README](https://github.com/ARM-software/go-sdk-generator/blob/main/README.md): purpose, quick start and design decisions.
- [Agent Skills guide](agent-skills.md): discovery, agent setup, packaged skills and local validation. See [the skills reference](https://github.com/ARM-software/go-sdk-generator/blob/main/DOCUMENTATION.md#agent-skills) for installation and the catalogue. Install bundled skills with `go-sdk-generator agent install`.
- [Embedded Agent Skills](embedded-agent-skills.md): how the generator renders, mirrors, embeds and installs its product skills, including rebuild and overwrite behaviour.

The Markdown in `guides/` is the source. `cd-generate-docs` renders it alongside the API documentation in `docs/guides/` when documentation is rebuilt; edit the Markdown rather than the rendered output.
