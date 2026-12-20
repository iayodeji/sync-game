# Rep Your Uni

Which Nigerian university is smartest? Settle it.

Pick your school and you're matched with a student from **another** university for five objective questions, 30 seconds
each, the kind you can work out by hand. Faster right answers score more. Every win moves your university up the table and every loss moves your rival
up. Every pair of schools builds its own head-to-head record ("UI vs UNILAG: 52–48").

Live at **https://sync-game.rimbra.live** (hosted on Rimbra).

## How a match works

1. You pick a university and a category (Mixed, Arts, Sciences, Engineering, GES, Finance).
2. The server looks for someone from a **different** uni waiting in the same category. If one is there, you play live
   against them on the same five questions.
3. If nobody joins within 8 seconds, you play against a **ghost**: the recorded answers of a real player from
   another university, revealed step by step as you answer. If there are no ghosts yet, you play solo and your run
   becomes the next player's ghost.
4. After the match you can send a **challenge link** (`/c/RUN`). A friend plays the same five questions against your
   answers, and it counts for both universities.
5. **Play a friend** opens a private room (`/p/MATCH`): send the link and the match starts live when your friend joins.

**Invites:** every player has a public invite code (`/?ref=CODE`). New players who join through a player's invite,
room or challenge link count as that player's recruits, and each uni's player count ("squad") shows on the table.
The invite code is separate from the player's login cookie, so sharing it gives nothing away.

Scoring: a right answer is 50 points plus up to 50 for speed. The server times every question itself, so answers
after 30 s (plus a 1.5 s network allowance) score nothing. Ratings use Elo (start 1500, K = 24) and change only when
two different universities play. Every uni that has played is on the table.

The home page also shows the Federal Government's official 2026 university ranking (top 10, by NiTERAC), from
`web/lib/official.ts`, with its source.

## Code

```
api/                       Go server: API, live updates and the website
  cmd/api/                 entry point
  internal/quiz/           rules: universities, question bank (questions.json), scoring, Elo
  internal/store/          Postgres: players, matches, runs, ratings, rivalries
  internal/server/         HTTP API, Server-Sent Events, serves web/out
web/                       Next.js site, exported as static files
  app/                     / home · /play match · /m/ID result · /c/RUN challenge · /u/ID uni · /vs/X/Y rivalry
tools/ink/                 Python scripts that draw the ink illustrations in web/public/ink/
Dockerfile                 builds the site and the server into one image
```

Each change to a match locks its row in Postgres, so two players answering at the same moment can't clash.
Live updates use Postgres `LISTEN/NOTIFY`, so they work across several server instances.

### Adding questions

Add entries to `api/internal/quiz/questions.json`, with the correct answer **first** in `a` (options are shuffled per
match): `{"c": "sciences", "q": "…", "a": ["right", "wrong", "wrong", "wrong"]}`. Categories: `arts`, `sciences`,
`eng`, `ges`, `fin`. Questions should be objective and solvable by hand in under 30 seconds. Keep facts that won't go
stale, and run `go test ./...` to check the bank.

### Adding universities

Add a line to `api/internal/quiz/unis.go`. The `id` becomes the address (`/u/id`), so never change an existing one.

## Run it locally

Requirements: Go 1.26, Node 24, Docker.

```sh
docker compose up --build        # then open http://localhost:8080
```

Or run the parts separately:

```sh
# database
docker run -d --name sync-game-db -e POSTGRES_USER=sync -e POSTGRES_PASSWORD=sync -e POSTGRES_DB=sync \
  -p 127.0.0.1:55433:5432 postgres:16-alpine
docker exec sync-game-db createdb -U sync sync_test   # separate database for the tests

# server
cd api && DATABASE_URL="postgres://sync:sync@127.0.0.1:55433/sync?sslmode=disable" go run ./cmd/api

# website with hot reload on http://localhost:3000 (forwards /api to the server above)
cd web && npm install && npm run dev
```

### Tests

```sh
cd api
SYNC_TEST_DATABASE_URL="postgres://sync:sync@127.0.0.1:55433/sync_test?sslmode=disable" go test ./...
```

The database tests empty the game's tables first, so point them at a throwaway database.

## Deploying (Rimbra)

One Application and one Database, so it fits the free plan.

| Rimbra | Settings |
|---|---|
| Database | PostgreSQL, connected to the app (Rimbra sets `DATABASE_URL`). Tables are created on start. |
| Application | This repository, root folder. Rimbra builds the root `Dockerfile` (arm64) and sets `PORT`. Health check `/healthz`. |

Every push to `main` redeploys.

The repository is still named `sync-game` because it started as Sync, a WhatsApp guessing game. That version is in
the git history.
