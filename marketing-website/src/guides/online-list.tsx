import { Link } from '../Link'
import { guidePath } from '../routes'
import { Check, Checks, NewDatabase, Shot, Step, Steps, Tip, type Section } from './parts'

export const sections: Section[] = [
  {
    id: 'how',
    title: 'how it works',
    body: (
      <>
        <p>
          Normally your list lives on one computer. To use it on a second one, you put it online,
          in a place that you own. Every computer then uses the same list, and a to-do you save on
          your Mac is on your Windows PC a moment later.
        </p>
        <p>
          There is no Fetchup account and no Fetchup cloud. The place is yours, with a provider you
          choose, and the apps talk to it directly.
        </p>
      </>
    ),
  },
  {
    id: 'need',
    title: 'what you need',
    body: (
      <>
        <p>Fetchup on each computer, and the address of one of these:</p>
        <Checks>
          <Check>
            <strong>An online Postgres database.</strong> Neon and Supabase are two providers. Any
            Postgres you can reach over the internet works, including one you host yourself. Your
            provider shows the address, also called a connection string. It starts with{' '}
            <code>postgresql://</code>.
          </Check>
          <Check>
            <strong>Your own web version of Fetchup.</strong> If you{' '}
            <Link to={guidePath('host-it-yourself')}>host one</Link>, you need its address, which
            starts with <code>https://</code>, and your access key. You then have the list on your
            phone too.
          </Check>
        </Checks>
        <p>Not sure which? Start with a database. You can add the web version to it later.</p>
        <Tip title="on Supabase">
          <p>
            Copy the <strong>Session pooler</strong> address. The direct address only works on
            some networks, and the transaction pooler doesn't deliver live changes.
          </p>
        </Tip>
      </>
    ),
  },
  {
    id: 'first',
    title: 'set it up on your first computer',
    body: (
      <>
        <Steps>
          <Step title="Open Settings › Your List">
            <p>
              Choose <strong>Set Up…</strong> next to “Use it on other devices too”.
            </p>
          </Step>
          <Step title="Paste the address">
            <p>
              For a database, paste the whole address, password included. For your web version, the
              app also asks for the access key.
            </p>
            <NewDatabase />
          </Step>
          <Step title="Press Connect">
            <p>
              The app checks the address first, and nothing changes yet. A free server that was
              asleep needs about a minute to answer.
            </p>
          </Step>
          <Step title="Bring your to-dos along">
            <p>
              The app asks whether to copy the to-dos on this computer to the online list. Then it
              switches.
            </p>
          </Step>
        </Steps>
        <Shot
          file="windows-connect-list.webp"
          width={940}
          height={560}
          alt="The question for the address of an online list, over the Your list page in Settings. It has an address that ends in onrender.com and an access key."
          caption="Settings › Your list, here on Windows"
        />
      </>
    ),
  },
  {
    id: 'others',
    title: 'add your other computers',
    body: (
      <>
        <p>
          Do the same on each one, with the same address. On a new computer, choose{' '}
          <strong>I already have a list online</strong> during setup. If that computer already has
          to-dos of its own, you can bring those along too. Only to-dos that aren't in the online
          list yet are copied, so nothing appears twice.
        </p>
        <p>
          Your agents need nothing new. They are connected to the app on each computer, and the
          app now reads the online list.
        </p>
      </>
    ),
  },
  {
    id: 'know',
    title: 'good to know',
    body: (
      <>
        <dl className="defs">
          <div>
            <dt>It works offline too</dt>
            <dd>
              Each computer keeps a copy of the online list, so it is fast and works without a
              connection. What you change is sent once you are online again. A computer needs the
              internet only the first time, to get its copy.
            </dd>
          </div>
          <div>
            <dt>Two computers can change the same to-do</dt>
            <dd>
              Different changes are both kept. If both change the same thing, the change that gets
              online later counts. If one deletes a to-do that the other changed, the app offers to
              restore it.
            </dd>
          </div>
          <div>
            <dt>Switching never deletes anything</dt>
            <dd>
              The list on your computer stays where it is. To go back, choose{' '}
              <strong>Switch…</strong> in the same place.
            </dd>
          </div>
          <div>
            <dt>Copying happens once</dt>
            <dd>
              Bringing to-dos along is a one-time copy. It doesn't keep two lists in step
              afterwards.
            </dd>
          </div>
          <div>
            <dt>Changes show up by themselves</dt>
            <dd>
              While you use the list, changes from your other computers appear live. Some
              databases and servers go to sleep after some quiet minutes. Then you see what changed when you
              come back to the list.
            </dd>
          </div>
          <div>
            <dt>The connection is always encrypted</dt>
            <dd>The address, with its password or key, is kept in a file only you can read.</dd>
          </div>
          <div>
            <dt>It is for one person</dt>
            <dd>
              Anyone who has the address with its password or key can read and change the whole list.
              Use it for your own computers, and don't share it. Lists for teams are not there yet.
            </dd>
          </div>
        </dl>
      </>
    ),
  },
  {
    id: 'terminal',
    title: 'the same from a terminal',
    body: (
      <>
        <p>
          Everything above also works with the <code>todo</code> command. It reads the address
          from standard input, so the password doesn't end up in your shell's history.
        </p>
        <pre className="code">
          <code>
            {'todo config test database online --stdin   # changes nothing\n'}
            {'todo config set database online --stdin    # tests, saves, restarts\n'}
            {'todo copy --from local --dry-run           # what would be copied\n'}
            {'todo copy --from local\n'}
            {'todo sync                                  # sync right away\n'}
            {'todo config set database local             # back to this computer'}
          </code>
        </pre>
      </>
    ),
  },
]
