# Fetchup: marketing website

The public website for Fetchup. Built with React, TypeScript and Vite.

## Run locally

```bash
npm install
npm run dev
```

## Build

```bash
npm run build     # outputs static files to dist/
npm run preview   # serves the built site locally
```

The build is a static site, so `dist/` can be deployed to any static host.

## Deploy (GitHub Pages)

`.github/workflows/deploy-website.yml` builds and deploys the site on every push to `main` that changes `marketing-website/`, and can also be run by hand from the Actions tab.

- The site's address is <https://fetchup.dev/>, also written in `SITE_URL` (`src/routes.ts`) and `index.html`. The domain is set in **Settings → Pages → Custom domain**; a `CNAME` file is not used with this kind of deploy.
- The workflow asks GitHub Pages for the site's base path and builds with it: `/` on the custom domain, `/<repo>/` without one. After changing the domain, run the workflow again.
- The repository was renamed to `fetchup` on 2026-12-27. Releases up to 0.6.1 look for updates at its previous name, which GitHub forwards: never make a new repository with that name.
- One-time setup: in the repository, go to **Settings → Pages** and set **Source** to **GitHub Actions**.

## Pages

The site is one React app with a few pages: the home page, `guides/`, and one page per guide (`guides/<slug>/`). GitHub Pages serves files, and many crawlers read them without running JavaScript. So the build writes an HTML file for each page with its full text and its own title, description, address and structured data, plus `404.html`, `sitemap.xml` and `llms.txt` (see `build/pages.ts`). In the browser, React takes over the text that is already there. Links between pages don't reload the site (`src/router.ts`, `src/Link.tsx`).

To add a guide: add it to `GUIDES` in `src/routes.ts`, write its sections in `src/guides/<slug>.tsx`, and give it a drawing and its sections in `src/Guides.tsx`. The sitemap, the structured data and `llms.txt` pick it up from `GUIDES`.

### Share pictures

Each guide has its own picture for shared links, made from its title, subtitle and drawing. After changing either, or adding a guide, run `npm run share-pictures` and commit the PNGs. It needs Chrome or Edge. A new guide also needs a description of its picture in `build/share.ts`, and the build stops if the picture or the description is missing.

### Built pages

Because the build draws the pages before anyone visits:

- A component's first render must not depend on the visitor (their system, theme or window). Put what differs in CSS, as the download buttons do with `data-platform` from `index.html`, or read it in an effect or with `useSyncExternalStore`.
- `npm run dev` serves an empty page and draws it in the browser. To check the built pages, use `npm run build` and `npm run preview`, and look for React errors in the console.
- The dates in the sitemap and the guides' structured data come from git, so the deploy workflow checks out the whole history. Without it the build leaves the dates out and warns.

## Structure

- `build/pages.ts`: writes the pages, the sitemap and `llms.txt` after the build. `build/structured-data.ts` has the schema.org data, `build/llms.ts` the text of `llms.txt`, and `build/dates.ts` reads the pages' dates from git
- `build/share.ts`: the share pictures' addresses and descriptions. `build/draw-share-pictures.ts` draws them
- `src/prerender.ts`: draws a page as HTML, for the build only
- `src/App.tsx`: picks the page, and holds the header (sticky, with the theme switch) and the footer
- `src/Home.tsx`: the home page's sections (hero, why, the short film, free and open source, what you can do with it, what's in a to-do, the app, one list on all your computers, up and running in five minutes, guides, questions, download)
- `src/Guides.tsx`: the list of guides and the page a guide is shown on (contents on the side, reading progress, next guide)
- `src/guides/`: the guides' text, one file each, `OnRender.tsx` with the steps on Render for each region, and `parts.tsx` with the pieces they are written with (prompts with a copy button, chats, steps, tips, screenshots)
- `src/routes.ts`: the pages' titles and descriptions, read by the app and by the build
- `src/Art.tsx`: the drawings (the three steps, the guides' covers). One style: ink outlines, green for what the app adds, dotted arrows, pen notes
- `src/Reveal.tsx`: lets content rise into place the first time it scrolls into view. It does nothing when the visitor asks for reduced motion
- `src/Theme.tsx`: the light and dark theme switch. The page follows the system until the visitor chooses, and `index.html` sets the theme before anything is drawn
- `src/HeroPicture.tsx`: the animated picture in the hero (one agent, your list, another agent). It loops, and stays still on the finished picture when the visitor asks for reduced motion
- `src/HowItWorks.tsx`: the short film on the home page. It has sound, so it starts only when the visitor presses play, and the browser loads the cover until then
- `src/Anatomy.tsx`: annotated to-do card diagram
- `src/release.ts`: release version and download URLs (version read from `public/appcast.xml` at build time in `vite.config.ts`)
- `src/index.css`: styles. Colours are variables at the top, once for the light page and once for the dark one
- `index.html`: page title and Open Graph / Twitter social preview metadata for the home page
- `public/screenshots/`: compressed WebP screenshots of the app (captured from an isolated `FETCHUP_HOME` local list with invented example to-dos)
- `public/video/`: the short film (960×960) and its cover
- `public/og-image.png`: 1200×630 social preview image of the home page
- `public/share/`: the same for the list of guides and for each guide
- `public/appcast.xml`: Mac update feed, written by the release workflow: do not edit by hand
- `public/favicon.svg`: logo / favicon
- `public/robots.txt`: lets every crawler in, allows search, AI answers and AI training (`Content-Signal`), and points to the sitemap

The release workflow updates `public/appcast.xml` and redeploys the site on each new release, so the download buttons follow the latest version automatically.
