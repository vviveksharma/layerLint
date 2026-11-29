import { readFile } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { chromium } from 'playwright'

const require = createRequire(import.meta.url)
const axeSource = await readFile(require.resolve('axe-core/axe.min.js'), 'utf8')

const baseUrl = process.env.BASE_URL || 'http://127.0.0.1:4173'
const paths = ['/', '/docs', '/download', '/rules/run-as-root']

const browser = await chromium.launch(
  process.env.CHROMIUM_PATH ? { executablePath: process.env.CHROMIUM_PATH } : {}
)

let violations = 0

try {
  const page = await browser.newPage({ viewport: { width: 1440, height: 900 } })

  for (const path of paths) {
    await page.goto(`${baseUrl}${path}`, { waitUntil: 'domcontentloaded' })
    await page.waitForTimeout(500)
    await page.addScriptTag({ content: axeSource })

    const results = await page.evaluate(() => window.axe.run(document))
    const relevant = results.violations.filter(
      (violation) => violation.impact === 'serious' || violation.impact === 'critical'
    )

    if (relevant.length > 0) {
      console.log(`\n${path}`)
      for (const violation of relevant) {
        for (const node of violation.nodes) {
          console.log(`[${violation.impact}] ${violation.id}: ${node.target.join(' ')}`)
        }
      }
      violations += relevant.length
    }
  }
} finally {
  await browser.close()
}

if (violations > 0) {
  console.error(`\n${violations} serious/critical axe violation(s) found.`)
  process.exit(1)
}

console.log('No serious or critical axe violations.')
