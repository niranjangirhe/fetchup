import { StrictMode } from 'react'
import { createRoot, hydrateRoot } from 'react-dom/client'
import '@fontsource-variable/figtree/wght.css'
import '@fontsource-variable/shantell-sans/wght.css'
import './index.css'
import App from './App.tsx'

const root = document.getElementById('root')!
const app = (
  <StrictMode>
    <App />
  </StrictMode>
)

// The built pages already hold their text (build/pages.ts), so React takes it
// over. The dev server serves an empty page.
if (root.firstElementChild) hydrateRoot(root, app)
else createRoot(root).render(app)
