# Worktree Manager (wt)

Manage git worktrees with tmux integration. One command to spin up a worktree with a tmux window and agent launch, one command to tear it down.

## Install

```bash
cd worktree-manager && make install
```

Requires Go 1.25+ and tmux.

## Quick Start

```bash
# Create a worktree for a branch
wt add feat/my-feature

# Create and immediately attach
wt add -a feat/my-feature

# Attach to the tmux session
wt attach

# Attach to a specific branch window
wt attach feat/my-feature

# Remove a worktree
wt rm feat/my-feature

# Force-remove a dirty worktree
wt rm --force feat/my-feature

# Remove worktree and delete the branch
wt rm -d feat/my-feature
```

## Commands

### `wt add <branch> [-a]`

Creates a worktree for the given branch:

1. Creates a git worktree at `~/.local/share/wt/worktrees/<repo>/<repo>-<branch>`
2. Copies any configured files from the main repo
3. Runs any configured setup scripts
4. Creates a tmux window in the `wt-<repo>` session
5. Sends the configured launch command (e.g. `claude`)

Skips any steps already completed. Pass `-a` to attach after creation.

### `wt rm <branch> [--force | -f] [-d | -D]`

Removes the worktree for the given branch:

1. Removes the git worktree
2. Kills the tmux window

Use `--force` or `-f` to force-remove a dirty worktree with modified or untracked files.

Does **not** delete the branch unless `-d` (safe delete) or `-D` (force delete) is passed.

### `wt attach [branch]`

Attaches to the tmux session. If a branch is given, switches to that window. If already inside the `wt` tmux socket, uses `switch-client` instead of `attach-session`.

Works from both the main repo and worktrees.

Shell completion for `wt attach` only suggests branches that currently have an attachable tmux window. If a worktree still exists but its tmux window is gone, `wt attach <branch>` will fail and that branch will not be suggested; run `wt add <branch>` to recreate the window.

Shell completion for `wt rm` suggests branches that currently have a managed worktree, even if their tmux window is missing.

### `wt config`

| Subcommand          | Description                                            |
| ------------------- | ------------------------------------------------------ |
| `wt config edit`    | Open config in `$EDITOR` (creates defaults if missing) |
| `wt config path`    | Print config file path                                 |
| `wt config refresh` | Create or update config with latest defaults           |

## Configuration

Config file: `~/.config/wt/config.json` (follows XDG)

```json
{
  "launch_command": "claude",
  "setup_scripts": ["scripts/setup.sh"],
  "copy_files": [".claude/settings.local.json", ".env.local"],
  "forward_env": ["MY_API_TOKEN", "MY_API_ENDPOINT"]
}
```

| Field            | Type     | Description                                                                     |
| ---------------- | -------- | ------------------------------------------------------------------------------- |
| `launch_command` | string   | Command sent to tmux window after creation (e.g. `"claude"`)                    |
| `setup_scripts`  | string[] | Scripts to run in the worktree after creation (paths relative to worktree root) |
| `copy_files`     | string[] | Files to copy from the main repo to the worktree (paths relative to repo root)  |
| `forward_env`    | string[] | Exact environment variable names to copy from the current shell into the launched command if they are set |

## Running Isolated Agents On Linux

`wt` already gives you the parallelism: one worktree and one tmux window per branch. To add isolation on Linux, point `launch_command` at `sb shell` instead of launching the agent directly.

Example `~/.config/wt/config.json`:

```json
{
  "launch_command": "sb shell -- codex",
  "forward_env": ["MY_API_TOKEN"]
}
```

That creates the normal `wt` tmux window, but the agent process in each window runs inside an offline `bubblewrap` sandbox. If your model provider is remote and the agent must reach the internet directly, make that explicit:

```json
{
  "launch_command": "sb shell --online -- codex",
  "forward_env": ["MY_API_TOKEN"]
}
```

Use `~/.config/sb/config.json` to add any extra writable mounts the agent needs, such as `~/.claude` or `~/.config/codex`.

`forward_env` is intentionally agnostic about what the variables mean. `wt` does not interpret them. It just prefixes the launch command with `NAME='value'` assignments for the exact names you list when those names are present in the shell that runs `wt add`.

## Paths

| Resource     | Location                                             |
| ------------ | ---------------------------------------------------- |
| Worktrees    | `~/.local/share/wt/worktrees/<repo>/<repo>-<branch>` |
| Config       | `~/.config/wt/config.json`                           |
| Tmux socket  | `-L wt`                                              |
| Tmux session | `wt-<repo>`                                          |
| Tmux window  | `<sanitized-branch>`                                 |

Branch names are sanitized: non-alphanumeric characters (except hyphens) become hyphens. `feat/my-thing` becomes `feat-my-thing`.

## Development

```bash
make build    # Build to ./wt
make install  # Install to $GOPATH/bin/wt
make test     # Run tests with race detector
make lint     # Run golangci-lint
make fmt      # Format with goimports
make tidy     # go mod tidy + verify
make audit    # tidy + fmt + lint + test + govulncheck
```
