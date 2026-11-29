# LayerLint MCP tools

LayerLint exposes four read-only tools through a [Model Context Protocol](https://modelcontextprotocol.io) server over stdio.

The responses below were captured from a local build of this repository. They were produced by starting `/tmp/layerlint mcp` and sending the JSON-RPC requests shown here over stdio. The server reported version `v3.0.1`, which matches the checked-in release version.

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
| `scan_path` | Recursively discover and lint Dockerfiles on disk | `paths` (array), `fail_on_severity` (optional: low, medium, high) |
| `lint_dockerfile` | Lint raw Dockerfile content in memory, before writing it to disk | `content` (string), `fail_on_severity` (optional: low, medium, high) |
| `list_rules` | List compact rule summaries without code examples | none |
| `explain_rule` | Explain one rule, including its bad and good Dockerfile examples | `rule_id` (string) |

All four tools are annotated with `"readOnlyHint": true`. Every result includes:

- `structuredContent`: the typed object a client should use.
- `content[0].text`: the same payload serialized as a JSON string (for errors, the plain error text).

## Protocol handshake

The server accepts the standard MCP `initialize` request.

Request:

```json
{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "initialize",
  "params": {
    "protocolVersion": "2025-06-18",
    "capabilities": {},
    "clientInfo": {
      "name": "layerlint-docs",
      "version": "1.0"
    }
  }
}
```

Response:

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
      "version": "v3.0.1"
    }
  }
}
```

Send `notifications/initialized` after the handshake:

```json
{
  "jsonrpc": "2.0",
  "method": "notifications/initialized"
}
```

This notification has no response. Then call `tools/list` or `tools/call`.

## `tools/list`

Request:

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "method": "tools/list",
  "params": {}
}
```

Response:

<details>
<summary>Full tools/list response</summary>

