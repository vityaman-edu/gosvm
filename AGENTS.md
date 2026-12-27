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

- Use `pre-commit run --all-files` command for a verification.

- Note, that commands are run inside the sandbox.

- Speak ASD-STE100 english, be concise.

- Do not write comments in source files.

- Do not add Go unit tests, check only via stdin/stdout
  or integration tests.
