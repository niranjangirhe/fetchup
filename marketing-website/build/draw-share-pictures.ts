/**
 * Draws public/share/*.png, the pictures shown when a guide is shared, from the
 * guides' own titles and drawings. Run it with `npm run share-pictures`, by
 * hand, after changing either. It needs Chrome or Edge.
 */
import { execFile } from 'node:child_process'
import { existsSync, mkdirSync, mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, resolve } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'
import { promisify } from 'node:util'
import { build } from 'vite'
import { GUIDES, guidePath } from '../src/routes.ts'
import { shareFile } from './share.ts'

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..')
const dist = resolve(root, 'dist')

const BROWSERS = [
  process.env.CHROME_PATH,
  'C:/Program Files/Google/Chrome/Application/chrome.exe',
  'C:/Program Files (x86)/Microsoft/Edge/Application/msedge.exe',
  '/Applications/Google Chrome.app/Contents/MacOS/Google Chrome',
  '/usr/bin/google-chrome',
  '/usr/bin/chromium',
]
const browser = BROWSERS.find((path) => path && existsSync(path))
if (!browser) throw new Error('No Chrome or Edge found. Set CHROME_PATH.')

// The drawings and the styles come from the built pages.
process.env.DRAWING_SHARE_PICTURES = '1'
await build({ root, configFile: resolve(root, 'vite.config.ts'), logLevel: 'warn' })

const asset = (pattern: RegExp) => {
  const name = readdirSync(resolve(dist, 'assets')).find((file) => pattern.test(file))
  if (!name) throw new Error(`Nothing in dist/assets matches ${pattern}.`)
  return resolve(dist, 'assets', name)
}
const font = (family: string, pattern: RegExp) =>
  `@font-face{font-family:'${family}';font-weight:300 900;src:url(data:font/woff2;base64,${readFileSync(asset(pattern)).toString('base64')})}`

const css = [
  readFileSync(asset(/^index-.*\.css$/), 'utf8').replace(/@font-face\s*\{[^}]*\}/g, ''),
  font('Figtree Variable', /^figtree-latin-wght/),
  font('Shantell Sans Variable', /^shantell-sans-latin-wght/),
  `
  body { width: 1200px; height: 630px; overflow: hidden; }
  .share { display: grid; grid-template-columns: 1fr 560px; gap: 48px; align-items: center; height: 630px; padding: 0 56px 0 64px; }
  .share .words { display: flex; flex-direction: column; height: 502px; }
  .share .brand { display: flex; align-items: center; gap: 14px; font-size: 32px; font-weight: 650; letter-spacing: -0.02em; }
  .share .brand img { width: 52px; height: 52px; }
  .share h1 { max-width: none; margin-top: auto; font-size: 68px; }
  .share .subtitle { margin: 20px 0 auto; font-size: 34px; line-height: 1.3; color: var(--ink-70); text-wrap: balance; }
  .share .fine { font-size: 25px; line-height: 1.3; color: var(--ink-70); }
  .share .card { padding: 40px 36px; border-radius: 28px; background: var(--paper-2); box-shadow: 0 0 0 1.5px var(--ink-20); }
  .share-all { grid-template-columns: 1fr; gap: 0; align-content: center; justify-items: center; text-align: center; }
  .share-all h1 { margin: 26px 0 14px; }
  .share-all .cards { display: grid; grid-template-columns: repeat(3, 1fr); gap: 24px; width: 100%; margin-top: 44px; }
  .share-all .card { padding: 22px 20px; border-radius: 20px; }
  `,
].join('\n')

const dog = `data:image/svg+xml;base64,${readFileSync(resolve(root, 'public/favicon.svg')).toString('base64')}`
const brand = `<div class="brand"><img src="${dog}" alt="">fetchup</div>`

/** The guide's drawing, taken from the top of its built page. */
function drawing(slug: string): string {
  const html = readFileSync(resolve(dist, guidePath(slug), 'index.html'), 'utf8')
  const svg = html.slice(html.indexOf('guide-cover')).match(/<svg[\s\S]*?<\/svg>/)
  if (!svg) throw new Error(`No drawing in the page of ${slug}`)
  return svg[0]
}

const pictures: Record<string, string> = {
  guides: `<div class="share share-all">${brand}<h1>guides to working with AI agents</h1>
    <p class="fine">Save a plan, write it well, hand it off.</p>
    <div class="cards">${GUIDES.slice(0, 3)
      .map((guide) => `<div class="card">${drawing(guide.slug)}</div>`)
      .join('')}</div></div>`,
}
for (const guide of GUIDES) {
  pictures[guide.slug] = `<div class="share"><div class="words">${brand}<h1>${guide.title}</h1>
    <p class="subtitle">${guide.subtitle}</p><p class="fine">A ${guide.minutes} minute guide · fetchup.dev</p></div>
    <div class="card">${drawing(guide.slug)}</div></div>`
}

const work = mkdtempSync(resolve(tmpdir(), 'share-pictures-'))
mkdirSync(resolve(root, 'public/share'), { recursive: true })
try {
  await Promise.all(
    Object.entries(pictures).map(async ([name, body]) => {
      const page = resolve(work, `${name}.html`)
      writeFileSync(page, `<!doctype html><html lang="en"><meta charset="utf-8"><style>${css}</style><body>${body}</body></html>`)
      await promisify(execFile)(
        browser,
        [
          '--headless=new',
          '--hide-scrollbars',
          '--force-device-scale-factor=1',
          '--force-prefers-reduced-motion',
          '--window-size=1200,630',
          '--virtual-time-budget=2000',
          `--user-data-dir=${resolve(work, name)}`,
          `--screenshot=${shareFile(root, name)}`,
          pathToFileURL(page).href,
        ],
        { timeout: 45_000 },
      )
      console.log(`public/share/${name}.png`)
    }),
  )
} finally {
  rmSync(work, { recursive: true, force: true, maxRetries: 5, retryDelay: 300 })
}
