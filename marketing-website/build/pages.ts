import { mkdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { dirname, resolve } from 'node:path'
import { pathToFileURL } from 'node:url'
import react from '@vitejs/plugin-react'
import { build, type Plugin, type ResolvedConfig } from 'vite'
import {
  GUIDES,
  GUIDES_DESCRIPTION,
  GUIDES_TITLE,
  HOME_DESCRIPTION,
  HOME_TITLE,
  SITE_URL,
  guidePath,
} from '../src/routes.ts'
import { gitDates, type Dates } from './dates.ts'
import { llmsTxt } from './llms.ts'
import { HOME_PICTURE, sharePicture, type SharePicture } from './share.ts'
import { guideData, guidesData, homeData } from './structured-data.ts'

const EMPTY_ROOT = '<div id="root"></div>'

type Page = {
  /** "" for home, "guides/first-to-do/". Also what the app is drawn for. */
  path: string
  title: string
  description: string
  /** Files whose last commit is when the page last changed. */
  sources: string[]
  /** Its picture in public/share. Home has its own, in index.html. */
  picture?: string
  data?: (dates: Dates, picture: SharePicture) => object
}

const PAGES: Page[] = [
  {
    path: '',
    title: HOME_TITLE,
    description: HOME_DESCRIPTION,
    // The release feed is in it because the page shows the version.
    sources: ['src/Home.tsx', 'src/HeroPicture.tsx', 'src/Anatomy.tsx', 'public/appcast.xml'],
  },
  {
    path: 'guides/',
    title: `${GUIDES_TITLE} · Fetchup`,
    description: GUIDES_DESCRIPTION,
    sources: ['src/routes.ts'],
    picture: 'guides',
    data: guidesData,
  },
  ...GUIDES.map((guide) => ({
    path: guidePath(guide.slug),
    title: `${guide.searchTitle} · Fetchup`,
    description: guide.searchDescription,
    sources: [`src/guides/${guide.slug}.tsx`],
    picture: guide.slug,
    data: (dates: Dates, picture: SharePicture) => guideData(guide, dates, picture.url),
  })),
]

const escapeHtml = (text: string) =>
  text.replace(/&/g, '&amp;').replace(/"/g, '&quot;').replace(/</g, '&lt;').replace(/>/g, '&gt;')

/** Replaces every occurrence, and fails the build if there was nothing to replace. */
function swap(html: string, from: string, to: string): string {
  if (!html.includes(from)) throw new Error(`index.html no longer contains: ${from}`)
  // A function, because "$&" and the like in a plain string would be expanded.
  return html.replaceAll(from, () => to)
}

/** Builds the app for Node and returns the function that draws a page as HTML. */
async function loadRenderer(config: ResolvedConfig, appVersion: string) {
  const outDir = resolve(config.root, 'node_modules/.prerender')
  await build({
    configFile: false,
    root: config.root,
    base: config.base,
    logLevel: 'warn',
    plugins: [react()],
    define: { __APP_VERSION__: JSON.stringify(appVersion) },
    build: { ssr: 'src/prerender.ts', outDir, emptyOutDir: true, copyPublicDir: false },
  })
  const { render } = (await import(pathToFileURL(resolve(outDir, 'prerender.js')).href)) as {
    render: (path: string) => string
  }
  return { render, cleanUp: () => rmSync(outDir, { recursive: true, force: true }) }
}

/**
 * The site is one app, but GitHub Pages serves files, and search engines and
 * AI crawlers read those files, often without running any JavaScript. So after
 * the build this writes one HTML file per page (guides/…/index.html) with that
 * page's own title, description, address, structured data and full text; the
 * browser then takes the text over (src/main.tsx). It also writes 404.html for
 * anything else, sitemap.xml and llms.txt.
 */
export function pages(appVersion: string): Plugin {
  let config: ResolvedConfig
  return {
    name: 'fetchup-pages',
    apply: 'build',
    configResolved(resolved) {
      config = resolved
    },
    async closeBundle() {
      const outDir = resolve(config.root, config.build.outDir)
      const template = readFileSync(resolve(outDir, 'index.html'), 'utf8')
      const { render, cleanUp } = await loadRenderer(config, appVersion)

      const write = (path: string, html: string) => {
        const file = resolve(outDir, path === '' || path.endsWith('/') ? `${path}index.html` : path)
        mkdirSync(dirname(file), { recursive: true })
        writeFileSync(file, html)
      }
      const page = (path: string, title: string, description: string, picture: SharePicture, extraHead: string) => {
        let html = swap(template, escapeHtml(HOME_TITLE), escapeHtml(title))
        html = swap(html, escapeHtml(HOME_DESCRIPTION), escapeHtml(description))
        html = swap(html, `"${SITE_URL}"`, `"${SITE_URL}${path}"`)
        html = swap(html, `"${HOME_PICTURE.url}"`, `"${picture.url}"`)
        html = swap(html, `"${escapeHtml(HOME_PICTURE.alt)}"`, `"${escapeHtml(picture.alt)}"`)
        html = swap(html, '</head>', `  ${extraHead}\n  </head>`)
        const text = render(path)
        if (!text.includes('<h1')) throw new Error(`No heading in the text of /${path}`)
        return swap(html, EMPTY_ROOT, `<div id="root">${text}</div>`)
      }

      const urls: string[] = []
      for (const { path, title, description, sources, picture: name, data } of PAGES) {
        const dates = gitDates(config.root, sources)
        if (!dates.modified) this.warn(`No date for /${path}: the build needs the full git history`)
        const picture = name ? sharePicture(config.root, name) : HOME_PICTURE
        const json = JSON.stringify(data ? data(dates, picture) : homeData(appVersion)).replace(/</g, '\\u003c')
        write(path, page(path, title, description, picture, `<script type="application/ld+json">${json}</script>`))
        const lastmod = dates.modified ? `<lastmod>${dates.modified}</lastmod>` : ''
        urls.push(`  <url><loc>${SITE_URL}${path}</loc>${lastmod}</url>`)
      }
      write(
        '404.html',
        page(
          '404.html',
          'Page not found · Fetchup',
          HOME_DESCRIPTION,
          HOME_PICTURE,
          '<meta name="robots" content="noindex" />',
        ),
      )
      write(
        'sitemap.xml',
        `<?xml version="1.0" encoding="UTF-8"?>\n<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n${urls.join('\n')}\n</urlset>\n`,
      )
      write('llms.txt', llmsTxt())
      cleanUp()
    },
  }
}
