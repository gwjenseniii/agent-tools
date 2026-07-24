# Sandbox Manager (sb)

Manage isolated sandboxes for running AI coding agents. On macOS, `sb` manages a Lima VM. On Linux, `sb shell` provides an ephemeral `bubblewrap` sandbox for launching agents offline by default.

## Install

```bash
cd sandbox-manager && make install
```

Requires Go 1.25+ and [Lima](https://lima-vm.io/).

On Linux, `sb shell` additionally requires `bubblewrap` (`bwrap`).

## Quick Start

```bash
# Create, start, and provision a sandbox
sb create

# Check status
sb status

# Open a shell
sb shell

# Run a command in the sandbox
sb shell -- uname -a

# Linux: launch an offline agent in an ephemeral sandbox
sb shell -- codex

# Linux: allow network access when the model backend requires it
sb shell --online -- codex

# Stop the sandbox
sb stop

# Start it again
sb start

# Re-provision (copy files and run scripts)
sb provision

# Destroy the sandbox
sb destroy
```

## Commands

### `sb create`

Creates, starts, and provisions the sandbox VM. Handles all states:

- **Not created** — renders the Lima template, creates and starts the VM, then provisions it
- **Stopped** — starts the VM and re-provisions it
- **Running** — re-provisions the VM

Safe to re-run at any time.

This command is available on macOS only.

### `sb start`

Starts a stopped sandbox. Errors if the VM doesn't exist.

This command is available on macOS only.

### `sb stop`

Stops a running sandbox. No-op if already stopped or not created.

This command is available on macOS only.

### `sb destroy [--force]`

Destroys the sandbox VM. Stops it first if running. Prompts for confirmation unless `--force` is passed.

This command is available on macOS only.

### `sb provision`

Re-runs provisioning on a running sandbox: copies files and executes scripts from the config. Useful after changing config without recreating the VM.

This command is available on macOS only.

### `sb status`

Prints the sandbox status: `running`, `stopped`, or `not created`.

This command is available on macOS only.

### `sb shell [--online] [-- command]`

Opens an interactive shell in the sandbox, or runs a command if arguments are provided after `--`.

- On macOS, this opens a shell in the Lima VM.
- On Linux, this launches an ephemeral `bubblewrap` sandbox.
- Linux defaults to `--offline` behavior by unsharing the network namespace.
- Use `--online` on Linux when the agent itself needs direct network access, for example to reach a remote model API. `sb` logs a warning when you do this.

### `sb config`

| Subcommand        | Description                                            |
| ----------------- | ------------------------------------------------------ |
| `sb config edit`    | Open config in `$EDITOR` (creates defaults if missing) |
| `sb config path`    | Print config file path                                 |
| `sb config refresh` | Create or update config with latest defaults           |

## Configuration

Config file: `~/.config/sb/config.json` (follows XDG)

```json
{
  "image": "ubuntu-24.04",
  "cpus": 4,
  "memory": "4GiB",
  "disk": "100GiB",
  "mounts": ["~/.claude", "~/.config/codex"],
  "copy_paths": ["scripts/provision.sh"],
  "scripts": ["scripts/provision.sh"]
}
```

| Field        | Type     | Default          | Description                                                           |
| ------------ | -------- | ---------------- | --------------------------------------------------------------------- |
| `image`      | string   | `"ubuntu-24.04"` | Ubuntu cloud image version                                            |
| `cpus`       | int      | `4`              | Number of CPUs allocated to the VM                                    |
| `memory`     | string   | `"4GiB"`         | Memory allocated to the VM                                            |
| `disk`       | string   | `"100GiB"`       | Disk size for the VM                                                  |
| `mounts`     | string[] | `[]`             | Host directories to mount (writable) in the VM                        |
| `copy_paths` | string[] | `[]`             | Files/directories to copy into the VM (format: `"src"` or `"src:dst"`, `~/` supported) |
| `scripts`    | string[] | `[]`             | Provisioning scripts to run in the VM (paths relative to host)        |

### Copy paths

Copy paths support two formats:
- `"path/to/file"` — copies to the same path in the VM
- `"local/path:guest/path"` — copies to a different path in the VM

Paths starting with `~/` are expanded to the user's home directory. Directories are detected automatically and copied recursively.

### Linux shell mounts

On Linux, `sb shell` reuses `mounts` as additional writable bind mounts inside the `bubblewrap` sandbox. The current working directory is always mounted writable automatically, so `wt` worktrees can be edited normally inside isolated tmux windows.

Typical Linux config for agent workflows:

```json
{
  "mounts": ["~/.claude", "~/.config/codex", "~/.cache/codex"]
}
```

That keeps the worktree isolated and offline by default, while still letting the launched agent read or update its local config and cache directories when needed.

## Paths

| Resource | Location                       |
| -------- | ------------------------------ |
| Config   | `~/.config/sb/config.json`     |
| VM name  | `sb` (in Lima)                 |

## Development

```bash
make build    # Build to ./sb
make install  # Install to $GOPATH/bin/sb
make test     # Run tests with race detector
make lint     # Run golangci-lint
make fmt      # Format with goimports
make tidy     # go mod tidy + verify
make audit    # tidy + fmt + lint + test + govulncheck
```

## Architecture

See [DESIGN.md](DESIGN.md) for the full design document.

```
cmd/
  sb/             CLI entry point
  *.go            Cobra commands (thin wrappers)
internal/
  config/         Config loading + XDG path functions
  exec/           Runner interface abstracting os/exec
  lima/           Lima VM client (limactl wrapper)
  linux/          Ephemeral Linux shell sandbox via bubblewrap
  sandbox/        Orchestration (lifecycle + provisioning + template)
```
