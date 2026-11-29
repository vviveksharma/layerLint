// Generated from internal/rules/meta.go by `make gen-rules`.
// Do not edit the JSON by hand; edit the Go metadata and regenerate.
import generated from './rules.generated.json'

export const SITE_URL = 'https://layerlint.in'

export const rules = generated.map((m) => ({
  id: m.slug,
  ruleId: m.id,
  title: m.title,
  severity: m.default_severity,
  severitiesEmitted: m.severities_emitted,
  category: m.category,
  description: m.description,
  why: m.why,
  impact: m.impact,
  fix: m.fix,
  badExample: m.bad_example,
  goodExample: m.good_example,
  cli: `layerlint rules explain ${m.slug}`,
}))

export function getRule(id) {
  return rules.find((r) => r.id === id || r.ruleId === id || r.ruleId === `dockerfile/${id}`)
}

export function allRoutes() {
  return ['/', '/docs', '/download', ...rules.map((r) => `/rules/${r.id}`)]
}
