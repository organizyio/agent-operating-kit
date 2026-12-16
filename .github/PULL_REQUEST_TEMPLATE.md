# Pull request

## Change

Describe the problem and resulting behavior. Link the issue or feature spec.

## Validation

List commands actually run and their results. Include UI screenshots when applicable.

## Checklist

- [ ] `./scripts/aok validate` passes locally (or CI)
- [ ] `python3 -m py_compile scripts/aok` when Python CLI changes; `go test ./...` when Go CLI/release changes
- [ ] Docs updated under `docs/` and/or README when behavior or import paths change
- [ ] Pack/adapter/schema changes follow [CONTRIBUTING.md](../CONTRIBUTING.md)
- [ ] Version bumps follow [VERSIONING.md](../VERSIONING.md) when releasing

## Limitations

Describe remaining work or material compatibility limits.

## User experience

For user-facing changes, link the flow, requirement IDs and acceptance
checklist. Identify surfaces tested, simulated results, accessibility checks
and remaining gaps. Include only sanitized evidence. Omit for internal work.
