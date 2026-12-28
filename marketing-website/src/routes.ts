/**
 * The pages of the site besides the home page. Plain data with no imports,
 * because the build (vite.config.ts) reads it too: it writes one HTML file per
 * page, so every guide has its own address, title and social preview.
 */
export const SITE_URL = 'https://fetchup.dev/'
export const HOME_TITLE = 'Fetchup: a shared to-do list for Claude Code, Codex and you'
export const HOME_DESCRIPTION =
  'Save a plan from Claude Code or Codex as a to-do with its full context, and let any agent pick it up later. Free and open source, for Mac and Windows.'

export type GuideMeta = {
  slug: string
  /** The main title, in the site's lower-case voice. Short: it also stands alone in the footer. */
  title: string
  /** Shown under the title, smaller: what the guide helps you do. */
  subtitle: string
  /** One sentence: what the reader can do after reading. */
  description: string
  minutes: number
  /** For the browser tab, search results and shared links: words people search for. */
  searchTitle: string
  searchDescription: string
}

/** In reading order: each guide ends with a link to the next. */
export const GUIDES: GuideMeta[] = [
  {
    slug: 'first-to-do',
    title: 'start here',
    subtitle: 'your first to-do in five minutes',
    description:
      'Install the app, save a plan from a chat, and start it in another agent. Everything you need to begin.',
    minutes: 5,
    searchTitle: 'Set up a to-do list for Claude Code and Codex',
    searchDescription:
      'Install Fetchup, save a plan from a Claude Code or Codex chat as a to-do, and start it in another agent. It takes about five minutes.',
  },
  {
    slug: 'good-to-dos',
    title: 'the best way to use it',
    subtitle: 'write to-dos an agent can finish',
    description:
      'What to save, when to save it and how to check it, so the next agent can start without asking you anything.',
    minutes: 6,
    searchTitle: 'How to write tasks an AI agent can finish',
    searchDescription:
      'What context to save with a task, when to save it and how to check it, so the next AI agent can start without asking you anything.',
  },
  {
    slug: 'handoffs',
    title: 'when a chat runs out',
    subtitle: 'switch agents without starting over',
    description:
      'Out of usage, or the chat got too long? Hand the work to another agent, or to a fresh chat, and carry on.',
    minutes: 5,
    searchTitle: 'Hand off work from one AI agent to another',
    searchDescription:
      'Out of usage, or the chat got too long? Hand the work with its context to another agent or a fresh chat, and carry on where you stopped.',
  },
  {
    slug: 'get-more',
    title: 'get more out of your list',
    subtitle: 'nine small habits, once you know the basics',
    description:
      'Nine small habits: let agents report back, ask what is waiting, use the shortcuts, and keep a record of why.',
    minutes: 7,
    searchTitle: "9 ways to get more from your AI agents' to-do list",
    searchDescription:
      'Nine small habits: let agents report back, ask what is waiting, use the shortcuts, and keep a record of why things were decided.',
  },
  {
    slug: 'online-list',
    title: 'one list on all your computers',
    subtitle: 'the same to-dos on your Mac and your Windows PC',
    description:
      'Keep your list in an online database you own, so your Mac and your Windows PC show the same to-dos.',
    minutes: 4,
    searchTitle: 'Sync one to-do list between Mac and Windows',
    searchDescription:
      'Keep your list in an online database you own, so your Mac and your Windows PC, and the agents on them, share the same to-dos.',
  },
  {
    slug: 'host-it-yourself',
    title: 'host it yourself',
    subtitle: 'open your list from anywhere, or use it as a connector',
    description:
      'Put the web version on Render for free, or on any other host. Then use your list on your phone and in Claude on the web.',
    minutes: 7,
    searchTitle: 'Host your AI to-do list on Render or your own server',
    searchDescription:
      'Host the web version of Fetchup on Render for free, or anywhere with Docker. Open your list on your phone and connect it to Claude on the web over MCP.',
  },
  {
    slug: 'without-the-app',
    title: 'use it without the app',
    subtitle: 'for Linux and the terminal',
    description:
      'Build Fetchup from source on Linux or a Mac, use your list in the browser, and connect your agents and your own Postgres.',
    minutes: 4,
    searchTitle: 'Run Fetchup on Linux or Mac without the app',
    searchDescription:
      'Build Fetchup from source on Linux or a Mac, open your list in the browser, connect Claude Code and Codex, and use your own Postgres database.',
  },
]

export const GUIDES_TITLE = 'Guides: plan and hand off work to AI agents'
export const GUIDES_DESCRIPTION =
  'Short guides to Fetchup: set up the list, write to-dos an AI agent can finish, and hand work from one agent to another.'

export const guidePath = (slug: string) => `guides/${slug}/`

export const findGuide = (slug: string) => GUIDES.find((guide) => guide.slug === slug)
