---
name: implement-command-reporting
description: Implement and verify human-readable summaries and CI annotations in CLI command code. Use when reporting command outcomes or surfacing actionable diagnostics in GitHub Actions.
license: Apache-2.0
metadata:
  scope: "tool"
---

# Implement command reporting

A **summary** gives a reader the outcome of a run: what the command processed, what succeeded or failed, and where to find its outputs. An **annotation** is an individual error, warning, or notice that CI can highlight, optionally at a known file and line. Use normal logs for progress and return structured results for automated consumers.

1. Find the command's implementation in the CLI command package. If it needs a summary, check that it exposes the summary-aware binding. A command with a generated GitHub Action has summary support by default; otherwise `with_summary: true` enables the binding and its flags. The manifest does not define what gets written.
2. Implement and register the appropriate variant. Use `<Command>WithSummaryAndAnnotationsImplFunc` for both channels, `<Command>WithSummaryImplFunc` for a summary with ordinary logs, or `<Command>WithAnnotationsImplFunc` for annotations alone. For commands that also return a structured result, use the matching `WithResult…ImplFunc` variant.
3. Write a concise report through `summary.ISummaryLogger`. Use `annotations.IAnnotationLogger` to emit `WriteError`, `WriteWarning`, or `WriteNotice` for actionable events. Attach a file and line only when the diagnostic identifies that location.
4. Return the operation's error after reporting it so callers still receive a failing exit status. Keep reporting separate from serialised command results.
5. Verify success and failure with `--summary=file --summary-file report.md` and `--annotation=github`. Also check that `--summary=none` and `--annotation=none` suppress their respective channels.

When another command or an agent needs structured data, set `with_result: true` and return a Go value through a `<Command>WithResultImplFunc` variant. Let the wrapper serialise it. Exercise `--output-format=json` with a JSON parser such as `jq` before passing values to line-oriented tools such as `sort` or `uniq`. For a scripted workflow that must stop if the producer fails, write the result with `--output-file` and run the consumer after a successful exit.

See [Define command summaries and annotations](https://github.com/ARM-software/go-sdk-generator/blob/main/guides/command-reporting.md) for implementation and workflow examples, and the [generator's command implementation](https://github.com/ARM-software/go-sdk-generator/blob/main/cli/cmd/generator/implementations.go) for a working example.
