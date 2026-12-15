import { Link } from 'react-router-dom'
import { FiArrowLeft, FiExternalLink } from 'react-icons/fi'
import Navbar from '../components/Navbar'
import Footer from '../components/Footer'
import SEO from '../components/SEO'
import { MCPRUSH_LISTING_URL } from '../data/mcpLinks'

function Code({ children, label }) {
  return (
    <pre
      tabIndex={0}
      role="region"
      aria-label={label}
      className="bg-gray-900 text-gray-100 p-4 rounded-xl overflow-x-auto text-sm my-4"
    >
      <code>{children}</code>
    </pre>
  )
}

export default function McpDoc() {
  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar />
      <SEO
        title="LayerLint MCP — setup for AI agents"
        description="Configure LayerLint’s read-only MCP server (scan_path, lint_dockerfile, list_rules, explain_rule) in Cursor, Claude, and Codex."
        path="/docs/mcp"
      />

      <main id="main" className="pt-28 pb-20 px-6">
        <div className="max-w-3xl mx-auto">
          <Link to="/docs" className="inline-flex items-center gap-2 text-gray-500 hover:text-gray-900 mb-8">
            <FiArrowLeft aria-hidden="true" />
            <span>All docs</span>
          </Link>

          <article className="bg-white rounded-2xl border border-gray-200 p-8 md:p-10 shadow-sm">
            <p className="text-sm uppercase tracking-wider text-gray-500 mb-2">Integrations</p>
            <h1 className="text-4xl md:text-5xl font-serif text-gray-900 mb-4">LayerLint MCP</h1>
            <p className="text-lg text-gray-600 leading-relaxed mb-8">
              LayerLint exposes a <strong className="font-medium text-gray-900">read-only</strong>{' '}
              <a
                href="https://modelcontextprotocol.io"
                target="_blank"
                rel="noopener noreferrer"
                className="text-gray-900 underline"
              >
                Model Context Protocol
              </a>{' '}
              server over stdio. AI coding agents can scan Dockerfiles, lint content before it is saved, and look up
              rule metadata without shelling out manually.
            </p>

            <section className="mb-10">
              <h2 className="text-2xl font-serif font-bold text-gray-900 mb-3">Start the server</h2>
              <Code label="Start LayerLint MCP">layerlint mcp</Code>
              <p className="text-gray-600 text-sm">
                The process speaks newline-delimited JSON-RPC on stdin/stdout and logs to stderr.
              </p>
            </section>

            <section className="mb-10">
              <h2 className="text-2xl font-serif font-bold text-gray-900 mb-3">Tools</h2>
              <div className="overflow-x-auto">
                <table className="w-full text-sm border border-gray-200 rounded-lg overflow-hidden">
                  <thead className="bg-gray-50 text-left">
                    <tr>
                      <th className="px-4 py-3 font-semibold text-gray-900 border-b border-gray-200">Tool</th>
                      <th className="px-4 py-3 font-semibold text-gray-900 border-b border-gray-200">Purpose</th>
                    </tr>
                  </thead>
                  <tbody className="text-gray-700">
                    <tr className="border-b border-gray-100">
                      <td className="px-4 py-3 font-mono text-gray-900">scan_path</td>
                      <td className="px-4 py-3">Recursively discover and lint Dockerfiles at file or directory paths</td>
                    </tr>
                    <tr className="border-b border-gray-100">
                      <td className="px-4 py-3 font-mono text-gray-900">lint_dockerfile</td>
                      <td className="px-4 py-3">Lint raw Dockerfile content in memory</td>
                    </tr>
                    <tr className="border-b border-gray-100">
                      <td className="px-4 py-3 font-mono text-gray-900">list_rules</td>
                      <td className="px-4 py-3">List compact rule summaries (no code examples)</td>
                    </tr>
                    <tr>
                      <td className="px-4 py-3 font-mono text-gray-900">explain_rule</td>
                      <td className="px-4 py-3">Explain one rule by ID or slug, including bad/good Dockerfile examples</td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <p className="text-gray-600 text-sm mt-4">
                All tools are annotated with <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">readOnlyHint: true</code>
                . Optional <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">fail_on_severity</code> on scan tools:{' '}
                <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">low</code>,{' '}
                <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">medium</code>, or{' '}
                <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">high</code> (default{' '}
                <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">medium</code>).
              </p>
            </section>

            <section className="mb-10">
              <h2 className="text-2xl font-serif font-bold text-gray-900 mb-4">Client configuration</h2>

              <h3 className="text-lg font-semibold text-gray-900 mb-2">Cursor / Claude Desktop</h3>
              <Code label="MCP servers JSON">
                {`{"mcpServers":{"layerlint":{"command":"layerlint","args":["mcp"]}}}`}
              </Code>
              <p className="text-gray-600 text-sm mb-6">
                Use the absolute path to the <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">layerlint</code>{' '}
                binary if it is not on your PATH.
              </p>

              <h3 className="text-lg font-semibold text-gray-900 mb-2">Claude Code</h3>
              <Code label="Claude Code MCP add">claude mcp add layerlint -- layerlint mcp</Code>

              <h3 className="text-lg font-semibold text-gray-900 mb-2 mt-6">Codex</h3>
              <p className="text-gray-600 text-sm mb-2">Add to <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">~/.codex/config.toml</code>:</p>
              <Code label="Codex config.toml">
                {`[mcp_servers.layerlint]
command = "layerlint"
args = ["mcp"]`}
              </Code>
            </section>

            <section className="mb-10">
              <h2 className="text-2xl font-serif font-bold text-gray-900 mb-3">Docker</h2>
              <p className="text-gray-600 mb-3">Run the MCP server from a container (project mounted read-only at <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">/work</code>):</p>
              <Code label="Docker MCP">
                {`docker pull ghcr.io/vviveksharma/layerlint:3.0.0

docker run -i --rm \\
  -v "$PWD":/work:ro \\
  -w /work \\
  ghcr.io/vviveksharma/layerlint:3.0.0 \\
  mcp`}
              </Code>
              <p className="text-gray-600 text-sm">
                Configure the client to invoke <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">docker</code>{' '}
                with the appropriate <code className="text-xs bg-gray-100 px-1.5 py-0.5 rounded">run</code> arguments and image tag. See the{' '}
                <a
                  href="https://github.com/vviveksharma/layerLint#mcp"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="underline text-gray-900"
                >
                  README MCP section
                </a>{' '}
                for a full JSON example.
              </p>
            </section>

            <section className="mb-10">
              <h2 className="text-2xl font-serif font-bold text-gray-900 mb-3">Schemas and examples</h2>
              <p className="text-gray-600">
                Full request/response examples:{' '}
                <a
                  href="https://github.com/vviveksharma/layerLint/blob/main/mcp_tools.md"
                  target="_blank"
                  rel="noopener noreferrer"
                  className="underline text-gray-900 inline-flex items-center gap-1"
                >
                  mcp_tools.md on GitHub
                  <FiExternalLink size={14} aria-hidden="true" />
                </a>
              </p>
            </section>

            <section className="mb-6">
              <h2 className="text-2xl font-serif font-bold text-gray-900 mb-3">MCPRush</h2>
              <p className="text-gray-600">
                LayerLint is listed on{' '}
                <a href={MCPRUSH_LISTING_URL} target="_blank" rel="noopener noreferrer" className="underline text-gray-900">
                  MCPRush
                </a>{' '}
                for MCP discovery and setup.
              </p>
            </section>

            <p className="text-sm text-gray-500 pt-6 border-t border-gray-200">
              <Link to="/#mcp" className="underline hover:text-gray-900">
                Overview on the home page
              </Link>
              {' · '}
              <a
                href="https://github.com/vviveksharma/layerLint/blob/main/docs/mcp.md"
                target="_blank"
                rel="noopener noreferrer"
                className="underline hover:text-gray-900"
              >
                Plain-text markdown
              </a>{' '}
              (for tools and agents)
            </p>
          </article>
        </div>
      </main>

      <Footer />
    </div>
  )
}