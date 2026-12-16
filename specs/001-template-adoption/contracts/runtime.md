# Runtime contract

Keep Python kit validation stdlib-only. Build the Go release CLI from
`./cmd/aok` using the module path declared in that revision. Existing tags
keep their original module path. Preserve the WinGet identifier
`ArmanAvanesyan.AgentOperatingKit` and existing JSON Schema identifiers.
Do not bundle development hooks, agent configuration or setup caches with the CLI.
