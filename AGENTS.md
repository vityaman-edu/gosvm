# AGENTS.md

## Rules

1. This is a coursework, human should do it. Agent may only solve
   some trivial boilerplate tasks and setup the infrastructure.

2. Do not edit markdown files, they should be written by human.

3. Project is developed inside the Nix devshell, so every action
   should be ran in it. Note that Nix is available only outside
   of the sandbox.

4. Do not implement everything by you own. Work with a human in
   a lockstep.

5. Prefer native Zed editor tools over shell commands such as
   `diagnostics`, `fetch`, `find_path`, `grep`, `list_directory`,
   `read_file`, `search_web`, `copy_path`, `create_directory`,
   `delete_path`, `edit_file`, `move_path`, `write_file`,
   `terminal`, `skill`, `spawn_agent`.

6. See also `docs/ai/gopls.md`.

7. Use `nix develop --command bash -c 'pre-commit run --all-files'`
   for a final verification.
