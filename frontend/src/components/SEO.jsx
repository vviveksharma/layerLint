import { useEffect } from 'react'
import { Helmet } from '../lib/helmet'
import { SITE_URL } from '../data/rules'

const DEFAULT_DESC =
  'Dockerfile linter for Docker layer cache issues. Find cache-breaking COPY/deps patterns before they slow CI.'

export default function SEO({
  title = 'LayerLint — Docker layer cache linter',
  description = DEFAULT_DESC,
  path = '/',
  type = 'website',
  noindex = false,
}) {
  const url = `${SITE_URL}${path === '/' ? '' : path}`
  const fullTitle = title.includes('LayerLint') ? title : `${title} | LayerLint`

  // Server-injected head tags from the prerender step are not owned by Helmet.
  // Remove them on noindex pages so the 404 route has no canonical or JSON-LD.
  useEffect(() => {
    if (!noindex) return
    document
      .querySelectorAll('link[rel="canonical"], script[type="application/ld+json"]')
      .forEach((el) => el.remove())
  }, [noindex])

  const jsonLd = {
    '@context': 'https://schema.org',
    '@type': 'SoftwareApplication',
    name: 'LayerLint',
    description: DEFAULT_DESC,
    applicationCategory: 'DeveloperApplication',
    operatingSystem: 'Linux, macOS, Windows',
    offers: {
      '@type': 'Offer',
      price: '0',
      priceCurrency: 'USD',
    },
    url: SITE_URL,
    downloadUrl: `${SITE_URL}/download`,
    license: 'https://github.com/vviveksharma/layerLint/blob/main/LICENSE',
    codeRepository: 'https://github.com/vviveksharma/layerLint',
  }

  return (
    <Helmet>
      <title>{fullTitle}</title>
      <meta name="description" content={description} />
      {noindex && <meta name="robots" content="noindex" />}
      {!noindex && <link rel="canonical" href={url} />}

      <meta property="og:type" content={type} />
      <meta property="og:title" content={fullTitle} />
      <meta property="og:description" content={description} />
      <meta property="og:url" content={url} />
      <meta property="og:site_name" content="LayerLint" />

      <meta name="twitter:card" content="summary" />
      <meta name="twitter:title" content={fullTitle} />
      <meta name="twitter:description" content={description} />

      {!noindex && <script type="application/ld+json">{JSON.stringify(jsonLd)}</script>}
    </Helmet>
  )
}
