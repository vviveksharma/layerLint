# LayerLint MCP tools

LayerLint exposes four read-only tools through a [Model Context Protocol](https://modelcontextprotocol.io) server over stdio.

The responses below were captured from a local build of this repository. They were produced by starting `layerlint mcp` and sending JSON-RPC requests over stdio. The server reported version `v2.0.0`, which matches the checked-in release version.

## Start the server

```bash
go build -o layerlint ./cmd/layerlint
./layerlint mcp
```

The process speaks newline-delimited JSON-RPC on stdin/stdout and logs to stderr. In MCP Inspector (or any MCP client), use:

- **Transport:** stdio
- **Command:** absolute path to the `layerlint` binary
- **Args:** `mcp`

Client configuration example:

```json
{"mcpServers":{"layerlint":{"command":"layerlint","args":["mcp"]}}}
```

Clients may start the server outside your project directory. Use absolute paths for the binary and for `scan_path` inputs.

## Tools

| Tool | Purpose | Arguments |
|------|---------|-----------|
| `scan_path` | Recursively discover and lint Dockerfiles on disk | `paths` (array of files or directories) |
| `lint_dockerfile` | Lint raw Dockerfile content in memory, before writing it to disk | `content` (string) |
| `list_rules` | List every built-in rule with IDs, severities, descriptions, and examples | none |
| `explain_rule` | Explain one rule by ID or slug | `rule_id` (string) |

All four tools are annotated with `"readOnlyHint": true`. Every result includes:

- `structuredContent`: the typed object a client should use.
- `content[0].text`: the same payload serialized as a JSON string (for errors, the plain error text).

## Protocol handshake

The server accepts the standard MCP `initialize` request. A local run returned:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "result": {
    "capabilities": {
      "tools": {}
    },
    "protocolVersion": "2025-06-18",
    "serverInfo": {
      "name": "layerlint",
      "version": "v2.0.0"
    }
  }
}
```

Send `notifications/initialized` after the handshake, then call `tools/list` or `tools/call`.

## 1. `scan_path`

Recursively finds `Dockerfile`, `Dockerfile.*`, and `*.dockerfile` files under each path, skipping `.git`, `node_modules`, and `vendor`. The path may be a file or a directory.

Input schema:

```json
{
  "type": "object",
  "properties": {
    "paths": {
      "type": "array",
      "items": {
        "type": "string"
      },
      "description": "Files or directories to scan recursively for Dockerfiles"
    }
  },
  "required": [
    "paths"
  ],
  "additionalProperties": false
}
```

Request:

```json
{
  "jsonrpc": "2.0",
  "id": 6,
  "method": "tools/call",
  "params": {
    "name": "scan_path",
    "arguments": {
      "paths": [
        "testFiles/broad-copy-before-deps-failure"
      ]
    }
  }
}
```

Response:

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"finding_count\":4,\"findings\":[{\"File\":\"testFiles/broad-copy-before-deps-failure\",\"Line\":5,\"Message\":\"This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.\",\"RuleID\":\"dockerfile/broad-copy-before-deps\",\"Severity\":\"high\",\"Suggestion\":\"Copy dependency manifests first, install dependencies, then copy the rest of the source.\",\"Title\":\"Dependency install runs after broad source copy\"},{\"File\":\"testFiles/broad-copy-before-deps-failure\",\"Line\":1,\"Message\":\"This Dockerfile has no adjacent .dockerignore, so unnecessary files may be sent in the build context.\",\"RuleID\":\"dockerfile/missing-dockerignore\",\"Severity\":\"medium\",\"Suggestion\":\"Add a .dockerignore file to exclude files like .git, node_modules, build output, logs, and secrets.\",\"Title\":\".dockerignore file is missing\"},{\"File\":\"testFiles/broad-copy-before-deps-failure\",\"Line\":5,\"Message\":\"This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.\",\"RuleID\":\"dockerfile/build-without-cache-mount\",\"Severity\":\"low\",\"Suggestion\":\"Add a BuildKit cache mount for compiler or package-manager cache directories.\",\"Title\":\"Build or dependency step does not use a cache mount\"},{\"File\":\"testFiles/broad-copy-before-deps-failure\",\"Line\":6,\"Message\":\"This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.\",\"RuleID\":\"dockerfile/build-without-cache-mount\",\"Severity\":\"low\",\"Suggestion\":\"Add a BuildKit cache mount for compiler or package-manager cache directories.\",\"Title\":\"Build or dependency step does not use a cache mount\"}],\"passed\":false,\"scanned_files\":[\"testFiles/broad-copy-before-deps-failure\"]}"
    }
  ],
  "structuredContent": {
    "finding_count": 4,
    "findings": [
      {
        "File": "testFiles/broad-copy-before-deps-failure",
        "Line": 5,
        "Message": "This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.",
        "RuleID": "dockerfile/broad-copy-before-deps",
        "Severity": "high",
        "Suggestion": "Copy dependency manifests first, install dependencies, then copy the rest of the source.",
        "Title": "Dependency install runs after broad source copy"
      },
      {
        "File": "testFiles/broad-copy-before-deps-failure",
        "Line": 1,
        "Message": "This Dockerfile has no adjacent .dockerignore, so unnecessary files may be sent in the build context.",
        "RuleID": "dockerfile/missing-dockerignore",
        "Severity": "medium",
        "Suggestion": "Add a .dockerignore file to exclude files like .git, node_modules, build output, logs, and secrets.",
        "Title": ".dockerignore file is missing"
      },
      {
        "File": "testFiles/broad-copy-before-deps-failure",
        "Line": 5,
        "Message": "This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.",
        "RuleID": "dockerfile/build-without-cache-mount",
        "Severity": "low",
        "Suggestion": "Add a BuildKit cache mount for compiler or package-manager cache directories.",
        "Title": "Build or dependency step does not use a cache mount"
      },
      {
        "File": "testFiles/broad-copy-before-deps-failure",
        "Line": 6,
        "Message": "This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.",
        "RuleID": "dockerfile/build-without-cache-mount",
        "Severity": "low",
        "Suggestion": "Add a BuildKit cache mount for compiler or package-manager cache directories.",
        "Title": "Build or dependency step does not use a cache mount"
      }
    ],
    "passed": false,
    "scanned_files": [
      "testFiles/broad-copy-before-deps-failure"
    ]
  }
}
```

