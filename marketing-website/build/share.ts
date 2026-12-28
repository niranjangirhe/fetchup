import { existsSync } from 'node:fs'
import { resolve } from 'node:path'
import { SITE_URL } from '../src/routes.ts'

/** The picture shown when a page is shared. Drawn by build/draw-share-pictures.ts. */
export type SharePicture = { url: string; alt: string }

/** The home page's picture, as written in index.html. */
export const HOME_PICTURE: SharePicture = {
  url: `${SITE_URL}og-image.png`,
  alt: 'A plan made in Claude Code is saved to a to-do list with the whole plan inside, and Codex picks it up next month.',
}

/** What each picture shows, for people who can't see it. By file name in public/share. */
const ALTS: Record<string, string> = {
  guides: 'Fetchup guides, with drawings of a first to-do, a full plan and a to-do passing between two agents.',
  'first-to-do': 'Start here: your first to-do in five minutes. A stopwatch, and an arrow to a finished to-do with its plan inside.',
  'good-to-dos':
    'The best way to use it: write to-dos an agent can finish. A one-line reminder beside a plan with a goal, decisions, ruled-out ideas, files and when it is done.',
  handoffs: 'When a chat runs out: switch agents without starting over. A to-do passes from Claude Code, out of usage, to Codex, which carries on.',
  'get-more': 'Get more out of your list: nine small habits. Two questions waiting under Needs you, and the keys that add a to-do from anywhere.',
  'online-list': 'One list on all your computers: the same to-dos on a Mac and a Windows PC. An online database keeps the same list on a laptop and a desktop computer.',
  'host-it-yourself': 'Host it yourself: open your list from anywhere, or use it as a connector. A small server on the internet shows the same list on a phone and in a browser.',
  'without-the-app': 'Use it without the app, for Linux and the terminal. A command in a terminal opens the list in a browser.',
}

export const shareFile = (root: string, name: string) => resolve(root, `public/share/${name}.png`)

export function sharePicture(root: string, name: string): SharePicture {
  const alt = ALTS[name]
  if (!alt) throw new Error(`Describe the share picture "${name}" in build/share.ts`)
  // The drawing script needs a build first, before a new guide has its picture.
  if (!process.env.DRAWING_SHARE_PICTURES && !existsSync(shareFile(root, name))) {
    throw new Error(`public/share/${name}.png is missing: see "Share pictures" in README.md`)
  }
  return { url: `${SITE_URL}share/${name}.png`, alt }
}
