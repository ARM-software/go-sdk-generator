<!--
Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->

# Check release licensing

## Run the dependency audit before release

On pull requests and pushes to `main`, GitHub CI calls the licence compliance workflow. It runs `cd-check-licence-compliance` when `[ProjectConfig]` sets `GENERATE_LICENSING_SUMMARY_ON_RELEASE = true` in `pyproject.toml`. `go-sdk-generator` enables this setting when it creates a project. If the project does not need the release licence summary, set it to `false` to skip both the summary and the CI dependency audit.

Before making a tool public or changing its licence, enable the audit and complete an [OpenChain-aligned licence review (ISO/IEC 5230)](https://openchainproject.org/license-compliance). Review dependency compatibility and distribution obligations against the intended licence and include any required notices. A passing CI audit is one input to that review.

## Check the project licence file

All projects need a non-empty licence file, including proprietary projects. Put it at the root as `LICENSE`, or set `LICENCE_FILE_PATH` in `pyproject.toml` to use a different path. For projects whose manifest declares `Proprietary` or `LicenseRef-Proprietary`, the workflow includes suggested text using the project and organisation names. If the project ships CLI packages from a custom licence path, update the archive and native-package entries in `.goreleaser.yml` to include that file.

## Update an existing project's workflows

When [updating selected files](granular-generation.md) with `go-sdk-generator`, update `.github/workflows/ci.yml` and `.github/workflows/licence-compliance.yml` together. If the project uses scheduled copyright PRs, update `.github/workflows/licensing.yml` as well.

If the project's licence changes, update the manifest's `licence` and `FILE_LICENCE_IDENTIFIER` in `pyproject.toml`, then refresh the licence compliance workflow.

## Record a manual dependency review

1. Read the CI output for the exact package import path and resolve its dependency version from the Go module or workspace. Inspect the licence and notices distributed with that version. `Unknown` means the scanner could not determine the licence; a recognised SPDX identifier can also fall outside the configured policy.
2. If the licence and its obligations are acceptable for the project's use and distribution, add a package-specific entry in `pyproject.toml`. Use the licence you verified and record what you reviewed and why you accepted it:

   ```toml
   [ProjectConfig.PACKAGES_WITH_CHECKED_LICENCE."example.org/module/package"]
   licence = "MIT"
   reason = "Reviewed the MIT licence bundled in the dependency's module archive and confirmed its notice can be retained in our distribution."
   ```

3. Rerun the audit from the project root with Go available and access to any private modules:

   ```bash
   python -m pip install 'continuous-delivery-scripts>=4.8.2'
   cd-check-licence-compliance
   ```

If you cannot verify a licence or meet its terms, resolve or replace the dependency before release. See [this repository's `pyproject.toml`](https://github.com/ARM-software/go-sdk-generator/blob/main/pyproject.toml) for real review entries. Preserve reviewed entries and local licensing settings on overwrite regeneration with `--exclude-files pyproject.toml`.
