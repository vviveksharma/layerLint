/**
 * Build-time prerender without React SSR.
 *
 * Why not vite-react-ssg: it requires react-router-dom v6 and Vite 6+,
 * while this site uses react-router-dom v7 + Vite 5.
 * Why not React SSR: react-router-dom v7 CJS/ESM interop fails under Vite SSR.
 *
 * This script injects crawlable HTML + SEO tags into per-route files, then the
 * SPA hydrates #root and removes #prerender on mount.
 */
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const __dirname = path.dirname(fileURLToPath(import.meta.url))
const root = path.resolve(__dirname, '..')
const dist = path.join(root, 'dist')

// Read the generated rule data directly: Node cannot import JSON from the
// browser-facing module without an import attribute, and the prerenderer only
// needs plain objects.
const SITE_URL = 'https://layerlint.in'
const rules = JSON.parse(
  fs.readFileSync(path.join(root, 'src', 'data', 'rules.generated.json'), 'utf8')
).map((m) => ({
  id: m.slug,
  ruleId: m.id,
  title: m.title,
  severity: m.default_severity,
  description: m.description,
  why: m.why,
  badExample: m.bad_example,
  goodExample: m.good_example,
  cli: `layerlint rules explain ${m.slug}`,
}))
const allRoutes = () => ['/', '/docs', '/docs/mcp', '/download', ...rules.map((r) => `/rules/${r.id}`)]

const DEFAULT_DESC =
  'Dockerfile linter for Docker layer cache issues. Find cache-breaking COPY/deps patterns before they slow CI.'

function escapeHtml(s) {
  return String(s)
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
}

function escapeAttr(s) {
  return escapeHtml(s).replaceAll('"', '&quot;')
}

function metaFor(route) {
  if (route === '/') {
    return {
      title: 'LayerLint — Docker layer cache linter',
      description: DEFAULT_DESC,
      path: '/',
    }
  }
  if (route === '/docs') {
    return {
      title: 'LayerLint Docs — Dockerfile linter rules',
      description:
        'Reference for LayerLint Dockerfile rules: layer cache anti-patterns, severity, examples, and CLI commands.',
      path: '/docs',
    }
  }
  if (route === '/docs/mcp') {
    return {
      title: 'LayerLint MCP — setup for AI agents',
      description:
        'Configure LayerLint’s read-only MCP server (scan_path, lint_dockerfile, list_rules, explain_rule) in Cursor, Claude, and Codex.',
      path: '/docs/mcp',
    }
  }
  if (route === '/download') {
    return {
      title: 'Download LayerLint',
      description:
        'Download the Dockerfile linter for Linux, macOS, and Windows. Install script and GitHub releases.',
      path: '/download',
    }
  }
  if (route === '/404') {
    return {
      title: 'Page not found | LayerLint',
      description: 'This LayerLint page does not exist.',
      path: '/404',
      noindex: true,
    }
  }
  if (route.startsWith('/rules/')) {
    const id = route.slice('/rules/'.length)
    const rule = rules.find((r) => r.id === id)
    if (rule) {
      return {
        title: `${rule.title} — Dockerfile linter rule | LayerLint`,
        description: rule.description,
        path: route,
        rule,
      }
    }
  }
  return { title: 'LayerLint', description: DEFAULT_DESC, path: route }
}

function headHtml(meta) {
  const url = `${SITE_URL}${meta.path === '/' ? '' : meta.path}`
  const jsonLd = {
    '@context': 'https://schema.org',
    '@type': 'SoftwareApplication',
    name: 'LayerLint',
    description: DEFAULT_DESC,
    applicationCategory: 'DeveloperApplication',
    operatingSystem: 'Linux, macOS, Windows',
    offers: { '@type': 'Offer', price: '0', priceCurrency: 'USD' },
    url: SITE_URL,
    downloadUrl: `${SITE_URL}/download`,
    license: 'https://github.com/vviveksharma/layerLint/blob/main/LICENSE',
    codeRepository: 'https://github.com/vviveksharma/layerLint',
  }

  const canonical = meta.noindex ? '' : `\n    <link rel="canonical" href="${url}" />`
  const jsonLdTag = meta.noindex ? '' : `\n    <script type="application/ld+json">${JSON.stringify(jsonLd)}</script>`
  const robots = meta.noindex ? '\n    <meta name="robots" content="noindex" />' : ''

  return `
    <title>${escapeHtml(meta.title)}</title>
    <meta name="description" content="${escapeAttr(meta.description)}" />${robots}${canonical}
    <meta property="og:type" content="website" />
    <meta property="og:title" content="${escapeAttr(meta.title)}" />
    <meta property="og:description" content="${escapeAttr(meta.description)}" />
    <meta property="og:url" content="${url}" />
    <meta property="og:site_name" content="LayerLint" />
    <meta name="twitter:card" content="summary" />
    <meta name="twitter:title" content="${escapeAttr(meta.title)}" />
    <meta name="twitter:description" content="${escapeAttr(meta.description)}" />${jsonLdTag}
  `
}

