import { Helmet } from '../lib/helmet'
import { SITE_URL } from '../data/rules'

const DEFAULT_DESC =
  'Dockerfile linter for Docker layer cache issues. Find cache-breaking COPY/deps patterns before they slow CI.'

export default function SEO({
  title = 'LayerLint — Docker layer cache linter',
  description = DEFAULT_DESC,
  path = '/',
  type = 'website',
}) {
  const url = `${SITE_URL}${path === '/' ? '' : path}`
  const fullTitle = title.includes('LayerLint') ? title : `${title} | LayerLint`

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
    keywords: 'Docker layer cache linter, Dockerfile linter, Docker build cache',
  }

  return (
    <Helmet>
      <title>{fullTitle}</title>
      <meta name="description" content={description} />
      <meta
        name="keywords"
        content="Docker layer cache linter, Dockerfile linter, Docker build cache"
      />
      <link rel="canonical" href={url} />

      <meta property="og:type" content={type} />
      <meta property="og:title" content={fullTitle} />
      <meta property="og:description" content={description} />
      <meta property="og:url" content={url} />
      <meta property="og:site_name" content="LayerLint" />

      <meta name="twitter:card" content="summary" />
      <meta name="twitter:title" content={fullTitle} />
      <meta name="twitter:description" content={description} />

      <script type="application/ld+json">{JSON.stringify(jsonLd)}</script>
    </Helmet>
  )
}
