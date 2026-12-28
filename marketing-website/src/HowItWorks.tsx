import { useEffect, useRef, useState, useSyncExternalStore } from 'react'

const VIDEO = `${import.meta.env.BASE_URL}video/how-it-works`

const never = () => () => {}

/**
 * The short film: a plan saved in Claude and started in Codex. It has sound,
 * so it never starts by itself, and nothing but the cover is loaded before.
 */
export function HowItWorks() {
  const video = useRef<HTMLVideoElement>(null)
  const [started, setStarted] = useState(false)
  // The built page has the browser's controls, for visitors without JavaScript.
  // With it, our button covers for them until the film plays.
  const builtPage = useSyncExternalStore(
    never,
    () => false,
    () => true,
  )

  // The button is gone by then, so the keyboard continues on the film.
  useEffect(() => {
    if (started) video.current?.focus({ preventScroll: true })
  }, [started])

  const play = () => void video.current?.play()

  return (
    <div className={`film ${started ? '' : 'film-cover'}`}>
      <video
        ref={video}
        src={`${VIDEO}.mp4`}
        poster={`${VIDEO}.webp`}
        width={960}
        height={960}
        preload="none"
        controls={started || builtPage}
        playsInline
        aria-label="How Fetchup works"
        onPlay={() => setStarted(true)}
        onClick={started ? undefined : play}
      />
      {!started && (
        <button type="button" className="film-play" aria-label="Play the film" onClick={play}>
          <svg viewBox="0 0 20 20" fill="currentColor" aria-hidden="true">
            <path d="M5 3.2v13.6a1 1 0 0 0 1.5.9l11-6.8a1 1 0 0 0 0-1.7l-11-6.9A1 1 0 0 0 5 3.2z" />
          </svg>
        </button>
      )}
    </div>
  )
}
