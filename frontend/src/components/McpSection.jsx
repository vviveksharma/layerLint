import React, { useState } from 'react'
import { motion } from 'framer-motion'
import { FiCpu, FiCopy, FiCheck, FiExternalLink } from 'react-icons/fi'
import { MCPRUSH_LISTING_URL } from '../data/mcpLinks'

const MCP_CONFIG = `{"mcpServers":{"layerlint":{"command":"layerlint","args":["mcp"]}}}`

const tools = [
  {
    name: 'scan_path',
    description:
      'Recursively discover and lint Dockerfiles at file or directory paths.',
  },
  {
    name: 'lint_dockerfile',
    description: 'Lint raw Dockerfile content in memory before saving or committing.',
  },
  {
    name: 'list_rules',
    description: 'List all built-in rules with compact summaries (no code examples).',
  },
  {
    name: 'explain_rule',
    description: 'Explain one rule by ID or slug, including bad and good Dockerfile examples.',
  },
]

const McpSection = () => {
  const [copied, setCopied] = useState(false)

  const copyConfig = () => {
    navigator.clipboard.writeText(MCP_CONFIG)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <section id="mcp" className="py-32 px-6 bg-white">
      <div className="max-w-6xl mx-auto">
        <motion.div
          initial={{ opacity: 0, y: 20 }}
          whileInView={{ opacity: 1, y: 0 }}
          transition={{ duration: 0.6 }}
          viewport={{ once: true }}
          className="text-center mb-16"
        >
          <span className="text-sm font-medium text-gray-500 uppercase tracking-wider">MCP</span>
          <h2 className="text-5xl md:text-6xl font-serif text-gray-900 mt-4 mb-6">
            Connect LayerLint to AI coding agents
          </h2>
          <p className="text-xl text-gray-600 max-w-3xl mx-auto">
            LayerLint ships a read-only Model Context Protocol server over stdio. Point
            Cursor, Claude Code, Codex, or VS Code at{' '}
            <code className="text-base bg-gray-100 px-2 py-0.5 rounded">layerlint mcp</code>{' '}
            and lint Dockerfiles without leaving the agent.
          </p>
        </motion.div>

        <div className="grid lg:grid-cols-2 gap-10 items-start">
          <motion.div
            initial={{ opacity: 0, y: 20 }}
            whileInView={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, delay: 0.1 }}
            viewport={{ once: true }}
          >
            <h3 className="text-lg font-semibold text-gray-900 mb-4 flex items-center gap-2">
              <FiCpu aria-hidden="true" className="text-gray-600" />
              Read-only tools
            </h3>
            <ul className="space-y-4">
              {tools.map((tool) => (
                <li
                  key={tool.name}
                  className="bg-gray-50 border border-gray-200 rounded-xl p-4"
                >
                  <code className="text-sm font-mono text-gray-900">{tool.name}</code>
                  <p className="text-sm text-gray-600 mt-2">{tool.description}</p>
                </li>
              ))}
            </ul>
            <p className="text-sm text-gray-500 mt-6">
              Full JSON schemas and example responses:{' '}
              <a
                href="https://github.com/vviveksharma/layerLint/blob/main/mcp_tools.md"
                target="_blank"
                rel="noopener noreferrer"
                className="text-gray-900 underline inline-flex items-center gap-1"
              >
                mcp_tools.md on GitHub
                <FiExternalLink size={14} aria-hidden="true" />
              </a>
            </p>
          </motion.div>

          <motion.div
            initial={{ opacity: 0, y: 20 }}
            whileInView={{ opacity: 1, y: 0 }}
            transition={{ duration: 0.5, delay: 0.15 }}
            viewport={{ once: true }}
            className="bg-gray-50 border border-gray-200 rounded-2xl overflow-hidden"
          >
            <div className="px-6 py-4 border-b border-gray-200 bg-white flex items-center justify-between">
              <div>
                <p className="text-sm font-medium text-gray-900">Cursor / Claude Desktop</p>
                <p className="text-xs text-gray-500 mt-0.5">Add to your MCP client config</p>
              </div>
              <button
                type="button"
                onClick={copyConfig}
                aria-label="Copy MCP config"
                className="p-2 rounded-lg bg-gray-100 hover:bg-gray-200 transition-colors"
              >
                {copied ? (
                  <FiCheck aria-hidden="true" className="text-gray-900" size={18} />
                ) : (
                  <FiCopy aria-hidden="true" className="text-gray-600" size={18} />
                )}
              </button>
            </div>
            <pre
              tabIndex={0}
              role="region"
              aria-label="MCP client configuration JSON"
              className="p-6 text-sm font-mono text-gray-800 overflow-x-auto"
            >
              <code>{MCP_CONFIG}</code>
            </pre>
            <div className="px-6 py-4 border-t border-gray-200 bg-white space-y-2 text-sm text-gray-600">
              <p>
                <span className="font-medium text-gray-900">Claude Code:</span>{' '}
                <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">
                  claude mcp add layerlint -- layerlint mcp
                </code>
              </p>
              <p>
                <a href="/docs/mcp" className="text-gray-900 underline">
                  MCP setup guide
                </a>{' '}
                (Codex, Docker, and more)
              </p>
              <p>
                <span className="font-medium text-gray-900">MCPRush:</span>{' '}
                <a
                  href={MCPRUSH_LISTING_URL}
                  target="_blank"
                  rel="noopener noreferrer"
                  className="text-gray-900 underline inline-flex items-center gap-1"
                >
                  Find LayerLint on MCPRush
                  <FiExternalLink size={14} aria-hidden="true" />
                </a>
              </p>
            </div>
          </motion.div>
        </div>
      </div>
    </section>
  )
}

export default McpSection