Notes:

- `scanned_files` lists the files that were linted.
- `passed` is `true` only when `finding_count` is `0`.
- Relative paths are resolved against the server process's working directory; prefer absolute paths in client configs.

## 2. `lint_dockerfile`

Lints Dockerfile content held in memory. It does not create a temporary file. Filesystem-dependent rules (currently `missing-dockerignore`, which needs an adjacent `.dockerignore`) are skipped, and every finding is attributed to `"Dockerfile"`.

Input schema:

```json
{
  "type": "object",
  "properties": {
    "content": {
      "type": "string",
      "description": "Raw Dockerfile content to validate before writing to disk"
    }
  },
  "required": [
    "content"
  ],
  "additionalProperties": false
}
```

Request:

```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "method": "tools/call",
  "params": {
    "name": "lint_dockerfile",
    "arguments": {
      "content": "FROM golang:latest\\nCOPY . .\\nRUN go mod download\\n"
    }
  }
}
```

Response:

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"finding_count\":3,\"findings\":[{\"File\":\"Dockerfile\",\"Line\":3,\"Message\":\"This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.\",\"RuleID\":\"dockerfile/broad-copy-before-deps\",\"Severity\":\"high\",\"Suggestion\":\"Copy dependency manifests first, install dependencies, then copy the rest of the source.\",\"Title\":\"Dependency install runs after broad source copy\"},{\"File\":\"Dockerfile\",\"Line\":3,\"Message\":\"This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.\",\"RuleID\":\"dockerfile/build-without-cache-mount\",\"Severity\":\"low\",\"Suggestion\":\"Add a BuildKit cache mount for compiler or package-manager cache directories.\",\"Title\":\"Build or dependency step does not use a cache mount\"},{\"File\":\"Dockerfile\",\"Line\":1,\"Message\":\"Base image 'golang:latest' uses ':latest' or no tag (implicit :latest), so builds are not reproducible — the exact image contents can change when the upstream image is updated.\",\"RuleID\":\"dockerfile/unpinned-base-image-tag\",\"Severity\":\"medium\",\"Suggestion\":\"Pin to a specific version tag (e.g., 'golang:1.23.0') for fully reproducible builds, or use a rolling tag like 'golang:latest' or 'golang:bookworm' if you prefer automatic security updates. For maximum supply-chain security, use a digest pin (e.g., 'node@sha256:...').\",\"Title\":\"Unpinned base image tag detected\"}],\"passed\":false,\"scanned_files\":[\"Dockerfile\"]}"
    }
  ],
  "structuredContent": {
    "finding_count": 3,
    "findings": [
      {
        "File": "Dockerfile",
        "Line": 3,
        "Message": "This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.",
        "RuleID": "dockerfile/broad-copy-before-deps",
        "Severity": "high",
        "Suggestion": "Copy dependency manifests first, install dependencies, then copy the rest of the source.",
        "Title": "Dependency install runs after broad source copy"
      },
      {
        "File": "Dockerfile",
        "Line": 3,
        "Message": "This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.",
        "RuleID": "dockerfile/build-without-cache-mount",
        "Severity": "low",
        "Suggestion": "Add a BuildKit cache mount for compiler or package-manager cache directories.",
        "Title": "Build or dependency step does not use a cache mount"
      },
      {
        "File": "Dockerfile",
        "Line": 1,
        "Message": "Base image 'golang:latest' uses ':latest' or no tag (implicit :latest), so builds are not reproducible — the exact image contents can change when the upstream image is updated.",
        "RuleID": "dockerfile/unpinned-base-image-tag",
        "Severity": "medium",
        "Suggestion": "Pin to a specific version tag (e.g., 'golang:1.23.0') for fully reproducible builds, or use a rolling tag like 'golang:latest' or 'golang:bookworm' if you prefer automatic security updates. For maximum supply-chain security, use a digest pin (e.g., 'node@sha256:...').",
        "Title": "Unpinned base image tag detected"
      }
    ],
    "passed": false,
    "scanned_files": [
      "Dockerfile"
    ]
  }
}
```

Note that `missing-dockerignore` is absent even though this content would trigger it on disk, because there is no filesystem context.

## 3. `list_rules`

Returns all 13 built-in rules without their code examples. This example shows the first two entries of `structuredContent.rules`; the real response contains all 13, and `content[0].text` carries the same objects as a JSON string.

Request:

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "method": "tools/call",
  "params": {
    "name": "list_rules",
    "arguments": {}
  }
}
```

