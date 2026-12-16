# Adopt Organizy conventions

As a kit author I need to use the transferred repository without changing
installed workflows or adding dependencies to basic validation.

- FR-01 Preserve public history, release assets, schema IDs and package identity.
  Move active distribution links, Go imports and pack sources together.
- FR-02 Provide repeatable contributor setup on Linux and macOS with shared
  local and cloud entry points. Keep runtime credentials out of setup.
- FR-03 Document [kit validation](../../docs/ux/flows/validate-kit.md) and retain
  independent product tests alongside the contributor checks.

See the [runtime contract](contracts/runtime.md) and [acceptance checks](checklists/ux.md).
