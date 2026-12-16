# CLI principles

- Identify the entry point before showing a command. Some commands exist only in Go.
- Keep validation usable without an account or live service.
- Provide text diagnostics and exit codes so terminal users and CI can respond.
- Use temporary targets for examples that render files. Explain overwrite behavior first.
