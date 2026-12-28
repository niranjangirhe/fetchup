# Fetchup without the app

On a Mac or Linux you can run Fetchup without the desktop app and use the list in your browser. What only the apps have: the menu bar or tray panel, Quick Add from anywhere, and desktop notifications.

- [Install](#install)
- [Connect your agents](#connect-your-agents)
- [Use an online list](#use-an-online-list)
- [Start, stop and update](#start-stop-and-update)
- [Remove it](#remove-it)

Don't install this next to the Mac app: they would share one list and one server.

## Install

There is no ready-made download for this yet, so you build it yourself. You need Git, `make`, [Go](https://go.dev/dl/) 1.27 or later and [Node](https://nodejs.org) 22.12 or later.

1. Get the code:

   ```sh
   git clone https://github.com/niranjangirhe/fetchup.git
   ```

2. Go into its folder:

   ```sh
   cd fetchup
   ```

3. Build and install it. This puts `todo` in `~/.local/bin`, and its own Postgres in `~/.local/lib/fetchup`:

   ```sh
   make install
   ```

4. Open your list in the browser:

   ```sh
   todo open
   ```

   If `todo` isn't found, add `~/.local/bin` to your `PATH`.

## Connect your agents

Connect all the agents you have installed, out of Claude Code, Claude Chat (in the Claude desktop app), Codex, Antigravity and Antigravity IDE:

```sh
todo setup all
```

Or only one of them. The names are `claude-code`, `claude-desktop` (Claude Chat), `codex`, `antigravity` and `antigravity-ide`:

```sh
todo setup claude-code
```

Quit the agent and open it again afterwards. Closing its window may not be enough. To see which ones are connected:

```sh
todo setup --status
```

To disconnect one:

```sh
todo setup --remove codex
```

**Another agent** that supports MCP: add a server to its settings that runs this command. The name is up to you, and is shown on what the agent writes.

```sh
todo mcp --agent my-agent
```

Agents that don't run on your computer, such as Claude on the web, can't reach this list. For those, [host the web version](HOSTING.md).

## Use an online list

At first your list is in a private Postgres database on your computer, and there is nothing to set up. To use one list on several computers, put it online. It can be in either of these places:

- **An online Postgres database** that you own, such as [Neon](https://neon.com) or Supabase. Your provider shows the address. It looks like `postgresql://user:password@host/name`.
- **Your own [web version](HOSTING.md) of Fetchup**, if you host one. Write its address and access key like this: `{"address": "https://<your-service>.onrender.com", "password": "<access key>"}`.

Both hold a password or key, so don't share them. Your computer keeps a copy of the list either way, so it also works without a connection.

1. Test the address. This changes nothing:

   ```sh
   todo config test database online --stdin
   ```

   The command waits for the address. Paste it, press Enter, then Ctrl+D. That way it doesn't end up in your shell's history.

2. Use it. Paste the address again in the same way. The server restarts with the new list:

   ```sh
   todo config set database online --stdin
   ```

3. The online list is a separate one. To see which to-dos would be copied there from your computer:

   ```sh
   todo copy --from local --dry-run
   ```

   To copy them:

   ```sh
   todo copy --from local
   ```

**Change the address**, for example after a new password: do step 2 again with the new one.

**Go back** to the list on your computer. The online one stays as it is:

```sh
todo config set database local
```

**Check** which list is in use, and whether it works:

```sh
todo status
```

The README says more about [how an online list works](../README.md#where-your-list-is-kept).

## Start, stop and update

The server doesn't start at login. It starts when you run `todo open` or when an agent needs it. To stop it:

```sh
todo server stop
```

Fetchup doesn't update itself. In the `fetchup` folder, get the new version:

```sh
git pull
```

Build and install it:

```sh
make install
```

The next `todo open` starts the new version. If you share an online list between computers, update all of them.

## Remove it

Disconnect the agents and stop the server. Your to-dos are kept, unless you add `--delete-data`:

```sh
todo uninstall
```

Then delete the program:

```sh
rm -rf ~/.local/bin/todo ~/.local/lib/fetchup
```