function bodyFor(meta) {
  if (meta.rule) {
    const r = meta.rule
    return `
<article>
  <p>${escapeHtml(r.severity)} · ${escapeHtml(r.ruleId)}</p>
  <h1>${escapeHtml(r.title)}</h1>
  <p>${escapeHtml(r.description)}</p>
  <h2>Why it breaks the cache</h2>
  <p>${escapeHtml(r.why)}</p>
  <h2>Bad Dockerfile</h2>
  <pre><code>${escapeHtml(r.badExample)}</code></pre>
  <h2>Good Dockerfile</h2>
  <pre><code>${escapeHtml(r.goodExample)}</code></pre>
  <h2>CLI</h2>
  <pre><code>${escapeHtml(r.cli)}</code></pre>
  <p><a href="/docs">All docs</a> · <a href="/download">Download</a></p>
</article>`
  }

  if (meta.path === '/docs') {
    return `
<article>
  <h1>LayerLint documentation</h1>
  <p>Dockerfile linter rules for Docker layer cache issues.</p>
  <ul>
    ${rules
      .map(
        (r) =>
          `<li><a href="/rules/${r.id}">${escapeHtml(r.title)}</a> (${escapeHtml(r.severity)}) — ${escapeHtml(r.description)}</li>`
      )
      .join('\n    ')}
  </ul>
  <p>Markdown: <a href="/docs/rules.md">rules.md</a>, <a href="/docs/ci-cd-integration.md">ci-cd-integration.md</a>, <a href="/docs/mcp">MCP setup</a></p>
</article>`
  }

  if (meta.path === '/docs/mcp') {
    return `
<article>
  <h1>LayerLint MCP</h1>
  <p>Read-only Model Context Protocol server over stdio: scan_path, lint_dockerfile, list_rules, explain_rule.</p>
  <pre><code>layerlint mcp</code></pre>
  <p><a href="/docs">All docs</a> · <a href="/download">Download</a> · <a href="https://mcprush.com/claim?s=layerlint-mcp">MCPRush</a></p>
</article>`
  }

  if (meta.path === '/download') {
    return `
<article>
  <h1>Download LayerLint</h1>
  <p>Install the Dockerfile linter for Linux, macOS, or Windows.</p>
  <pre><code>curl -sSL https://raw.githubusercontent.com/vviveksharma/layerLint/main/install.sh | sh</code></pre>
  <pre><code>go install github.com/vviveksharma/layerLint/cmd/layerlint@latest
layerlint scan .</code></pre>
  <p><a href="https://github.com/vviveksharma/layerLint/releases">GitHub releases</a></p>
  <h2>MCP</h2>
  <pre><code>layerlint mcp</code></pre>
  <p><a href="/docs/mcp">MCP setup guide</a></p>
</article>`
  }

  if (meta.path === '/404') {
    return `<article><h1>404</h1><p>That page does not exist.</p><p><a href="/">Home</a></p></article>`
  }

  return `
<article>
  <h1>LayerLint</h1>
  <p>${escapeHtml(DEFAULT_DESC)}</p>
  <pre><code>go install github.com/vviveksharma/layerLint/cmd/layerlint@latest
layerlint scan .</code></pre>
  <p><a href="/docs">Docs</a> · <a href="/download">Download</a> · <a href="/#mcp">MCP</a> · <a href="https://github.com/vviveksharma/layerLint">GitHub</a></p>
  <h2>MCP for AI agents</h2>
  <p>Read-only stdio server: scan_path, lint_dockerfile, list_rules, explain_rule. Command: layerlint mcp</p>
  <p><a href="/docs/mcp">MCP setup</a> · <a href="https://mcprush.com/claim?s=layerlint-mcp">MCPRush listing</a></p>
  <h2>Rules</h2>
  <ul>
    ${rules.map((r) => `<li><a href="/rules/${r.id}">${escapeHtml(r.title)}</a></li>`).join('\n    ')}
  </ul>
</article>`
}

