# Pi Worktrees and Sandboxes

This guide covers only the `agent-tools` part of a brokered Pi workflow:
using `wt` to create one worktree and tmux window per branch, and `sb` to run
the launched agent in an isolated Linux shell.

For broker startup, Pi extensions, authentication, model selection, and the
complete order of operations, use the
[canonical Pi stack setup](https://github.com/gwjenseniii/model-broker/blob/main/docs/pi-workflow.md).

## Responsibilities

- `wt` creates and removes worktrees, manages tmux windows, and launches a
  configured command.
- `sb` provides the isolation boundary. On Linux it uses `bubblewrap` and is
  offline by default.
- `pi-dev-sandbox` selects the Pi source checkout and broker extensions. It
  is maintained in `pi-broker-extensions`; it is not a sandbox.
- `model-broker` and `pi-broker-extensions` own the broker protocol and Pi
  integration.

## Install the Tools

From an `agent-tools` checkout:

```bash
cd worktree-manager
make install
cd ../sandbox-manager
make install
```

`wt` requires tmux. Linux `sb shell` requires `bubblewrap`. See the
[worktree-manager README](./worktree-manager/README.md) and
[sandbox-manager README](./sandbox-manager/README.md) for platform support,
configuration fields, and every command.

## Provide a Stable Pi Launcher

The maintained source launcher is
`pi-broker-extensions/examples/pi-dev-sandbox`. Make it available at a stable
path rather than copying its contents into `wt` configuration:

```bash
mkdir -p "$HOME/bin"
ln -s /path/to/pi-broker-extensions/examples/pi-dev-sandbox \
  "$HOME/bin/pi-dev-sandbox"
```

If the destination exists, inspect and update it deliberately. The launcher
expects the broker and Pi environment described by the canonical guide.

## Configure `wt`

Create or edit `~/.config/wt/config.json`:

```json
{
  "launch_command": "sb shell --online -- ~/bin/pi-dev-sandbox",
  "forward_env": [
    "MODEL_BROKER_API_KEY",
    "MODEL_BROKER_AUTH_HEADER",
    "MODEL_BROKER_ENDPOINT",
    "MODEL_BROKER_MODEL",
    "MODEL_BROKER_MODEL_NAME",
    "PI_MONO",
    "PI_BROKER_EXTENSIONS",
    "PI_TEST_SH",
    "PI_SANDBOX_AGENT_DIR"
  ],
  "setup_scripts": [],
  "copy_files": []
}
```

`forward_env` contains names, not secrets. `wt` copies the values present in
the shell that runs `wt add` into the launch command. Recreate an existing
tmux window after changing those values; `wt` does not resend the command to
an already existing window.

Use `setup_scripts` for repeatable repository bootstrap commands and
`copy_files` for untracked per-worktree files. Keep secrets out of versioned
scripts.

## Configure `sb`

The current worktree is writable automatically. Add only the extra state
directories the launched agent needs to `~/.config/sb/config.json`:

```json
{
  "mounts": [
    "~/.pi-dev-sandbox-agent",
    "~/.cache",
    "~/.npm"
  ]
}
```

If the Pi launcher uses a different agent directory, mount that directory
instead.

On Linux:

- `sb shell -- command` unshares the network namespace.
- `sb shell --online -- command` keeps networking and logs a warning.

Broker-backed Pi, hosted providers, Slack, and TCP-based MCP services require
`--online`. In online Linux mode a host broker on `127.0.0.1` remains
reachable. Containers and VMs may require a bridge or host address instead.

## Daily Workflow

Run `wt` from a repository's main checkout:

```bash
wt add -a feat/my-change
wt attach feat/my-change
wt rm feat/my-change
```

The worktree is created under
`~/.local/share/wt/worktrees/<repo>/<repo>-<branch>`, and its tmux window is
in the `wt-<repo>` session.

## Troubleshooting

- **Pi does not start:** attach to the window with `wt attach <branch>` and
  check the launcher path, `PI_MONO`, `PI_BROKER_EXTENSIONS`, and
  `PI_TEST_SH`.
- **Broker requests return 401:** forward `MODEL_BROKER_API_KEY` and
  `MODEL_BROKER_AUTH_HEADER`; the latter must be `true` for the standalone Pi
  provider.
- **The broker is unreachable:** use `sb shell --online` and test the endpoint
  from inside the same environment as Pi.
- **A model alias is rejected:** set `MODEL_BROKER_MODEL` to a served model or
  configure the matching alias in `model-broker`.
- **The launch command did not update:** remove and recreate the branch's tmux
  window, or run the launcher manually in the existing window.
