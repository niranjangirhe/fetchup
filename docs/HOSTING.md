# Hosting the web version

`todo online` runs the list in your browser from a server on the internet, so you can open it on a phone or while your computer is off. It is for one person: whoever has the access key can read and change the whole list.

The list has to be in an online Postgres, such as Neon. The server keeps nothing on its own disk.

## Settings

All of them are environment variables.

| Name | Needed | What it is |
|---|---|---|
| `FETCHUP_KEY` | yes | The access key: random text of at least 32 characters. You sign in with it, and agents send it as their bearer token to `/mcp`. Changing it signs every browser out. |
| `FETCHUP_DATABASE_URL` | yes | `postgres://user:password@host/name` |
| `FETCHUP_USER_NAME` | no | The name on changes you make there. Default: `me` |
| `FETCHUP_URL` | no | The public address. On Render it is known without this. |
| `PORT` | no | Default: 47821. Render sets it. |

The server speaks plain HTTP and expects the host to add HTTPS in front of it, as Render does. Without HTTPS browsers don't keep the sign-in.

## On Render

[`render.yaml`](../render.yaml) describes the service, on the free plan. In the Render dashboard choose **New › Blueprint**, pick the repository and paste the database address when it asks. After the first deploy, copy `FETCHUP_KEY` from the service's **Environment** page into your password manager and sign in with it.

- The region is Singapore. Change it in `render.yaml` before the first deploy if your database is elsewhere.
- A free service sleeps after 15 minutes without visitors. The next visit takes about a minute.
- Pushing doesn't deploy. Use **Manual Deploy** in the dashboard or `render deploys create`.

## Versions

The hosted server and the apps on your computers share one database, so they need the same database version. The hosted server never upgrades a list. If the app on your computer has upgraded it, or hasn't yet, the page says that it can't open the database and the log says which side is older. Update your computers first, then deploy.
