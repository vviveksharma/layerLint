import { Link, useParams } from 'react-router-dom'
import { FiArrowLeft } from 'react-icons/fi'
import Navbar from '../components/Navbar'
import Footer from '../components/Footer'
import SEO from '../components/SEO'
import { getRule, SITE_URL } from '../data/rules'

export default function RulePage() {
  const { ruleId } = useParams()
  const rule = getRule(ruleId)
  const notFound = !rule

  const heading = notFound ? 'Rule not found' : rule.title
  const seoTitle = notFound ? 'Rule not found' : `${rule.title} — Dockerfile linter rule`

  return (
    <div className="min-h-screen bg-gray-50">
      <Navbar />
      <SEO
        title={seoTitle}
        description={notFound ? undefined : rule.description}
        path={`/rules/${ruleId || ''}`}
        noindex={notFound}
      />

      <main id="main" className="pt-32 pb-20 px-6">
        <div className="max-w-3xl mx-auto">
          {rule && (
            <Link to="/docs" className="inline-flex items-center gap-2 text-gray-500 hover:text-gray-900 mb-8">
              <FiArrowLeft aria-hidden="true" />
              <span>All rules</span>
            </Link>
          )}

          {rule && (
            <p className="text-sm uppercase tracking-wider text-gray-500 mb-2">
              {rule.severity} · {rule.ruleId}
            </p>
          )}

          <h1 className={`${notFound ? 'text-3xl' : 'text-4xl md:text-5xl'} font-serif text-gray-900 mb-4`}>
            {heading}
          </h1>

          {notFound ? (
            <>
              <p className="text-gray-600 mb-6">This rule does not exist.</p>
              <Link to="/docs" className="text-gray-700 underline">
                Back to docs
              </Link>
            </>
          ) : (
            <>
              <p className="text-lg text-gray-600 mb-8">{rule.description}</p>

              <h2 className="text-xl font-semibold text-gray-900 mb-2">Why it breaks the cache</h2>
              <p className="text-gray-600 mb-8">{rule.why}</p>

              <h2 className="text-xl font-semibold text-gray-900 mb-2">Bad Dockerfile</h2>
              <pre tabIndex={0} role="region" aria-label="Bad Dockerfile example" className="bg-gray-900 text-gray-100 p-4 rounded-xl overflow-x-auto text-sm mb-8">
                <code className="language-dockerfile">{rule.badExample}</code>
              </pre>

              <h2 className="text-xl font-semibold text-gray-900 mb-2">Good Dockerfile</h2>
              <pre tabIndex={0} role="region" aria-label="Good Dockerfile example" className="bg-gray-900 text-gray-100 p-4 rounded-xl overflow-x-auto text-sm mb-8">
                <code className="language-dockerfile">{rule.goodExample}</code>
              </pre>

              <h2 className="text-xl font-semibold text-gray-900 mb-2">CLI</h2>
              <pre tabIndex={0} role="region" aria-label="Rule CLI command" className="bg-white border border-gray-200 p-4 rounded-xl overflow-x-auto text-sm mb-4">
                <code className="language-shell">{rule.cli}</code>
              </pre>
              <pre tabIndex={0} role="region" aria-label="Scan command" className="bg-white border border-gray-200 p-4 rounded-xl overflow-x-auto text-sm">
                <code className="language-shell">{`layerlint scan .`}</code>
              </pre>

              <p className="mt-8 text-sm text-gray-500">
                Docs:{' '}
                <a className="underline" href={`${SITE_URL}/docs/rules.md`}>
                  rules.md
                </a>
              </p>
            </>
          )}
        </div>
      </main>

      <Footer />
    </div>
  )
}
