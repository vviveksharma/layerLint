import fs from 'fs'
import path from 'path'
import { fileURLToPath } from 'url'

const docsRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..', '..', 'docs')

/** Browser-friendly HTML routes for repo markdown paths (raw .md still served for other clients). */
const HTML_DOC_ROUTES = {
  'mcp.md': '/docs/mcp',
}

function prefersHtml(req) {
  const accept = req.headers.accept ?? ''
  return accept.includes('text/html')
}

const CONTENT_TYPES = {
  '.md': 'text/markdown; charset=utf-8',
  '.json': 'application/json; charset=utf-8',
}

function contentType(filePath) {
  return CONTENT_TYPES[path.extname(filePath).toLowerCase()] ?? 'application/octet-stream'
}

function serveDocsMiddleware(req, res, next) {
  const url = req.url?.split('?')[0] ?? ''
  if (!url.startsWith('/docs/')) {
    next()
    return
  }

  const rel = decodeURIComponent(url.slice('/docs/'.length))
  if (!rel || rel.includes('..') || path.isAbsolute(rel)) {
    next()
    return
  }

  const filePath = path.resolve(docsRoot, rel)
  if (!filePath.startsWith(docsRoot + path.sep) && filePath !== docsRoot) {
    next()
    return
  }

  let stat
  try {
    stat = fs.statSync(filePath)
  } catch {
    next()
    return
  }

  if (!stat.isFile()) {
    next()
    return
  }

  const htmlRoute = HTML_DOC_ROUTES[rel]
  if (htmlRoute && prefersHtml(req)) {
    res.statusCode = 302
    res.setHeader('Location', htmlRoute)
    res.end()
    return
  }

  res.statusCode = 200
  res.setHeader('Content-Type', contentType(filePath))
  fs.createReadStream(filePath).pipe(res)
}

/** Serves repo-root docs/ at /docs/* during vite dev (production copies docs in prerender.mjs). */
export function serveRepoDocs() {
  return {
    name: 'serve-repo-docs',
    enforce: 'pre',
    configureServer(server) {
      server.middlewares.use(serveDocsMiddleware)
    },
    configurePreviewServer(server) {
      server.middlewares.use(serveDocsMiddleware)
    },
  }
}