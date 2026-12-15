import React, { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { FiSearch, FiAlertCircle, FiAlertTriangle, FiInfo, FiMenu, FiX, FiGithub } from 'react-icons/fi'
import Footer from '../components/Footer'
import SEO from '../components/SEO'
import { rules } from '../data/rules'
import { MCPRUSH_LISTING_URL } from '../data/mcpLinks'

const getSeverityColor = (severity) => {
  switch (severity) {
    case 'high':
      return 'bg-red-100 text-red-800 border-red-200'
    case 'medium':
      return 'bg-orange-100 text-orange-800 border-orange-200'
    case 'low':
      return 'bg-blue-100 text-blue-800 border-blue-200'
    default:
      return 'bg-gray-100 text-gray-800 border-gray-200'
  }
}

const getSeverityIcon = (severity) => {
  switch (severity) {
    case 'high':
      return <FiAlertCircle className="inline" />
    case 'medium':
      return <FiAlertTriangle className="inline" />
    default:
      return <FiInfo className="inline" />
  }
}

function Docs() {
  const navigate = useNavigate()
  const [searchQuery, setSearchQuery] = useState('')
  const [sidebarOpen, setSidebarOpen] = useState(false)
  const selectedRule = rules[0]

  const filteredRules = rules.filter(
    (rule) =>
      rule.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
      rule.category.toLowerCase().includes(searchQuery.toLowerCase())
  )

  return (
    <div className="min-h-screen bg-gray-50">
      <SEO
        title="LayerLint Docs — Dockerfile linter rules"
        description="Reference for LayerLint Dockerfile rules: layer cache anti-patterns, severity, examples, and CLI commands."
        path="/docs"
      />
      <nav aria-label="Documentation" className="bg-white border-b border-gray-200 sticky top-0 z-40 backdrop-blur-sm bg-white/95">
        <div className="max-w-screen-2xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16 gap-4">
            <div className="flex items-center gap-4 min-w-0">
              <button
                onClick={() => setSidebarOpen(!sidebarOpen)}
                aria-label={sidebarOpen ? 'Close rule navigation' : 'Open rule navigation'}
                aria-expanded={sidebarOpen}
                aria-controls="rule-navigation"
                className="lg:hidden p-2 rounded-lg hover:bg-gray-100 transition-colors"
              >
                {sidebarOpen ? <FiX size={24} /> : <FiMenu size={24} />}
              </button>
              <Link to="/" className="flex items-center gap-2 text-xl sm:text-2xl font-serif font-bold text-gray-900 hover:text-blue-600 transition-colors shrink-0">
                <img src="/favicon.svg" alt="LayerLint" className="w-8 h-8" />
                LayerLint
              </Link>
              <span className="text-sm text-gray-500 hidden sm:block">/ Documentation</span>
            </div>
            <div className="flex items-center gap-2 sm:gap-4 shrink-0">
              <Link to="/" aria-label="Back to Home" className="p-2 text-sm text-gray-600 hover:text-gray-900 transition-colors whitespace-nowrap">
                &larr;<span className="hidden sm:inline"> Back to Home</span>
              </Link>
              <a
                href="https://github.com/vviveksharma/layerLint"
                target="_blank"
                rel="noopener noreferrer"
                aria-label="LayerLint on GitHub"
                className="p-2 rounded-lg hover:bg-gray-100 transition-colors"
              >
                <FiGithub size={20} />
              </a>
            </div>
          </div>
        </div>
      </nav>

      <div className="bg-white border-b border-gray-200 px-4 py-3 text-sm text-gray-600 max-w-screen-2xl mx-auto">
        <span className="font-medium text-gray-900">Integrations:</span>{' '}
        <Link to="/docs/mcp" className="underline hover:text-gray-900">
          MCP for AI agents
        </Link>
        {' · '}
        <Link to="/#mcp" className="underline hover:text-gray-900">
          Setup on home
        </Link>
        {' · '}
        <a
          href="https://github.com/vviveksharma/layerLint/blob/main/mcp_tools.md"
          target="_blank"
          rel="noopener noreferrer"
          className="underline hover:text-gray-900"
        >
          Tool schemas (GitHub)
        </a>
        {' · '}
        <a
          href={MCPRUSH_LISTING_URL}
          target="_blank"
          rel="noopener noreferrer"
          className="underline hover:text-gray-900"
        >
          MCPRush listing
        </a>
      </div>

      <div className="max-w-screen-2xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        <div className="flex gap-8">
          <aside
            id="rule-navigation"
            className={`${sidebarOpen ? 'block' : 'hidden'} lg:block fixed lg:sticky top-20 left-0 w-80 max-w-[calc(100vw-2rem)] h-[calc(100vh-5rem)] bg-white rounded-lg border border-gray-200 p-6 overflow-y-auto z-30 lg:z-0`}
          >
            <div className="mb-6">
              <label htmlFor="rule-search" className="sr-only">
                Search rules
              </label>
              <div className="relative">
                <FiSearch aria-hidden="true" className="absolute left-3 top-1/2 -translate-y-1/2 text-gray-400" />
                <input
                  id="rule-search"
                  type="text"
                  placeholder="Search rules..."
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  className="w-full pl-10 pr-4 py-2 border border-gray-200 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500"
                />
              </div>
            </div>

            <div className="space-y-1">
              <div className="text-xs font-semibold text-gray-500 uppercase tracking-wider mb-3">
                All Rules ({filteredRules.length})
              </div>
              {filteredRules.map((rule) => (
                <Link
                  key={rule.id}
                  to={`/rules/${rule.id}`}
                  onClick={() => setSidebarOpen(false)}
                  className="block w-full text-left px-3 py-2.5 rounded-lg transition-all text-gray-700 hover:bg-gray-50"
                >
                  <div className="flex items-center justify-between gap-2">
                    <span className="text-sm line-clamp-2">{rule.title}</span>
                    <span className={`text-xs px-1.5 py-0.5 rounded border ${getSeverityColor(rule.severity)} whitespace-nowrap`}>
                      {rule.severity}
                    </span>
                  </div>
                </Link>
              ))}
            </div>

            <div className="mt-8 pt-6 border-t border-gray-200">
              <div className="text-xs text-gray-500 space-y-2">
                <div className="flex items-center gap-2">
                  <span className="w-3 h-3 rounded-full bg-red-500" />
                  <span>High Severity ({rules.filter((r) => r.severity === 'high').length})</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="w-3 h-3 rounded-full bg-orange-500" />
                  <span>Medium Severity ({rules.filter((r) => r.severity === 'medium').length})</span>
                </div>
                <div className="flex items-center gap-2">
                  <span className="w-3 h-3 rounded-full bg-blue-500" />
                  <span>Low Severity ({rules.filter((r) => r.severity === 'low').length})</span>
                </div>
              </div>
            </div>
          </aside>

          <main id="main" className="flex-1 min-w-0 max-w-4xl">
            <article className="bg-white rounded-lg border border-gray-200 p-8 lg:p-12">
              <div className="mb-6">
                <div className="flex items-center gap-3 mb-4 flex-wrap">
                  <span className={`px-3 py-1 rounded-full border text-sm font-medium ${getSeverityColor(selectedRule.severity)}`}>
                    {getSeverityIcon(selectedRule.severity)} {selectedRule.severity.toUpperCase()} SEVERITY
                  </span>
                  <span className="px-3 py-1 rounded-full bg-gray-100 text-gray-700 text-sm font-medium">
                    {selectedRule.category}
                  </span>
                </div>
                <h1 className="text-4xl font-serif font-bold text-gray-900 mb-4">{selectedRule.title}</h1>
                <p className="text-xl text-gray-600 leading-relaxed">{selectedRule.description}</p>
              </div>

              <div className="space-y-8">
                <div>
                  <h2 className="text-2xl font-serif font-bold text-gray-900 mb-3 flex items-center gap-2">
                    <FiAlertCircle aria-hidden="true" className="text-red-500" />
                    Why This Matters
                  </h2>
                  <p className="text-gray-700 leading-relaxed">{selectedRule.why}</p>
                </div>

                <div className="bg-amber-50 border border-amber-200 rounded-lg p-6">
                  <h3 className="text-lg font-semibold text-amber-900 mb-2 flex items-center gap-2">
                    <FiAlertTriangle aria-hidden="true" />
                    Impact
                  </h3>
                  <p className="text-amber-800">{selectedRule.impact}</p>
                </div>

                <div>
                  <h2 className="text-2xl font-serif font-bold text-gray-900 mb-4">Code Examples</h2>

                  <div className="grid md:grid-cols-2 gap-6">
                    <div className="min-w-0">
                      <div className="flex items-center gap-2 mb-3">
                        <span className="text-sm font-semibold text-red-800">&times; Bad Practice</span>
                      </div>
                      <pre tabIndex={0} role="region" aria-label="Bad Dockerfile example" className="bg-red-50 border border-red-200 rounded-lg p-4 overflow-x-auto max-w-full text-sm">
                        <code className="language-dockerfile text-red-900 font-mono">{selectedRule.badExample}</code>
                      </pre>
                    </div>

                    <div className="min-w-0">
                      <div className="flex items-center gap-2 mb-3">
                        <span className="text-sm font-semibold text-green-800">&#10003; Good Practice</span>
                      </div>
                      <pre tabIndex={0} role="region" aria-label="Good Dockerfile example" className="bg-green-50 border border-green-200 rounded-lg p-4 overflow-x-auto max-w-full text-sm">
                        <code className="language-dockerfile text-green-900 font-mono">{selectedRule.goodExample}</code>
                      </pre>
                    </div>
                  </div>
                </div>

                <div className="bg-blue-50 border border-blue-200 rounded-lg p-6">
                  <h3 className="text-lg font-semibold text-blue-900 mb-2 flex items-center gap-2">
                    <FiInfo aria-hidden="true" />
                    How to Fix
                  </h3>
                  <p className="text-blue-800 leading-relaxed">{selectedRule.fix}</p>
                </div>
              </div>
            </article>

            <div className="flex items-center justify-between mt-8 gap-4">
              <Link to={`/rules/${rules[0].id}`} className="px-4 py-2 text-sm text-gray-600 hover:text-gray-900">
                Browse every rule
              </Link>
              <button
                type="button"
                onClick={() => navigate('/download')}
                className="px-4 py-2 bg-white border border-gray-200 rounded-lg text-sm font-medium text-gray-900 hover:bg-gray-50"
              >
                Install LayerLint
              </button>
            </div>
          </main>
        </div>
      </div>

      <Footer />
    </div>
  )
}

export default Docs
