# AGENTS.md

## Rules

- See `README.md`, `docs/ai/gopls.md`

- This is a coursework, human should do it. Agent may only solve
  some trivial boilerplate tasks and setup the infrastructure.

- Do not edit markdown files, they should be written by human.

- Do not implement everything by you own. Work with a human in
  a lockstep.

- Prefer native Zed editor tools over shell commands such as
  `diagnostics`, `fetch`, `find_path`, `grep`, `list_directory`,
  `read_file`, `search_web`, `copy_path`, `create_directory`,
  `delete_path`, `edit_file`, `move_path`, `write_file`,
  `terminal`, `skill`, `spawn_agent`.

- Prefer `mcp:gopls` tools over shell commands such as
  `go_workspace`, `go_vulncheck`, `go_search`, `go_file_context`,
  `go_package_api`, `go_symbol_references`, `go_rename_symbol`,
  `go_diagnostics`.

- Prefer following terminal commands, as they are ran with no approval:
  `echo`, `ls`, `grep`, `cat`, `sed`,
  `git diff`, `git status`, `git log`,
  `go (build|run|test)`, `^precommit`

- Use `pre-commit` command for a verification, see `README.md` for usage.

- Note, that commands are run inside the sandbox.

- Speak ASD-STE100 english, be concise.

- Do not write comments in source files.

- Do not add Go unit tests, check only via stdin/stdout
  or integration tests.

- You can find dependencies (packages) source code in
  `~/go/pkg/mod`.

- Be careful about thinking. Ensure you do not report thinking
  to user, only the concise report.
