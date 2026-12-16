# Agent Operating Kit design

The [architecture](docs/architecture.md) describes the neutral kit. Packs
declare capabilities and adapters render them for a target. Keep target-specific
settings out of neutral inputs. The checkout CLI validates kit content with
stdlib Python. The Go distribution handles installed workflows without Python.

The [CLI experience](docs/ux/README.md) records observable behavior.
[Spec Kit](docs/spec-kit.md) tracks proposed changes separately from the
shipped packs. Contributor tooling must stay outside release dependencies.
