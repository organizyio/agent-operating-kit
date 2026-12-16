# Migration verification

GitHub repository ID `1237867894` remained public. All ten branch tips,
three tags and the three releases with their asset IDs matched at transfer.
The default branch had 138 commits at `d2643ab`.

Local setup ran twice with `./scripts/bootstrap.sh --no-hooks`.
Kit validation printed the success summary and Spec Kit reported its version.
Use the PR checks for revision-specific results from environment verification,
Go tests, Python workflows, cross-compilation and delivery checks.
These checks cover disposable environments. Managed cloud builds and release
publication are outside this change.