```json
{
  "jsonrpc": "2.0",
  "id": 2,
  "result": {
    "ttlMs": 0,
    "cacheScope": "public",
    "tools": [
      {
        "annotations": {
          "idempotentHint": false,
          "readOnlyHint": true
        },
        "description": "Get one LayerLint rule by ID or slug, including its full metadata and non-empty bad_example and good_example Dockerfile snippets.",
        "inputSchema": {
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
        },
        "name": "explain_rule",
        "outputSchema": {
          "type": "object",
          "properties": {
            "id": {
              "type": "string"
            },
            "slug": {
              "type": "string"
            },
            "default_severity": {
              "type": "string"
            },
            "severities_emitted": {
              "type": "array",
              "items": {
                "type": "string"
              }
            },
            "title": {
              "type": "string"
            },
            "description": {
              "type": "string"
            },
            "why": {
              "type": "string"
            },
            "impact": {
              "type": "string"
            },
            "fix": {
              "type": "string"
            },
            "category": {
              "type": "string"
            },
            "bad_example": {
              "type": "string"
            },
            "good_example": {
              "type": "string"
            },
            "needs_filesystem_context": {
              "type": "boolean"
            }
          },
          "required": [
            "id",
            "slug",
            "default_severity",
            "severities_emitted",
            "title",
            "description",
            "why",
            "impact",
            "fix",
            "category",
            "bad_example",
            "good_example",
            "needs_filesystem_context"
          ],
          "additionalProperties": false
        }
      },
      {
        "annotations": {
          "idempotentHint": false,
          "readOnlyHint": true
        },
        "description": "Lint raw Dockerfile content directly in memory before saving or committing. passed is true when no finding meets fail_on_severity (default medium).",
        "inputSchema": {
          "type": "object",
          "properties": {
            "content": {
              "type": "string",
              "description": "Raw Dockerfile content to validate before writing to disk"
            },
            "fail_on_severity": {
              "type": "string",
              "description": "Minimum severity that fails the scan: low, medium, or high (default medium)"
            }
          },
          "required": [
            "content"
          ],
          "additionalProperties": false
        },
        "name": "lint_dockerfile",
        "outputSchema": {
          "type": "object",
          "properties": {
            "scanned_files": {
              "type": "array",
              "items": {
                "type": "string"
              }
            },
            "errors": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "file": {
                    "type": "string"
                  },
                  "error": {
                    "type": "string"
                  }
                },
                "required": [
                  "file",
                  "error"
                ],
                "additionalProperties": false
              }
            },
            "finding_count": {
              "type": "integer"
            },
            "passed": {
              "type": "boolean"
            },
            "threshold": {
              "type": "string"
            },
            "findings": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "rule_id": {
                    "type": "string"
                  },
                  "severity": {
                    "type": "string"
                  },
                  "file": {
                    "type": "string"
                  },
                  "line": {
                    "type": "integer"
                  },
                  "title": {
                    "type": "string"
                  },
                  "message": {
                    "type": "string"
                  },
                  "suggestion": {
                    "type": "string"
                  }
                },
                "required": [
                  "rule_id",
                  "severity",
                  "file",
                  "line",
                  "title",
                  "message",
                  "suggestion"
                ],
                "additionalProperties": false
              }
            }
          },
          "required": [
            "scanned_files",
            "errors",
            "finding_count",
            "passed",
            "threshold",
            "findings"
          ],
          "additionalProperties": false
        }
      },
      {
        "annotations": {
          "idempotentHint": false,
          "readOnlyHint": true
        },
        "description": "List all built-in LayerLint rules with compact summaries: ID, slug, severities, title, description, why, impact, fix, and category. Code examples are omitted.",
        "inputSchema": {
          "type": "object",
          "additionalProperties": false
        },
        "name": "list_rules",
        "outputSchema": {
          "type": "object",
          "properties": {
            "rules": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "id": {
                    "type": "string"
                  },
                  "slug": {
                    "type": "string"
                  },
                  "default_severity": {
                    "type": "string"
                  },
                  "severities_emitted": {
                    "type": "array",
                    "items": {
                      "type": "string"
                    }
                  },
                  "title": {
                    "type": "string"
                  },
                  "description": {
                    "type": "string"
                  },
                  "why": {
                    "type": "string"
                  },
                  "impact": {
                    "type": "string"
                  },
                  "fix": {
                    "type": "string"
                  },
                  "category": {
                    "type": "string"
                  },
                  "needs_filesystem_context": {
                    "type": "boolean"
                  }
                },
                "required": [
                  "id",
                  "slug",
                  "default_severity",
                  "severities_emitted",
                  "title",
                  "description",
                  "why",
                  "impact",
                  "fix",
                  "category",
                  "needs_filesystem_context"
                ],
                "additionalProperties": false
              }
            }
          },
          "required": [
            "rules"
          ],
          "additionalProperties": false
        }
      },
      {
        "annotations": {
          "idempotentHint": false,
          "readOnlyHint": true
        },
        "description": "Recursively discover and lint Dockerfiles at the given file or directory paths for Docker layer caching anti-patterns. Unparsable files are reported in errors while the rest are still scanned. passed is true when no finding meets fail_on_severity (default medium).",
        "inputSchema": {
          "type": "object",
          "properties": {
            "paths": {
              "type": "array",
              "items": {
                "type": "string"
              },
              "description": "Files or directories to scan recursively for Dockerfiles"
            },
            "fail_on_severity": {
              "type": "string",
              "description": "Minimum severity that fails the scan: low, medium, or high (default medium)"
            }
          },
          "required": [
            "paths"
          ],
          "additionalProperties": false
        },
        "name": "scan_path",
        "outputSchema": {
          "type": "object",
          "properties": {
            "scanned_files": {
              "type": "array",
              "items": {
                "type": "string"
              }
            },
            "errors": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "file": {
                    "type": "string"
                  },
                  "error": {
                    "type": "string"
                  }
                },
                "required": [
                  "file",
                  "error"
                ],
                "additionalProperties": false
              }
            },
            "finding_count": {
              "type": "integer"
            },
            "passed": {
              "type": "boolean"
            },
            "threshold": {
              "type": "string"
            },
            "findings": {
              "type": "array",
              "items": {
                "type": "object",
                "properties": {
                  "rule_id": {
                    "type": "string"
                  },
                  "severity": {
                    "type": "string"
                  },
                  "file": {
                    "type": "string"
                  },
                  "line": {
                    "type": "integer"
                  },
                  "title": {
                    "type": "string"
                  },
                  "message": {
                    "type": "string"
                  },
                  "suggestion": {
                    "type": "string"
                  }
                },
                "required": [
                  "rule_id",
                  "severity",
                  "file",
                  "line",
                  "title",
                  "message",
                  "suggestion"
                ],
                "additionalProperties": false
              }
            }
          },
          "required": [
            "scanned_files",
            "errors",
            "finding_count",
            "passed",
            "threshold",
            "findings"
          ],
          "additionalProperties": false
        }
      }
    ]
  }
}
```

