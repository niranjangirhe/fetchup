import { useEffect, useSyncExternalStore } from 'react'

type Theme = 'light' | 'dark'

const PAPER: Record<Theme, string> = { light: '#fbf8f1', dark: '#1e1d1b' }

const listeners = new Set<() => void>()

function subscribe(changed: () => void) {
  listeners.add(changed)
  return () => {
    listeners.delete(changed)
  }
}

const currentTheme = (): Theme => (document.documentElement.dataset.theme === 'dark' ? 'dark' : 'light')

function apply(theme: Theme) {
  document.documentElement.dataset.theme = theme
  document.querySelector<HTMLMetaElement>('meta[name="theme-color"]')?.setAttribute('content', PAPER[theme])
  listeners.forEach((changed) => changed())
}

/**
 * The switch between the light and the dark page. The first theme comes from
 * the visitor's system (set in index.html before anything is drawn). A choice
 * made here is remembered; until then the page follows the system.
 *
 * The built page has both icons and the stylesheet shows the right one, so it
 * doesn't change when React takes the page over.
 */
export function ThemeSwitch() {
  const theme = useSyncExternalStore(subscribe, currentTheme, () => 'light')

  useEffect(() => {
    const system = window.matchMedia('(prefers-color-scheme: dark)')
    const follow = () => {
      let chosen: string | null = null
      try {
        chosen = localStorage.getItem('theme')
      } catch {
        // private windows may refuse storage: follow the system then
      }
      if (chosen === 'light' || chosen === 'dark') return
      apply(system.matches ? 'dark' : 'light')
    }
    system.addEventListener('change', follow)
    return () => system.removeEventListener('change', follow)
  }, [])

  const toggle = () => {
    const next = theme === 'dark' ? 'light' : 'dark'
    apply(next)
    try {
      localStorage.setItem('theme', next)
    } catch {
      // not remembered, but it still switches
    }
  }

  return (
    <button
      type="button"
      className="theme-switch"
      onClick={toggle}
      aria-label={theme === 'dark' ? 'Switch to the light theme' : 'Switch to the dark theme'}
      title={theme === 'dark' ? 'Light theme' : 'Dark theme: dark grey, not black'}
    >
      <svg viewBox="0 0 24 24" aria-hidden="true">
        <g className="sun">
          <circle cx="12" cy="12" r="4.2" />
          <path d="M12 2.8v2.4M12 18.8v2.4M2.8 12h2.4M18.8 12h2.4M5.5 5.5l1.7 1.7M16.8 16.8l1.7 1.7M5.5 18.5l1.7-1.7M16.8 7.2l1.7-1.7" />
        </g>
        <path className="moon" d="M19.5 14.2A8 8 0 0 1 9.8 4.5a8 8 0 1 0 9.7 9.7z" />
      </svg>
    </button>
  )
}
