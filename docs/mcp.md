# LayerLint MCP

LayerLint exposes a **read-only** [Model Context Protocol](https://modelcontextprotocol.io) server over stdio. AI coding agents can scan Dockerfiles, lint content before it is saved, and look up rule metadata without shelling out manually.

## Start the server

```bash
layerlint mcp
```

The process speaks newline-delimited JSON-RPC on stdin/stdout and logs to stderr.

## Tools

| Tool | Purpose |
|------|---------|
| `scan_path` | Recursively discover and lint Dockerfiles at file or directory paths |
| `lint_dockerfile` | Lint raw Dockerfile content in memory |
| `list_rules` | List compact rule summaries (no code examples) |
| `explain_rule` | Explain one rule by ID or slug, including bad/good Dockerfile examples |

All tools are annotated with `readOnlyHint: true`.

Optional `fail_on_severity` on scan tools: `low`, `medium`, or `high` (default `medium`).

## Client configuration

### Cursor / Claude Desktop

```json
{"mcpServers":{"layerlint":{"command":"layerlint","args":["mcp"]}}}
```

Use the absolute path to the `layerlint` binary if it is not on your PATH.

### Claude Code

```bash
claude mcp add layerlint -- layerlint mcp
```

### Codex

Add to `~/.codex/config.toml`:

```toml
[mcp_servers.layerlint]
command = "layerlint"
args = ["mcp"]
```

## Docker

Run the MCP server from a container (project mounted read-only at `/work`):

```bash
docker pull ghcr.io/vviveksharma/layerlint:3.0.0

docker run -i --rm \
  -v "$PWD":/work:ro \
  -w /work \
  ghcr.io/vviveksharma/layerlint:3.0.0 \
  mcp
```

Configure the client to invoke `docker` with the appropriate `run` arguments and image tag. See the [README MCP section](https://github.com/vviveksharma/layerLint#mcp) for a full JSON example.

## Schemas and examples

Full request/response examples: [mcp_tools.md](https://github.com/vviveksharma/layerLint/blob/main/mcp_tools.md) in the repository.

## MCPRush

LayerLint is listed on [MCPRush](https://mcprush.com/claim?s=layerlint-mcp) for MCP discovery and setup.

Website: [layerlint.in/docs/mcp](https://layerlint.in/docs/mcp) (setup guide) · [layerlint.in/#mcp](https://layerlint.in/#mcp)