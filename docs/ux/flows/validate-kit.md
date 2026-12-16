# Validate a kit checkout

A pack author with Python 3 starts at the checkout root. This path needs no
installed release binary or service credentials.

1. Run `./scripts/aok validate` from a terminal.
2. Wait for the command to exit. Success prints a line like
   `Kit validation passed: /example/agent-operating-kit` and returns zero.
3. For contributor changes, follow [development setup](../../../DEVELOPMENT.md)
   and run `make check` to include the release CLI build.

## Recovery and access

A nonzero exit blocks the next step. Read the diagnostic, correct the input
and repeat validation. After Ctrl+C rerun the command from the start.
No login or deployment is triggered. The workflow uses keyboard input and
plain text. Replace personal paths with sample paths in reports.

See [acceptance checks](../../../specs/001-template-adoption/checklists/ux.md).
