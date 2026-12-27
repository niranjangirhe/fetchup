import { execFileSync } from 'node:child_process'

/** When a page was first published and last changed. Empty when git can't say. */
export type Dates = { published?: string; modified?: string }

const git = (root: string, args: string[]) =>
  execFileSync('git', args, { cwd: root, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim()

/**
 * Dates from the commits that touched `files`. A shallow clone has only the
 * last commit, which would date every page today, so it gives no dates.
 */
export function gitDates(root: string, files: string[]): Dates {
  try {
    if (git(root, ['rev-parse', '--is-shallow-repository']) !== 'false') return {}
    const commits = git(root, ['log', '--format=%cI', '--', ...files]).split('\n').filter(Boolean)
    return { published: commits.at(-1), modified: commits[0] }
  } catch {
    return {}
  }
}
