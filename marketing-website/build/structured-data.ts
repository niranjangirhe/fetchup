import { GUIDES, GUIDES_DESCRIPTION, GUIDES_TITLE, HOME_DESCRIPTION, SITE_URL, guidePath, type GuideMeta } from '../src/routes.ts'
import type { Dates } from './dates.ts'

/** Schema.org data: tells search engines what a page is. Keep it true to what the page says. */

const REPO_URL = 'https://github.com/niranjangirhe/fetchup'
const WEBSITE_ID = `${SITE_URL}#website`
const APP_ID = `${SITE_URL}#app`
const IMAGE = `${SITE_URL}og-image.png`

const author = {
  '@type': 'Person',
  name: 'Niranjan Girhe',
  url: 'https://github.com/niranjangirhe',
}

const website = {
  '@type': 'WebSite',
  '@id': WEBSITE_ID,
  name: 'Fetchup',
  url: SITE_URL,
  inLanguage: 'en',
}

const graph = (...nodes: object[]) => ({ '@context': 'https://schema.org', '@graph': nodes })

const breadcrumbs = (...crumbs: [name: string, path: string][]) => ({
  '@type': 'BreadcrumbList',
  itemListElement: crumbs.map(([name, path], i) => ({
    '@type': 'ListItem',
    position: i + 1,
    name,
    item: SITE_URL + path,
  })),
})

export function homeData(version: string) {
  return graph(
    { ...website, description: HOME_DESCRIPTION },
    {
      '@type': 'SoftwareApplication',
      '@id': APP_ID,
      name: 'Fetchup',
      alternateName: 'To-do for AI',
      description: HOME_DESCRIPTION,
      url: SITE_URL,
      applicationCategory: 'DeveloperApplication',
      operatingSystem: 'macOS 14 or later, Windows 10, Windows 11',
      softwareVersion: version,
      downloadUrl: `${REPO_URL}/releases/latest`,
      releaseNotes: `${REPO_URL}/releases/tag/v${version}`,
      license: `${REPO_URL}/blob/main/LICENSE`,
      isAccessibleForFree: true,
      offers: { '@type': 'Offer', price: 0, priceCurrency: 'USD' },
      image: IMAGE,
      screenshot: `${SITE_URL}screenshots/mac-main.webp`,
      author,
      sameAs: [REPO_URL],
    },
  )
}

export function guidesData() {
  return graph(
    website,
    {
      '@type': 'CollectionPage',
      name: GUIDES_TITLE,
      description: GUIDES_DESCRIPTION,
      url: `${SITE_URL}guides/`,
      inLanguage: 'en',
      isPartOf: { '@id': WEBSITE_ID },
      hasPart: GUIDES.map((guide) => ({
        '@type': 'TechArticle',
        headline: guide.searchTitle,
        url: SITE_URL + guidePath(guide.slug),
      })),
    },
    breadcrumbs(['Fetchup', ''], ['Guides', 'guides/']),
  )
}

export function guideData(guide: GuideMeta, dates: Dates, image: string) {
  const url = SITE_URL + guidePath(guide.slug)
  return graph(
    website,
    {
      '@type': 'TechArticle',
      headline: guide.searchTitle,
      alternativeHeadline: `${guide.title}: ${guide.subtitle}`,
      description: guide.searchDescription,
      url,
      mainEntityOfPage: url,
      image,
      inLanguage: 'en',
      datePublished: dates.published,
      dateModified: dates.modified,
      author,
      isPartOf: { '@id': WEBSITE_ID },
      about: { '@type': 'SoftwareApplication', '@id': APP_ID, name: 'Fetchup', url: SITE_URL },
    },
    breadcrumbs(['Fetchup', ''], ['Guides', 'guides/'], [guide.searchTitle, guidePath(guide.slug)]),
  )
}
