import { GUIDES, SITE_URL, guidePath } from '../src/routes.ts'

const REPO_URL = 'https://github.com/niranjangirhe/fetchup'

/** /llms.txt: the site in short, for AI tools (https://llmstxt.org). */
export const llmsTxt = () => `# Fetchup

> A free, open source to-do list that a person shares with their AI agents. Each to-do can hold the full plan behind it, so an agent can do the work later without the person explaining it again. A native app for Mac and Windows, with a built-in MCP server. Formerly called To-do for AI.

Facts:

- Runs on macOS 14 or later (Apple Silicon or Intel) and Windows 10 or 11. Without the app, it can be built from source on Mac or Linux and used in a browser.
- Setup connects Claude Code, Codex, Antigravity and Antigravity IDE. For any other agent that supports MCP, add a server that runs \`todo mcp --agent <name>\`.
- The list stays on the person's own computer and works offline. To use one list on several computers, they can connect a Postgres database they own, for example from Neon or Supabase.
- Free under the MIT license. There is no account and no subscription.
- A list is for one person. Teams can't share one yet.

How it is used:

1. In a chat, the person says "save this for later". The agent saves a to-do with a title, a summary for agents, and the context: goal, decisions, ruled-out ideas, files, and when it counts as done.
2. Later, the person presses Copy Prompt in the app and pastes it into any connected agent. The agent reads the plan and starts.
3. If the agent needs a decision, it writes a question on the to-do, which moves to "Needs you". The answer is saved with the to-do.
4. For half-finished work, the person asks for a handoff: what is done, what is left and where the code is. Another agent carries on from it.

## Guides

${GUIDES.map((guide) => `- [${guide.searchTitle}](${SITE_URL}${guidePath(guide.slug)}): ${guide.description}`).join('\n')}

## Download and code

- [Home page](${SITE_URL}): what it does, screenshots, common questions and downloads
- [Latest release](${REPO_URL}/releases/latest): installers for Mac and Windows
- [README](https://raw.githubusercontent.com/niranjangirhe/fetchup/main/README.md): installing, building from source, the MCP tools and the \`todo\` command
- [Source code](${REPO_URL}): MIT license

## Optional

- [Report a problem](${REPO_URL}/issues)
- [All releases](${REPO_URL}/releases): release notes and older versions
`
