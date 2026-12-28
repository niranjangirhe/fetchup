import { Link } from '../Link'
import { guidePath } from '../routes'
import { Check, Checks, Command, Step, Steps, Tip, type Section } from './parts'

export const sections: Section[] = [
  {
    id: 'what',
    title: 'what you get',
    body: (
      <>
        <p>
          On Linux, or on a Mac where you don't want the app, you can run Fetchup from its source
          code. You use your list in the browser, and your agents connect to it as they do with
          the app.
        </p>
        <p>
          What only the apps have: the menu bar or tray panel, Quick Add from anywhere, and
          notifications.
        </p>
        <Tip title="not next to the Mac app">
          <p>Don't install both on one Mac. They would share one list and one server.</p>
        </Tip>
      </>
    ),
  },
  {
    id: 'install',
    title: 'build and install it',
    body: (
      <>
        <p>There is no ready-made download for this yet, so you build it. You need:</p>
        <Checks>
          <Check>
            Git and <code>make</code>
          </Check>
          <Check>
            <a href="https://go.dev/dl/">Go</a> 1.27 or later
          </Check>
          <Check>
            <a href="https://nodejs.org">Node</a> 22.12 or later
          </Check>
        </Checks>
        <Steps>
          <Step title="Get the code">
            <Command>git clone https://github.com/niranjangirhe/fetchup.git</Command>
          </Step>
          <Step title="Go into its folder">
            <Command>cd fetchup</Command>
          </Step>
          <Step title="Build and install it">
            <p>
              This puts the <code>todo</code> command in <code>~/.local/bin</code>. Its database
              comes with it.
            </p>
            <Command>make install</Command>
          </Step>
          <Step title="Open your list">
            <p>Your browser opens, already signed in.</p>
            <Command>todo open</Command>
          </Step>
        </Steps>
        <Tip title="todo isn't found?">
          <p>
            Add <code>~/.local/bin</code> to your <code>PATH</code> and open a new terminal.
          </p>
        </Tip>
      </>
    ),
  },
  {
    id: 'agents',
    title: 'connect your agents',
    body: (
      <>
        <p>
          This connects the ones you have installed, out of Claude Code, Claude Chat, Codex, Antigravity and
          Antigravity IDE:
        </p>
        <Command>todo setup all</Command>
        <p>
          Restart them afterwards. Agents look for new connections when they start. To see which
          ones are connected:
        </p>
        <Command>todo setup --status</Command>
        <p>
          For any other agent that supports MCP, add a server to its settings that runs this. The
          name is up to you, and shows who wrote what on your list.
        </p>
        <Command>todo mcp --agent my-agent</Command>
        <p>
          Now you can <Link to={guidePath('good-to-dos')}>save your first plan</Link>.
        </p>
      </>
    ),
  },
  {
    id: 'postgres',
    title: 'use your own Postgres',
    body: (
      <>
        <p>
          At first your list is in a private database on your computer, and there is nothing to
          set up. To use it on several computers, keep it in an online Postgres database that you
          own, for example from <a href="https://neon.com">Neon</a> or Supabase.
        </p>
        <Steps>
          <Step title="Test the address">
            <p>This changes nothing. It only checks that the database can be used.</p>
            <Command>todo config test database online --stdin</Command>
            <p>
              The command waits for the address. Paste it, press <kbd>Enter</kbd>, then{' '}
              <kbd>Ctrl+D</kbd>. This way your password doesn't end up in your shell's history.
            </p>
          </Step>
          <Step title="Use it">
            <p>Paste the address again in the same way.</p>
            <Command>todo config set database online --stdin</Command>
          </Step>
          <Step title="Bring your to-dos along">
            <p>The online list is a new one. This copies your to-dos into it:</p>
            <Command>todo copy --from local</Command>
          </Step>
        </Steps>
        <p>
          Got a new address or password? Do the second step again. To go back to the list on your
          computer:
        </p>
        <Command>todo config set database local</Command>
        <p>
          More about it: <Link to={guidePath('online-list')}>one list on all your computers</Link>.
        </p>
      </>
    ),
  },
  {
    id: 'care',
    title: 'update it, stop it, remove it',
    body: (
      <>
        <h3>Update</h3>
        <p>
          It doesn't update itself. In the <code>fetchup</code> folder, get the new version and
          install it:
        </p>
        <Command>git pull && make install</Command>
        <p>
          The next <code>todo open</code> starts it. If several computers share an online list,
          update all of them.
        </p>
        <h3>Stop</h3>
        <p>
          The server starts when you run <code>todo open</code> or when an agent needs it, not
          when you log in. To stop it:
        </p>
        <Command>todo server stop</Command>
        <h3>Remove</h3>
        <p>This disconnects your agents and keeps your to-dos:</p>
        <Command>todo uninstall</Command>
        <p>Then delete the program:</p>
        <Command>rm -rf ~/.local/bin/todo ~/.local/lib/fetchup</Command>
      </>
    ),
  },
  {
    id: 'anywhere',
    title: 'your list on your phone',
    body: (
      <p>
        This list is only on your computer, and only programs on it can reach it. To open it on a
        phone or use it in Claude on the web, <Link to={guidePath('host-it-yourself')}>host the web version</Link>.
      </p>
    ),
  },
]