</details>

Input schemas for each tool are repeated in the sections below.

## 1. `scan_path`

Recursively finds `Dockerfile`, `Dockerfile.*`, and `*.dockerfile` files under each path, skipping `.git`, `node_modules`, and `vendor`. The path may be a file or a directory. If a file cannot be parsed, it is reported in `errors` and scanning continues with the remaining files.

`fail_on_severity` defaults to `medium`. `passed` is `true` when no finding meets that threshold, and the effective threshold is returned in `threshold`.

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
    },
    "fail_on_severity": {
      "type": "string",
      "description": "Minimum severity that fails the scan: low, medium, or high (default medium)"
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
  "jsonrpc": "2.0",
  "id": 6,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"errors\":[],\"finding_count\":4,\"findings\":[{\"file\":\"testFiles/broad-copy-before-deps-failure\",\"line\":5,\"message\":\"This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.\",\"rule_id\":\"dockerfile/broad-copy-before-deps\",\"severity\":\"high\",\"suggestion\":\"Copy dependency manifests first, install dependencies, then copy the rest of the source.\",\"title\":\"Dependency install runs after broad source copy\"},{\"file\":\"testFiles/broad-copy-before-deps-failure\",\"line\":1,\"message\":\"This Dockerfile has no adjacent .dockerignore, so unnecessary files may be sent in the build context.\",\"rule_id\":\"dockerfile/missing-dockerignore\",\"severity\":\"medium\",\"suggestion\":\"Add a .dockerignore file to exclude files like .git, node_modules, build output, logs, and secrets.\",\"title\":\".dockerignore file is missing\"},{\"file\":\"testFiles/broad-copy-before-deps-failure\",\"line\":5,\"message\":\"This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.\",\"rule_id\":\"dockerfile/build-without-cache-mount\",\"severity\":\"low\",\"suggestion\":\"Add a BuildKit cache mount for compiler or package-manager cache directories.\",\"title\":\"Build or dependency step does not use a cache mount\"},{\"file\":\"testFiles/broad-copy-before-deps-failure\",\"line\":6,\"message\":\"This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.\",\"rule_id\":\"dockerfile/build-without-cache-mount\",\"severity\":\"low\",\"suggestion\":\"Add a BuildKit cache mount for compiler or package-manager cache directories.\",\"title\":\"Build or dependency step does not use a cache mount\"}],\"passed\":false,\"scanned_files\":[\"testFiles/broad-copy-before-deps-failure\"],\"threshold\":\"medium\"}"
      }
    ],
    "structuredContent": {
      "errors": [],
      "finding_count": 4,
      "findings": [
        {
          "file": "testFiles/broad-copy-before-deps-failure",
          "line": 5,
          "message": "This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.",
          "rule_id": "dockerfile/broad-copy-before-deps",
          "severity": "high",
          "suggestion": "Copy dependency manifests first, install dependencies, then copy the rest of the source.",
          "title": "Dependency install runs after broad source copy"
        },
        {
          "file": "testFiles/broad-copy-before-deps-failure",
          "line": 1,
          "message": "This Dockerfile has no adjacent .dockerignore, so unnecessary files may be sent in the build context.",
          "rule_id": "dockerfile/missing-dockerignore",
          "severity": "medium",
          "suggestion": "Add a .dockerignore file to exclude files like .git, node_modules, build output, logs, and secrets.",
          "title": ".dockerignore file is missing"
        },
        {
          "file": "testFiles/broad-copy-before-deps-failure",
          "line": 5,
          "message": "This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.",
          "rule_id": "dockerfile/build-without-cache-mount",
          "severity": "low",
          "suggestion": "Add a BuildKit cache mount for compiler or package-manager cache directories.",
          "title": "Build or dependency step does not use a cache mount"
        },
        {
          "file": "testFiles/broad-copy-before-deps-failure",
          "line": 6,
          "message": "This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.",
          "rule_id": "dockerfile/build-without-cache-mount",
          "severity": "low",
          "suggestion": "Add a BuildKit cache mount for compiler or package-manager cache directories.",
          "title": "Build or dependency step does not use a cache mount"
        }
      ],
      "passed": false,
      "scanned_files": [
        "testFiles/broad-copy-before-deps-failure"
      ],
      "threshold": "medium"
    }
  }
}
```

Notes:

- `scanned_files` lists the files that were linted.
- `errors` lists files that could not be parsed as `{file, error}` objects; successfully scanned files still appear in `scanned_files` and `findings`.
- `passed` is `true` when no finding meets `threshold`.
- Relative paths are resolved against the server process's working directory; prefer absolute paths in client configs.

## 2. `lint_dockerfile`

Lints Dockerfile content held in memory. It does not create a temporary file. Filesystem-dependent rules (currently `missing-dockerignore`, which needs an adjacent `.dockerignore`) are skipped, and every finding is attributed to `"Dockerfile"`. `fail_on_severity` defaults to `medium`; `passed` and `threshold` follow the same rules as `scan_path`.

Input schema:

```json
{
  "type": "object",
  "properties": {
    "content": {
      "type": "string",
      "description": "Raw Dockerfile content to validate before writing to disk"
    },
    "fail_on_severity": {
      "type": "string",
      "description": "Minimum severity that fails the scan: low, medium, or high (default medium)"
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
      "content": "FROM golang:latest\nCOPY . .\nRUN go mod download\n"
    }
  }
}
```

Response:

```json
{
  "jsonrpc": "2.0",
  "id": 5,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"errors\":[],\"finding_count\":3,\"findings\":[{\"file\":\"Dockerfile\",\"line\":3,\"message\":\"This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.\",\"rule_id\":\"dockerfile/broad-copy-before-deps\",\"severity\":\"high\",\"suggestion\":\"Copy dependency manifests first, install dependencies, then copy the rest of the source.\",\"title\":\"Dependency install runs after broad source copy\"},{\"file\":\"Dockerfile\",\"line\":3,\"message\":\"This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.\",\"rule_id\":\"dockerfile/build-without-cache-mount\",\"severity\":\"low\",\"suggestion\":\"Add a BuildKit cache mount for compiler or package-manager cache directories.\",\"title\":\"Build or dependency step does not use a cache mount\"},{\"file\":\"Dockerfile\",\"line\":1,\"message\":\"Base image 'golang:latest' uses ':latest' or no tag (implicit :latest), so builds are not reproducible — the exact image contents can change when the upstream image is updated.\",\"rule_id\":\"dockerfile/unpinned-base-image-tag\",\"severity\":\"medium\",\"suggestion\":\"Pin to a specific version tag (e.g., 'golang:1.23.0') for fully reproducible builds, or use a rolling tag like 'golang:latest' or 'golang:bookworm' if you prefer automatic security updates. For maximum supply-chain security, use a digest pin (e.g., 'node@sha256:...').\",\"title\":\"Unpinned base image tag detected\"}],\"passed\":false,\"scanned_files\":[\"Dockerfile\"],\"threshold\":\"medium\"}"
      }
    ],
    "structuredContent": {
      "errors": [],
      "finding_count": 3,
      "findings": [
        {
          "file": "Dockerfile",
          "line": 3,
          "message": "This dependency step runs after a broad COPY/ADD, so source changes can invalidate the dependency cache.",
          "rule_id": "dockerfile/broad-copy-before-deps",
          "severity": "high",
          "suggestion": "Copy dependency manifests first, install dependencies, then copy the rest of the source.",
          "title": "Dependency install runs after broad source copy"
        },
        {
          "file": "Dockerfile",
          "line": 3,
          "message": "This RUN step could reuse BuildKit cache, but no --mount=type=cache is configured.",
          "rule_id": "dockerfile/build-without-cache-mount",
          "severity": "low",
          "suggestion": "Add a BuildKit cache mount for compiler or package-manager cache directories.",
          "title": "Build or dependency step does not use a cache mount"
        },
        {
          "file": "Dockerfile",
          "line": 1,
          "message": "Base image 'golang:latest' uses ':latest' or no tag (implicit :latest), so builds are not reproducible — the exact image contents can change when the upstream image is updated.",
          "rule_id": "dockerfile/unpinned-base-image-tag",
          "severity": "medium",
          "suggestion": "Pin to a specific version tag (e.g., 'golang:1.23.0') for fully reproducible builds, or use a rolling tag like 'golang:latest' or 'golang:bookworm' if you prefer automatic security updates. For maximum supply-chain security, use a digest pin (e.g., 'node@sha256:...').",
          "title": "Unpinned base image tag detected"
        }
      ],
      "passed": false,
      "scanned_files": [
        "Dockerfile"
      ],
      "threshold": "medium"
    }
  }
}
```

Note that `missing-dockerignore` is absent even though this content would trigger it on disk, because there is no filesystem context.

## 3. `list_rules`

Returns all 13 built-in rules as compact summaries without their code examples. The excerpt below shows the first two entries of `structuredContent.rules`; the real response contains all 13, and `content[0].text` carries the same objects as a JSON string.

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

`list_rules` never includes `bad_example` or `good_example`. Use `explain_rule` when you need the examples.

## 4. `explain_rule`

Returns one rule's full metadata, including `bad_example` and `good_example`. The argument accepts the full ID (`dockerfile/<slug>`) or just the slug.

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
  "jsonrpc": "2.0",
  "id": 4,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"bad_example\":\"FROM node:18\\nCOPY . .\\nRUN npm ci\",\"category\":\"Layer Caching\",\"default_severity\":\"high\",\"description\":\"Copying the full source tree before installing dependencies invalidates the dependency cache on every code change.\",\"fix\":\"Copy only dependency manifests first, install dependencies, then copy the rest of the source.\",\"good_example\":\"FROM node:18\\nCOPY package.json package-lock.json ./\\nRUN npm ci\\nCOPY . .\",\"id\":\"dockerfile/broad-copy-before-deps\",\"impact\":\"Every code change re-runs dependency installation, so CI feedback takes longer.\",\"needs_filesystem_context\":false,\"severities_emitted\":[\"high\"],\"slug\":\"broad-copy-before-deps\",\"title\":\"Dependency install runs after broad source copy\",\"why\":\"Dependency layers rebuild whenever any source file changes, even if dependency manifests did not.\"}"
      }
    ],
    "structuredContent": {
      "bad_example": "FROM node:18\nCOPY . .\nRUN npm ci",
      "category": "Layer Caching",
      "default_severity": "high",
      "description": "Copying the full source tree before installing dependencies invalidates the dependency cache on every code change.",
      "fix": "Copy only dependency manifests first, install dependencies, then copy the rest of the source.",
      "good_example": "FROM node:18\nCOPY package.json package-lock.json ./\nRUN npm ci\nCOPY . .",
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
}
```

## Error responses

Tool failures come back as a normal tool result with `"isError": true`, not as a JSON-RPC error object.

Unknown rule (`rule_id: "does-not-exist"`):

```json
{
  "jsonrpc": "2.0",
  "id": 7,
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
  "id": 8,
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
