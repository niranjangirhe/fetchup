import { createElement, StrictMode } from 'react'
import { renderToString } from 'react-dom/server'
import App from './App'

/** Only for the build (build/pages.ts): the page at `path` as HTML. */
export function render(path: string): string {
  return renderToString(createElement(StrictMode, null, createElement(App, { builtFor: path })))
}