Response (excerpt from the real response):

```json
{
  "structuredContent": {
    "rules": [
      {
        "category": "Layer Caching",
        "default_severity": "high",
        "description": "Copying the full source tree before installing dependencies invalidates the dependency cache on every code change.",
        "fix": "Copy only dependency manifests first, install dependencies, then copy the rest of the source.",
        "id": "dockerfile/broad-copy-before-deps",
        "impact": "Every code change re-runs dependency installation, so CI feedback takes longer.",
        "needs_filesystem_context": false,
        "severities_emitted": [
          "high"
        ],
        "slug": "broad-copy-before-deps",
        "title": "Dependency install runs after broad source copy",
        "why": "Dependency layers rebuild whenever any source file changes, even if dependency manifests did not."
      },
      {
        "category": "Reproducibility",
        "default_severity": "high",
        "description": "Installing dependencies without copying the lockfile defeats reproducible builds.",
        "fix": "Copy the lockfile alongside the manifest and install with npm ci or --frozen-lockfile.",
        "id": "dockerfile/manifest-without-lockfile",
        "impact": "Non-reproducible builds and version drift between environments.",
        "needs_filesystem_context": false,
        "severities_emitted": [
          "high",
          "medium"
        ],
        "slug": "manifest-without-lockfile",
        "title": "Dependency install without lockfile",
        "why": "Without a lockfile, installs can resolve different versions between builds."
      }
    ]
  }
}
```

The live response reported `13` rules. Neither list_rules nor explain_rule includes code examples.

## 4. `explain_rule`

Returns one rule's metadata: ID, slug, severity, description, why it matters, impact, fix, and category. Code examples are not included. The argument accepts the full ID (`dockerfile/<slug>`) or just the slug.

Input schema:

```json
{
  "type": "object",
  "properties": {
    "rule_id": {
      "type": "string",
      "description": "Rule ID to explain (e.g. broad-copy-before-deps)"
    }
  },
  "required": [
    "rule_id"
  ],
  "additionalProperties": false
}
```

Request:

```json
{
  "jsonrpc": "2.0",
  "id": 4,
  "method": "tools/call",
  "params": {
    "name": "explain_rule",
    "arguments": {
      "rule_id": "broad-copy-before-deps"
    }
  }
}
```

Response:

```json
{
  "content": [
    {
      "type": "text",
      "text": "{\"category\":\"Layer Caching\",\"default_severity\":\"high\",\"description\":\"Copying the full source tree before installing dependencies invalidates the dependency cache on every code change.\",\"fix\":\"Copy only dependency manifests first, install dependencies, then copy the rest of the source.\",\"id\":\"dockerfile/broad-copy-before-deps\",\"impact\":\"Every code change re-runs dependency installation, so CI feedback takes longer.\",\"needs_filesystem_context\":false,\"severities_emitted\":[\"high\"],\"slug\":\"broad-copy-before-deps\",\"title\":\"Dependency install runs after broad source copy\",\"why\":\"Dependency layers rebuild whenever any source file changes, even if dependency manifests did not.\"}"
    }
  ],
  "structuredContent": {
    "category": "Layer Caching",
    "default_severity": "high",
    "description": "Copying the full source tree before installing dependencies invalidates the dependency cache on every code change.",
    "fix": "Copy only dependency manifests first, install dependencies, then copy the rest of the source.",
    "id": "dockerfile/broad-copy-before-deps",
    "impact": "Every code change re-runs dependency installation, so CI feedback takes longer.",
    "needs_filesystem_context": false,
    "severities_emitted": [
      "high"
    ],
    "slug": "broad-copy-before-deps",
    "title": "Dependency install runs after broad source copy",
    "why": "Dependency layers rebuild whenever any source file changes, even if dependency manifests did not."
  }
}
```

## Error responses

Tool failures come back as a normal tool result with `"isError": true`, not as a JSON-RPC error object.

Unknown rule (`rule_id: "does-not-exist"`):

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "unknown rule \"does-not-exist\""
      }
    ],
    "isError": true
  }
}
```

Empty `lint_dockerfile` content:

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "content cannot be empty"
      }
    ],
    "isError": true
  }
}
```

## Schema portability

Tool schemas avoid nullable type arrays such as `["null","array"]`. Array properties (`paths`, `scanned_files`, `findings`, `rules`, `severities_emitted`) are declared as plain `"type": "array"` so clients that map MCP schemas onto single-type dialects can consume them.
