<!--
Copyright (C) 2026-2026 Arm Limited or its affiliates and Contributors. All rights reserved.
SPDX-License-Identifier: Apache-2.0
-->
# Generated JSON logger regression fixture

`generator/json_logger_test.go` tests the JSON logger emitted by
`generator/templates/wrapper.cli.go.tmpl`. The logger belongs to a generated CLI,
so it cannot be called directly from the generator's own test package.

The test renders the wrapper template, extracts `newJSONLogger` from its Go syntax
tree, and writes that function into a temporary `jsonlogger` package. It copies
`logger_test.go.txt` into the same directory as `logger_test.go`, then runs both
files with `go test` in file-list mode. This uses the generator module's pinned
dependencies without creating an entire generated SDK and CLI project.

The `.go.txt` suffix keeps the fixture out of normal Go package discovery. Edit
it as Go test source; the harness supplies the generated function it calls.

The fixture checks that every output line is a JSON `source`/`content` envelope,
source changes appear in subsequent records, and closing the logger leaves
stdout open. The harness also checks that the generated CLI's module template
pins the same logging dependency as the generator module.

This is a focused generated-code regression test. Full generated-project builds
remain separate integration checks.

Run it from the repository root:

```sh
cd generator
go test . -run '^TestGeneratedJSONLoggerEmitsOnlyJSON$' -count=1
```
