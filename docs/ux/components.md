# CLI components

| Surface | Purpose | Result |
| --- | --- | --- |
| `./scripts/aok validate` | Check the source kit | Text summary and exit status |
| `make check` | Check contributor files, validate and compile | Stop on first failed command |
| `./scripts/verify-environment.sh --full` | Check tooling, product and lint | Local JSON receipt in `.tmp/` after the verifier runs |

Redact local paths before sharing diagnostics. Inspect whitespace fixes with
`git diff` before staging. The environment receipt is local evidence only.
