import { Link } from '../Link'
import { guidePath } from '../routes'
import { Check, Checks, Command, NewDatabase, Step, Steps, Tip, type Section } from './parts'

const REPO = 'https://github.com/niranjangirhe/fetchup'
const DEPLOY = `https://render.com/deploy?repo=${REPO}`

export const sections: Section[] = [
  {
    id: 'what',
    title: 'what you get',
    body: (
      <>
        <p>
          The apps keep your list on your computers. The web version puts the same list on a small
          server on the internet, with an address and a key that only you have.
        </p>
        <Checks>
          <Check>Open your list on your phone, or in the browser of any computer.</Check>
          <Check>Use it while your own computer is off.</Check>
          <Check>
            Connect agents that don't run on your computer, such as Claude on the web.
          </Check>
        </Checks>
        <p>
          This guide uses Render, because its free plan is enough and there is nothing to install.
          Any other host works too: see <a href="#elsewhere">the end of this guide</a>.
        </p>
      </>
    ),
  },
  {
    id: 'database',
    title: 'get the address of a database',
    body: (
      <>
        <p>
          The web version needs your list in an online Postgres database that you own, for example
          a free one from <a href="https://neon.com">Neon</a>.
        </p>
        <dl className="defs">
          <div>
            <dt>Your list is online already</dt>
            <dd>Use the same database. You then see the same list in the app and on the web.</dd>
          </div>
          <div>
            <dt>Your list is only on your computer</dt>
            <dd>
              <Link to={guidePath('online-list')}>Move it online first</Link>, and use that
              database here.
            </dd>
          </div>
          <div>
            <dt>You don't have a list yet</dt>
            <dd>Create a project on Neon. An empty database is fine.</dd>
          </div>
        </dl>
        <p>
          On Neon, click <strong>Connect</strong> in your project, show the password and copy the
          address. It looks like <code>postgresql://user:password@host/name</code>.
        </p>
        <Tip title="keep it secret">
          <p>
            The address holds your password, and whoever has it can change your whole list. Don't
            paste it into a chat with an agent.
          </p>
        </Tip>
      </>
    ),
  },
  {
    id: 'render',
    title: 'put it on Render',
    body: (
      <>
        <Steps>
          <Step title="Click the button and sign in">
            <p>It opens Render with Fetchup already chosen. A free account is enough.</p>
            <p>
              <a className="btn btn-primary btn-small" href={DEPLOY}>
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
                <dd>Leave it empty.</dd>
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
              Open the new service, <strong>fetchup-web</strong>, and go to its{' '}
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
        <Tip title="far from Singapore?">
          <p>
            The server runs in Singapore. If your database is on the other side of the world, fork{' '}
            <a href={REPO}>the repository</a>, change <code>region</code> in{' '}
            <code>render.yaml</code>, and deploy your fork. The region can't be changed later.
          </p>
        </Tip>
      </>
    ),
  },
  {
    id: 'app',
    title: 'use it in the app',
    body: (
      <>
        <p>
          The Fetchup app on a Mac or PC can use this list too. You need Fetchup 0.7 or later.
        </p>
        <Steps>
          <Step title="Open Settings › Your List">
            <p>
              Choose <strong>Set Up…</strong>. On a new computer, choose{' '}
              <strong>I already have a list online</strong> during setup.
            </p>
          </Step>
          <Step title="Enter the address and your access key">
            <p>
              The address is the one you open in the browser. Then press <strong>Connect</strong>.
            </p>
          </Step>
        </Steps>
        <p>
          The app keeps a copy of the list on your computer. It is fast, works offline, and sends
          your changes in the background. If your app uses the same database already, you can leave
          it as it is: both ways show the same list.
        </p>
      </>
    ),
  },
  {
    id: 'agents',
    title: 'connect your agents',
    body: (
      <>
        <p>
          On a computer with the Fetchup app you can skip this: your agents there are connected
          already. Elsewhere, they need your address with <code>/mcp</code> at the end, and your
          access key.
        </p>
        <h3>Claude on the web</h3>
        <Steps>
          <Step title="Add a custom connector">
            <p>
              Open <a href="https://claude.ai/customize/connectors">Claude's connectors</a> and
              choose <strong>Add</strong>, then <strong>Add custom connector</strong>. Enter this
              address, with your own in place of <code>your-service</code>:
            </p>
            <Command>https://your-service.onrender.com/mcp</Command>
          </Step>
          <Step title="Give it your key">
            <p>
              As the sign-in method choose <strong>API key</strong> and paste your access key. Set{' '}
              <strong>Send as</strong> to <strong>Authorization: Bearer</strong>.
            </p>
          </Step>
          <Step title="Click Connect">
            <p>Then ask in a new chat what is on your Fetchup list.</p>
          </Step>
        </Steps>
        <h3>Claude Code</h3>
        <p>On a computer without the app, run this with your own address and key:</p>
        <Command>
          {
            'claude mcp add --transport http --scope user fetchup https://your-service.onrender.com/mcp --header "Authorization: Bearer YOUR_KEY"'
          }
        </Command>
        <h3>Codex</h3>
        <p>
          Put the key in an environment variable called <code>FETCHUP_KEY</code>, and add this to
          Codex's <code>config.toml</code>:
        </p>
        <Command>
          {
            '[mcp_servers.fetchup]\nurl = "https://your-service.onrender.com/mcp"\nbearer_token_env_var = "FETCHUP_KEY"'
          }
        </Command>
        <p>
          ChatGPT can't connect yet. It wants a kind of sign-in, OAuth, that Fetchup doesn't have.
        </p>
      </>
    ),
  },
  {
    id: 'know',
    title: 'good to know',
    body: (
      <dl className="defs">
        <div>
          <dt>The free server falls asleep</dt>
          <dd>
            After 15 minutes without visitors it stops, and the next visit takes about a minute.
            If an agent can't connect, open the page, wait for your list and try again.
          </dd>
        </div>
        <div>
          <dt>Whoever has the key has your list</dt>
          <dd>
            To lock everyone out, replace <code>FETCHUP_KEY</code> on the{' '}
            <strong>Environment</strong> page with random text of at least 32 characters and choose{' '}
            <strong>Save and deploy</strong>. Your browsers, agents and
            apps then need the new key.
          </dd>
        </div>
        <div>
          <dt>Changing the database</dt>
          <dd>
            Replace <code>FETCHUP_DATABASE_URL</code> on the same page, also after changing the
            database's password. If your apps use the database directly, change it there too, in{' '}
            <strong>Settings › Your List</strong>.
          </dd>
        </div>
        <div>
          <dt>Updates wait for you</dt>
          <dd>
            Update the app on your computers first. Then choose <strong>Manual Deploy</strong> on
            the service's page.
          </dd>
        </div>
        <div>
          <dt>“Fetchup can't open your list”</dt>
          <dd>
            The <strong>Logs</strong> page on Render says why. Most often the database's password
            has changed, or the app on your computer has another version.
          </dd>
        </div>
        <div>
          <dt>Stopping</dt>
          <dd>Delete the service on Render. Your list stays in your database.</dd>
        </div>
      </dl>
    ),
  },
  {
    id: 'elsewhere',
    title: 'on any other host',
    body: (
      <>
        <p>
          Fetchup runs anywhere that can run a container: another cloud, a rented server, or a
          machine at home. It writes nothing to its own disk.
        </p>
        <Steps>
          <Step title="Build the container">
            <p>On a machine with Docker:</p>
            <Command>{`docker build -t fetchup-web ${REPO}.git`}</Command>
          </Step>
          <Step title="Make a key">
            <p>This prints random text to use as your access key:</p>
            <Command>openssl rand -base64 32</Command>
          </Step>
          <Step title="Write down the settings">
            <p>
              Put them in a file called <code>fetchup.env</code> that only you can read. The last
              line is the address you will open in the browser.
            </p>
            <Command>
              {
                'FETCHUP_DATABASE_URL=postgresql://user:password@host/name\nFETCHUP_KEY=your-random-key\nFETCHUP_URL=https://list.example.com'
              }
            </Command>
          </Step>
          <Step title="Start it">
            <Command>
              docker run -d --restart unless-stopped --env-file fetchup.env -p 127.0.0.1:47821:47821 fetchup-web
            </Command>
          </Step>
          <Step title="Put HTTPS in front of it">
            <p>
              Without HTTPS you can't stay signed in. Many hosts add it for you. On a server of
              your own, <a href="https://caddyserver.com">Caddy</a> does it with one command:
            </p>
            <Command>caddy reverse-proxy --from list.example.com --to localhost:47821</Command>
          </Step>
        </Steps>
        <Tip title="if your host runs containers for you">
          <p>
            Give it the <code>Dockerfile</code> in the repository and the same settings. If it
            tells the container which port to use through <code>PORT</code>, Fetchup follows that.
            For its health check, use <code>/health</code>.
          </p>
        </Tip>
        <p>
          All settings are in the{' '}
          <a href={`${REPO}/blob/main/docs/HOSTING.md`}>hosting guide on GitHub</a>.
        </p>
      </>
    ),
  },
]
