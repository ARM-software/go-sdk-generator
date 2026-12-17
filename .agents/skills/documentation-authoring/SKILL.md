---
name: documentation-authoring
description: Use when editing guides, generated documentation templates, or repository references in .agents/skills. Keeps links usable in published documentation and independently installed skills.
license: Apache-2.0
metadata:
  scope: "repo"
compatibility: Requires a Go SDK Generator source checkout.
---

# Documentation Authoring

## Publication context

The Markdown under `guides/` is published under `docs/guides/` by `cd-generate-docs`. Repository-root files and source code are not copied alongside those rendered pages. Skills may also be installed separately from the source repository. Choose links for the reader's destination, not just for navigation within a checkout.

## Link rules

- In a guide, use relative links for targets inside the `guides/` tree, including sibling guides and their anchors.
- For targets outside `guides/`, use a full repository URL. Use `https://github.com/ARM-software/go-sdk-generator/blob/main/<path>` for files and `https://github.com/ARM-software/go-sdk-generator/tree/main/<path>` for directories.
- In a skill, use full repository URLs for guides, source files, contribution instructions and other skills outside that skill's own directory. Relative links are appropriate for resources bundled inside the same skill.
- Give prose references a clickable link. Writing a bare path such as `guides/write-a-manifest.md` with “in the target checkout” does not provide a portable reference.
- Preserve exact file-name casing: the SDK/CLI reference is `DOCUMENTATION.md`. Preserve section anchors when changing a URL.
- Keep executable commands, manifest examples, file-pattern examples and directory diagrams as code. Their paths describe where the command operates or what the example represents; do not replace command arguments with web URLs.

Guide examples:

```markdown
[Generate a project](generate-a-project.md)
[SDK/CLI reference](https://github.com/ARM-software/go-sdk-generator/blob/main/DOCUMENTATION.md)
[Skill reference](https://github.com/ARM-software/go-sdk-generator/blob/main/DOCUMENTATION.md#agent-skills)
```

Skill reference example:

```markdown
[Manifest authoring guide](https://github.com/ARM-software/go-sdk-generator/blob/main/guides/write-a-manifest.md)
```

## Generated documentation

1. For changes shared by generated projects, edit the relevant template and update this repository's output. Derive downstream repository links from the generator configuration rather than hardcoding this repository's URL.
2. For GitHub file links, use the existing `linkToFileOnGitHub` template helper. When the repository is not hosted on GitHub, use an explicit plain-text reference rather than inventing a host-specific URL or emitting an empty link.
3. Regenerate the affected documentation with the built generator. Preserve unrelated handwritten documentation and configuration.
4. Update the guide index when adding or renaming a guide. Keep catalogue descriptions sourced from skill metadata.
5. Keep generator-specific notes and local CI behaviour handwritten in this repository's files. Do not introduce package-name checks for `go-sdk-generator` in shared templates. If an existing generator-specific template branch is found, ask the user about its validity before changing it. Preserve handwritten customisations when regenerating generic sections.

## Review

- Use British English in prose, for example `behaviour`, `catalogue`, `summarise` and `licence` as a noun. Keep established identifiers, command flags, frontmatter keys and quoted text as written.
- Audit inline links, reference-style links, images and HTML links in all affected guides and skills.
- Check that remaining relative links resolve within their published guide tree or installed skill directory.
- Verify full links against actual repository paths and exact casing; retain working anchors.
- Read command examples separately so link fixes do not change executable paths.
- Run the existing skill validator for skill changes and relevant generation checks for template changes. Refresh snapshots only for intentional output differences.
- Add a news fragment following [CONTRIBUTING.md](https://github.com/ARM-software/go-sdk-generator/blob/main/CONTRIBUTING.md).

See the [guide index](https://github.com/ARM-software/go-sdk-generator/blob/main/guides/index.md) and [generation workflow](https://github.com/ARM-software/go-sdk-generator/blob/main/guides/generate-a-project.md) for the repository's documentation structure and regeneration commands.
