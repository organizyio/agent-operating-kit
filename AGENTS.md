# Contributor and Agent Instructions

Read README.md, CONTRIBUTING.md, and .specify/memory/constitution.md first.
Inspect branch and working-tree status before editing; preserve unrelated work.
Run `make check` and project-specific checks before publishing changes.
Use Conventional Commit prefixes and report the checks actually run.

For substantial features, maintain one specification, plan, and task list under
`specs/<number>-<feature>/`. Use the pinned CLI through `scripts/speckit.sh`.
Small fixes may use an issue/PR with reproduction and verification evidence.
Do not claim planned behavior is implemented or that scaffold tests establish
production compatibility. Keep credentials, local settings, and runtime state
out of Git. Use verbose logs when helpful; never log sensitive payloads.

Use ./scripts/aok for kit authoring and cmd/aok for release CLI behavior.
Preserve the Python and Go entry points. Run make test for product changes.
Keep WorkKit fixtures offline and regenerate contracts through the commands in
.github/workflows/ci.yml. Never enroll a service or use live credentials in CI.

For user-facing changes, update the affected [UX flows](docs/ux/README.md),
Spec Kit requirements, acceptance checklist and verification evidence in
the same change. Use the [project templates](docs/spec-kit.md#ux-artifacts)
when creating a flow. Distinguish simulated coverage from live observations.
Use synthetic examples and sanitized visuals. Internal-only changes need no
new flow document.
