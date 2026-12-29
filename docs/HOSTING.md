# Hosting the web version

The web version is your list on a server on the internet. You can open it on a phone or any computer, also while your own is off, and connect agents that don't run on your computer, such as Claude on the web.

It is for one person. Whoever has the access key can read, change and delete the whole list.

- [Before you start](#before-you-start)
- [Deploy on Render](#deploy-on-render)
- [Use it in the app](#use-it-in-the-app)
- [Connect agents](#connect-agents)
- [Update it](#update-it)
- [Change the database](#change-the-database)
- [Change the access key](#change-the-access-key)
- [If something doesn't work](#if-something-doesnt-work)
- [On another host](#on-another-host)

## Before you start

You need the address of an online Postgres database, and a [Render](https://render.com) account. Render's free plan is enough.

- **If the Fetchup app already keeps your list online**, use the same database. You then see the same list everywhere.
- **If not**, create a project on [Neon](https://neon.com), for example. An empty database is fine.

On Neon, click **Connect** in your project, show the password and copy the address. It looks like `postgresql://user:password@host/name`. It holds your password, so keep it out of chats, issues and screenshots.

To try it without risk, use a copy of your list first. On Neon that is a new branch, which has an address of its own.

## Deploy on Render

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/niranjangirhe/fetchup)

1. Click the button and sign in to Render.
2. Fill in the form, then click **Deploy Blueprint**. The first build takes a minute or two.

   | Field | What to put there |
   |---|---|
   | **Blueprint Name** | Any name, for example `fetchup`. Only you see it. |
   | **Branch** | Leave `main`. |
   | **Blueprint Path** | The file of your [region](#regions). Empty means `render.yaml`, which is Singapore. |
   | **Specified configurations**, the value of `FETCHUP_DATABASE_URL` | Paste the database address. |

3. Open the new service, `fetchup-web` (outside Singapore, `fetchup-web-<region>`), in Render's dashboard. Its page shows the public address, which ends in `.onrender.com`.
4. On its **Environment** page, copy the value of `FETCHUP_KEY`. Render made it up for you. Save it in your password manager.
5. Open the public address and sign in with that key. The browser stays signed in for 30 days.

### Regions

Choose the region nearest to your database. A service can't move to another region later: you would deploy a new one and delete the old one.

| Region | Blueprint Path |
|---|---|
| Singapore | `render.yaml` |
| Frankfurt, Germany | `infra/frankfurt/render.yaml` |
| Virginia, US East | `infra/virginia/render.yaml` |
| Ohio, US East | `infra/ohio/render.yaml` |
| Oregon, US West | `infra/oregon/render.yaml` |

### From a terminal

The same with [Render's CLI](https://render.com/docs/cli) (on Windows: `winget install render.cli`). Sign in, which opens your browser:

```sh
render login
```

Choose your workspace:

```sh
render workspace set
```

Make a plan:

```sh
render blueprints create --repo https://github.com/niranjangirhe/fetchup --auto-sync=false
```

For a region other than Singapore, add its file, for example `--path infra/frankfurt/render.yaml`.

This doesn't start anything yet. It names a file on your computer with an empty `value` for `FETCHUP_DATABASE_URL`, and the ID of the plan, `exs-…`. Put the address between the quotes, save the file, and deploy:

```sh
render blueprints approve exs-…
```

This also deletes the file. Go on with step 3 above.

### What the free plan means

- After 15 minutes without visitors the server sleeps. The next visit takes about a minute.
- Render may restart it at any time. Nothing is lost, as the list is in your database.

## Use it in the app

The Fetchup app on a Mac or PC can use the list of your web version:

1. Open **Settings › Your List** and choose **Set Up…**. During the first setup, choose **I already have a list online**.
2. Enter the public address, `https://<your-service>.onrender.com`, and the access key.
3. Choose **Connect**. If the server was asleep, this takes about a minute. The app then asks whether to bring your to-dos along.

The app keeps a copy of the list on the computer. So it opens at once and works without a connection, and what you change is sent in the background. The agents on that computer need nothing new.

The app can also use the database directly, with its `postgresql://` address. Both show the same list. With the web version, a computer needs only the access key and not the password of your database.

## Connect agents

Agents use the public address with `/mcp` at the end, and the access key as a bearer token. On a computer with the Fetchup app you don't need this: setup has connected the agents there, and they would see every tool twice.

**Claude on the web**

1. Open [claude.ai/customize/connectors](https://claude.ai/customize/connectors) and choose **Add › Add custom connector**.
2. Enter `https://<your-service>.onrender.com/mcp`.
3. As the sign-in method choose **API key**, paste the access key, and set **Send as** to **Authorization: Bearer**.
4. Add it, then click **Connect**.

**Claude Code**

```sh
claude mcp add --transport http --scope user fetchup https://<your-service>.onrender.com/mcp --header "Authorization: Bearer <your key>"
```

**Codex**: put the key in an environment variable `FETCHUP_KEY`, and this in `config.toml`:

```toml
[mcp_servers.fetchup]
url = "https://<your-service>.onrender.com/mcp"
bearer_token_env_var = "FETCHUP_KEY"
```

**ChatGPT** can't connect at the moment. For its own connectors it offers OAuth or no sign-in, and Fetchup has neither.

## Update it

New versions of Fetchup don't change your server by themselves. Update the apps on your computers first, then choose **Manual Deploy** on the service's page, or run:

```sh
render deploys create <service-id>
```

The server and the apps have to agree on how the list is stored. The server never upgrades a list by itself, because that would lock out apps that are older. If the two don't match, the server says that it can't open the database, or the app says that the server runs an older version.

One thing does change without you: if you used the button, Render applies later changes to your region's file, such as `render.yaml`, which has the service's settings. You can turn that off in the settings of the Blueprint.

## Change the database

Do this to use another database, or when its password has changed:

1. Open the service in Render's dashboard and go to its **Environment** page.
2. Replace the value of `FETCHUP_DATABASE_URL` with the new address.
3. Choose **Save and deploy**.

If the app on your computers uses the database directly, change the address there too, in **Settings › Your List**. [Without the app](WITHOUT-THE-APP.md#use-an-online-list), use `todo config set database online --stdin`.

Another database is another list. To-dos don't move along by themselves; `todo copy` copies them.

## Change the access key

On the **Environment** page, replace the value of `FETCHUP_KEY` with random text of at least 32 characters, and choose **Save and deploy**. Every browser is signed out, and agents need the new key. So does the app, if it uses the web version: **Settings › Your List › Change…**. What you changed there meanwhile waits and is sent afterwards.

## Stop using it

Delete the service in its settings on Render. Your list stays in your database.

## If something doesn't work

| What you see | What to do |
|---|---|
| The page takes a minute to load, or an agent can't connect the first time | The server was asleep. Open the page, wait for the list, then try again. |
| "Fetchup can't open your list" or "Can't reach your list" | The **Logs** page on Render says why. Most often the database password has changed, or the app on your computer has another version. |
| The deploy fails, or the server stops right away | The log names the setting that is missing or wrong. |
| "That isn't the access key" | Copy `FETCHUP_KEY` again, all of it. |
| Claude says that the key or the address may be wrong | The address must end in `/mcp`. Then check the key and **Send as**. |

## On another host

Any host that runs a container and puts HTTPS in front of it will do. Build the [`Dockerfile`](../Dockerfile), or run `todo online`. Without HTTPS browsers don't keep the sign-in. The server writes nothing to its disk, and `/health` answers without waking the database.

The settings are environment variables:

| Name | Needed | What it is |
|---|---|---|
| `FETCHUP_DATABASE_URL` | yes | The address of the database |
| `FETCHUP_KEY` | yes | The access key: random text of at least 32 characters |
| `FETCHUP_URL` | no | The public address. Agents get the icon from there. On Render it is known without this. |
| `FETCHUP_USER_NAME` | no | The name on changes you make on the page. Default: `me` |
| `PORT` | no | Default: 47821. Many hosts set it. |
