# Agent Tools

Standalone command-line tools that reduce the friction and risk of working
with coding agents.

## Tools

| Tool | Purpose |
| --- | --- |
| [`wt`](./worktree-manager/README.md) | Manage git worktrees with one tmux window per branch |
| [`sb`](./sandbox-manager/README.md) | Run agents in a Lima VM on macOS or an ephemeral `bubblewrap` sandbox on Linux |
| [`mcp-broker`](./mcp-broker/README.md) | Keep external-service credentials on the host and apply tool-call policy |
| [`broker-cli`](./broker-cli/README.md) | Discover broker tools and expose them as typed CLI subcommands |
| [`local-git-mcp`](./local-git-mcp/README.md) | Perform authenticated git remote operations with host credentials |
| [`local-gh-mcp`](./local-gh-mcp/README.md) | Perform GitHub operations through the host's authenticated `gh` CLI |

Each tool is independently usable. `model-broker` is a separate service for
model traffic and Pi tool approvals; it is not part of this repository.

## Requirements

- Go 1.25 or later
- GNU Make
- tmux for `wt`
- Lima for the full `sb` VM lifecycle on macOS
- `bubblewrap` for Linux `sb shell`

## Quick Start

On macOS, install shared dependencies first:

```bash
brew bundle
```

Build and install every tool:

```bash
make install
```

Or install one tool:

```bash
cd worktree-manager
make install
```

Use the linked component README for its quick start, configuration, and
development commands.

## Common Combinations

### Worktrees and isolated agents

`wt` can launch any agent command directly or wrap it with `sb`:

```json
{
  "launch_command": "sb shell -- codex"
}
```

Use `sb shell --online` only when the launched process needs network access.

For the `agent-tools` portion of a brokered Pi setup, see
[Pi worktrees and sandboxes](./pi-sandbox-guide.md). The end-to-end setup is
owned by the
[model-broker Pi stack guide](https://github.com/gwjenseniii/model-broker/blob/main/docs/pi-workflow.md).

### Credentialed tools from a sandbox

Run `mcp-broker` on the host with `local-git-mcp`, `local-gh-mcp`, or other
MCP servers behind it. Sandboxed agents connect only to the broker, which
applies rules, records calls, and handles approvals without placing service
credentials in the sandbox.

Agents that prefer shell commands can use `broker-cli` against the same
broker catalog.

## Development

The root Makefile runs the corresponding target in every tool:

```bash
make build
make test
make lint
make fmt
make tidy
make audit
```

Run a component's Makefile when working on only that tool.

## Related

- [agent-config](https://github.com/averycrespi/agent-config) — reusable agent
  configuration, hooks, skills, and Pi extensions
- [model-broker](https://github.com/gwjenseniii/model-broker) — model routing,
  API authentication, approvals, and audit data

## License

MIT
