import { useState } from 'react'
import { Command, NewDatabase, Step, Steps } from './parts'

/** Render's regions. Each has its own Blueprint in the repository, compared by a Go test (cmd/todo). */
const REGIONS = [
  { id: 'singapore', name: 'Singapore', neon: 'ap-southeast-1', file: 'render.yaml', service: 'fetchup-web' },
  { id: 'frankfurt', name: 'Frankfurt, Germany', neon: 'eu-central-1', file: 'infra/frankfurt/render.yaml', service: 'fetchup-web-frankfurt' },
  { id: 'virginia', name: 'Virginia, US East', neon: 'us-east-1', file: 'infra/virginia/render.yaml', service: 'fetchup-web-virginia' },
  { id: 'ohio', name: 'Ohio, US East', neon: 'us-east-2', file: 'infra/ohio/render.yaml', service: 'fetchup-web-ohio' },
  { id: 'oregon', name: 'Oregon, US West', neon: 'us-west-2', file: 'infra/oregon/render.yaml', service: 'fetchup-web-oregon' },
]

/** The steps on Render. Its link can't name a Blueprint file, so the form gets the region's path by hand. */
export function OnRender({ repo }: { repo: string }) {
  const [id, setId] = useState(REGIONS[0].id)
  const region = REGIONS.find((r) => r.id === id) ?? REGIONS[0]
  return (
    <Steps>
      <Step title="Choose a region">
        <p>
          Take the one nearest to your database. It can't be changed later.
        </p>
        <label className="pick">
          <span>Region</span>
          <select value={region.id} onChange={(e) => setId(e.target.value)}>
            {REGIONS.map((r) => (
              <option key={r.id} value={r.id}>
                {r.name}
              </option>
            ))}
          </select>
        </label>
        <p>
          A database on Neon has its region in its address. The nearest to{' '}
          <strong>{region.name}</strong> is <code>{region.neon}</code>.
        </p>
      </Step>
      <Step title="Click the button and sign in">
        <p>It opens Render with Fetchup already chosen. A free account is enough.</p>
        <p>
          <a className="btn btn-primary btn-small" href={`https://render.com/deploy?repo=${repo}`}>
            Deploy to Render
          </a>
        </p>
      </Step>
      <Step title="Fill in the form">
        <dl className="defs">
          <div>
            <dt>Blueprint Name</dt>
            <dd>
              Any name, for example <code>fetchup</code>. Only you see it.
            </dd>
          </div>
          <div>
            <dt>Branch</dt>
            <dd>
              Leave <code>main</code>.
            </dd>
          </div>
          <div>
            <dt>Blueprint Path</dt>
            <dd>
              Paste this. It is the file for <strong>{region.name}</strong>.
              <Command key={region.id}>{region.file}</Command>
            </dd>
          </div>
          <div>
            <dt>
              The value of <code>FETCHUP_DATABASE_URL</code>
            </dt>
            <dd>
              <p>Paste the address of your database.</p>
              <NewDatabase />
            </dd>
          </div>
        </dl>
      </Step>
      <Step title="Click Deploy Blueprint">
        <p>The first build takes a minute or two.</p>
      </Step>
      <Step title="Copy your access key">
        <p>
          Open the new service, <strong>{region.service}</strong>, and go to its{' '}
          <strong>Environment</strong> page. Copy the value of <code>FETCHUP_KEY</code>, which
          Render made up for you, and save it in your password manager.
        </p>
      </Step>
      <Step title="Open your list">
        <p>
          The address is on the service's page and ends in <code>.onrender.com</code>. Open
          it, paste the key and sign in. The browser stays signed in for 30 days.
        </p>
      </Step>
    </Steps>
  )
}