function routeToFile(route) {
  if (route === '/') return path.join(dist, 'index.html')
  return path.join(dist, route.slice(1), 'index.html')
}

function applyPage(template, meta) {
  let html = template
  html = html.replace(/<title>[\s\S]*?<\/title>/, '')
  html = html.replace(/<meta name="description"[^>]*>/, '')
  html = html.replace('</head>', `${headHtml(meta)}\n  </head>`)
  const prerender = `<div id="prerender">${bodyFor(meta)}</div>`
  html = html.replace('<div id="root"></div>', `${prerender}<div id="root"></div>`)
  return html
}

function main() {
  const template = fs.readFileSync(path.join(dist, 'index.html'), 'utf8')
  const routes = [...allRoutes(), '/404']

  for (const url of routes) {
    const meta = metaFor(url)
    const page = applyPage(template, meta)
    const outFile = url === '/404' ? path.join(dist, '404.html') : routeToFile(url)
    fs.mkdirSync(path.dirname(outFile), { recursive: true })
    fs.writeFileSync(outFile, page)
    console.log('prerendered', url, '->', path.relative(dist, outFile))
  }

  fs.writeFileSync(
    path.join(dist, 'robots.txt'),
    `User-agent: *
Allow: /

User-agent: GPTBot
Allow: /

User-agent: ClaudeBot
Allow: /

User-agent: PerplexityBot
Allow: /

User-agent: Google-Extended
Allow: /

Sitemap: ${SITE_URL}/sitemap.xml
`
  )

  const urls = allRoutes()
    .map(
      (route) => `  <url>
    <loc>${SITE_URL}${route === '/' ? '' : route}</loc>
  </url>`
    )
    .join('\n')
  fs.writeFileSync(
    path.join(dist, 'sitemap.xml'),
    `<?xml version="1.0" encoding="UTF-8"?>
<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">
${urls}
</urlset>
`
  )

  fs.writeFileSync(
    path.join(dist, 'llms.txt'),
    `# LayerLint

> Dockerfile linter focused on Docker layer cache anti-patterns.

LayerLint is a Go CLI and GitHub Action that finds Dockerfile issues that break layer caching, hurt reproducibility, or weaken image security.

## Docs
- ${SITE_URL}/docs
- ${SITE_URL}/docs/rules.md
- ${SITE_URL}/docs/ci-cd-integration.md
- ${SITE_URL}/docs/report-generation.md
- ${SITE_URL}/docs/mcp.md
- ${SITE_URL}/docs/mcp (HTML setup guide)
- ${SITE_URL}/docs/schema/report.schema.json

## MCP (AI agents)
- Command: layerlint mcp (stdio, read-only tools)
- Tools: scan_path, lint_dockerfile, list_rules, explain_rule
- Config: {"mcpServers":{"layerlint":{"command":"layerlint","args":["mcp"]}}}
- ${SITE_URL}/#mcp
- ${SITE_URL}/docs/mcp
- ${SITE_URL}/docs/mcp.md
- https://github.com/vviveksharma/layerLint/blob/main/mcp_tools.md
- https://mcprush.com/claim?s=layerlint-mcp (MCPRush listing)

## Rules
${rules.map((r) => `- ${SITE_URL}/rules/${r.id} (${r.ruleId})`).join('\n')}

## Install
- ${SITE_URL}/download
- https://github.com/vviveksharma/layerLint
- go install github.com/vviveksharma/layerLint/cmd/layerlint@latest
`
  )

  const docsSrc = path.resolve(root, '..', 'docs')
  const docsOut = path.join(dist, 'docs')
  fs.mkdirSync(docsOut, { recursive: true })
  for (const name of fs.readdirSync(docsSrc)) {
    const src = path.join(docsSrc, name)
    if (fs.statSync(src).isFile()) {
      fs.copyFileSync(src, path.join(docsOut, name))
    }
  }
  const schemaSrc = path.join(docsSrc, 'schema')
  if (fs.existsSync(schemaSrc)) {
    const schemaOut = path.join(docsOut, 'schema')
    fs.mkdirSync(schemaOut, { recursive: true })
    for (const name of fs.readdirSync(schemaSrc)) {
      fs.copyFileSync(path.join(schemaSrc, name), path.join(schemaOut, name))
    }
  }

  fs.copyFileSync(path.join(dist, 'robots.txt'), path.join(root, 'public', 'robots.txt'))
  fs.copyFileSync(path.join(dist, 'llms.txt'), path.join(root, 'public', 'llms.txt'))

  console.log('prerender complete')
}

main()
