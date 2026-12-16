---
name: review-dependency-licences
description: Review Go dependency licence failures in CI or release and record verified package-specific exceptions in pyproject.toml.
license: Apache-2.0
metadata:
  scope: repo
---

# Review dependency licences

Use the [release licensing guide](https://github.com/ARM-software/go-sdk-generator/blob/main/guides/licence-compliance.md) when `cd-check-licence-compliance` reports an unknown or non-compliant dependency.

Before making a tool public or changing its licence, keep the audit enabled and complete an [OpenChain-aligned licence review](https://openchainproject.org/license-compliance) against the intended licence and distribution.

1. Identify the exact package import path from the audit and the dependency version from the Go module or workspace.
2. Read the licence and notices distributed with that version. Confirm the terms and obligations are acceptable for how the project uses and distributes the dependency.
3. Record an accepted manual review in `pyproject.toml`:

   ```toml
   [ProjectConfig.PACKAGES_WITH_CHECKED_LICENCE."example.org/module/package"]
   licence = "MIT"
   reason = "Reviewed the licence shipped with this version and confirmed its notice can be retained in our distribution."
   ```

   Use the verified SPDX identifier and the exact package name from the audit. Resolve the dependency if the terms cannot be established or met.
4. Rerun `cd-check-licence-compliance` from the project root. If dependency discovery failed, check module access and downloads first.
