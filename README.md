# Sync

A two-player guessing game played on WhatsApp. One person texts **play**, picks a deck and forwards a join link. Both
players get the same question: they answer for themselves, then guess the other's answer. Every third round is a
**Snap** round: the first reply after **GO** wins. A live web page shows the scoreboard as it happens.

It doubles as a test app for hosting platforms (built to try Rimbra): every tap is a webhook, a database transaction,
a queued outgoing message and a live push to the browser.

## How it fits together

```
WhatsApp ──webhook──▶ Sync server (Go) ──▶ Postgres ◀── workers ──▶ WhatsApp Cloud API
                          │                    │
                    serves the site       LISTEN/NOTIFY
                          ▼                    ▼
                   browser  ◀────── Server-Sent Events  (/r/CODE live room)
```

Everything ships as **one app**: the website is exported as plain files and the Go server serves them next to the
API, from one Docker image (`Dockerfile` at the root). One address, one process, one database.

- **`api/`** — Go service.
  - `internal/game`: the rules. Pure functions, no I/O; easy to test.
  - `internal/store`: Postgres. Each move locks the room row, so two players tapping at the same moment are applied in
    order. Outgoing messages and timers are written in the same transaction (an outbox), so nothing is lost if the
    process restarts.
  - `internal/wa`: webhook signature checks, webhook parsing, Cloud API sending.
  - `internal/server`: HTTP routes, the sender and timer workers, the live-update hub.
- **`web/`** — Next.js site, exported as static files: landing page, live room at `/r/CODE`, and the two-phone
  simulator at `/play`. The Go server answers every `/r/CODE` with the one live-room page.
- **`tools/ink/`** — the Python scripts that draw the ink illustrations in `web/public/ink/`.

### Game rules (in `api/internal/game`)

- 8 rounds. Rounds 3 and 6 are Snap rounds.
- Read Me rounds: correct guess **+2**, same answer **+1 each**. "Who" questions (Me / You) compare the person, so
  "Me" from one player and "You" from the other count as the same answer.
- Snap: a random 2–6 s wait, then GO. Each player's time starts when WhatsApp reports GO **delivered to their phone**,
  so a slow network on one side doesn't lose that player the round. Replying before GO is a false start.
- Send **stop** at any time to end a game.

## Run it locally (no WhatsApp needed)

Requirements: Go 1.26, Node 24, Docker.

```sh
docker compose up --build
```

Then open <http://localhost:8080/play>. Two phones appear: send **play** as Tolu, pick a deck, then tap
"Tap as Dami to join" and play both sides. The live room link appears in the chat.

Or run the parts separately:

```sh
# database
docker run -d --name sync-game-db -e POSTGRES_USER=sync -e POSTGRES_PASSWORD=sync -e POSTGRES_DB=sync \
  -p 127.0.0.1:55433:5432 postgres:18-alpine
docker exec sync-game-db createdb -U sync sync_test   # separate database for the tests

# server (API + workers)
cd api
DATABASE_URL="postgres://sync:sync@127.0.0.1:55433/sync?sslmode=disable" DEV_SIMULATOR=1 go run ./cmd/api

# website with hot reload on http://localhost:3000 (forwards /api to the server above)
cd web
npm install
npm run dev
```

To serve the built site from the Go server instead, run `npm run build` in `web/` and start the server with
`WEB_DIR=../web/out`.

### Tests

```sh
cd api
go test ./...                                   # rules, webhook parsing
SYNC_TEST_DATABASE_URL="postgres://sync:sync@127.0.0.1:55433/sync_test?sslmode=disable" go test ./...   # + full flows on Postgres
```

The database tests empty Sync's tables first, so point them at a throwaway database.

## Connecting real WhatsApp

1. In Meta for Developers, create an app with the WhatsApp product and a phone number.
2. Set these on the app (see `.env.example`): `WA_PHONE_NUMBER_ID`, `WA_TOKEN` (a permanent system-user token),
   `WA_APP_SECRET`, `WA_VERIFY_TOKEN` (any string you choose), `WA_BOT_NUMBER` (digits only), `WEB_URL`.
   Leave `DEV_SIMULATOR` unset.
3. Webhook URL: `https://<app address>/webhook/whatsapp`, verify token = `WA_VERIFY_TOKEN`. Subscribe to **messages**.
4. Set `NEXT_PUBLIC_WA_NUMBER` too (used when the site is built) so the "Play" buttons open WhatsApp. Without it they
   open the simulator.

Players start by messaging the bot first, so every reply happens inside WhatsApp's 24-hour service window and no
message templates are needed.

## Deploying to Rimbra

Sync fits Rimbra's free plan: **one Application and one Database**.

| Rimbra | Settings |
|---|---|
| Database | PostgreSQL. Connect it to the app and Rimbra sets `DATABASE_URL`. Tables are created on start. |
| Application | This repository, root folder. Rimbra builds the root `Dockerfile` (arm64) and sets `PORT`. Health check `/healthz`. |
| Variables | `WEB_URL` = the app's address (used in links sent on WhatsApp). `DEV_SIMULATOR=1` until WhatsApp is connected, or the WhatsApp variables above. |

Notes:

- The server runs its message sender and Snap timers itself, so it should run as **one always-on instance**. More
  instances are safe (queue rows are claimed with `SKIP LOCKED`); scale-to-zero would delay Snap timers.
- Rimbra's own WhatsApp API links a number like WhatsApp Web and sends text and media only. Sync needs reply buttons,
  so it uses Meta's Cloud API.
- Later, the outbox and timer workers are the natural pieces to move onto Rimbra Queues and Functions.

## What the live room shows

`/r/CODE` shows first names, scores, the current question (never the answers until the reveal), round history, Snap
times and the server time for the last move (webhook received → saved). Phone numbers never leave the API.
