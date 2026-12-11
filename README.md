# rss-aggregator

A small backend that pulls RSS feeds on a schedule, stores the posts, and hands them
back out over a JSON API. Built in Go, backed by Postgres.

The idea is simple: you follow a handful of feeds, a background worker polls them every
so often, and you get a single endpoint with all the latest posts from the feeds you
actually care about instead of opening twenty tabs.

## How it works

- You create a user, which gives you back an API key.
- Feeds get registered (anyone can register a feed, it's shared), and you follow the
  ones you want.
- A scraper runs in a goroutine on a ticker. Each tick it grabs the next batch of
  feeds that are due, fans them out across a configurable number of goroutines, parses
  the XML and inserts new items. Duplicate posts (same URL) are silently skipped, so
  re-fetching a feed doesn't blow up on the unique constraint.
- `GET /v1/posts` returns the posts from every feed you follow, newest first, limited
  to 10 for now.

## Endpoints

All routes are under `/v1`. Anything marked * needs an `Authorization: ApiKey <key>`
header.

| Method | Path                          | Description                        |
|--------|-------------------------------|------------------------------------|
| GET    | `/healthz`                    | liveness check                     |
| GET    | `/error`                      | returns a 500, for testing         |
| POST   | `/users`                      | create a user, returns api key     |
| GET    | `/users` *                  | get the current user               |
| POST   | `/feeds` *                   | register a feed                    |
| GET    | `/feeds`                      | list all feeds                     |
| POST   | `/feed_follows` *            | follow a feed (`{ "feed_id": .. }`)|
| GET    | `/feed_follows` *            | list feeds you follow              |
| DELETE | `/feed_follows/{feedFollowID}` * | unfollow                        |
| GET    | `/posts` *                   | posts from feeds you follow        |

## Stack

- Go + [chi](https://github.com/go-chi/chi) for routing, with cors middleware
- Postgres
- [sqlc](https://sqlc.dev/) queries live in `sql/queries`, schema in `sql/schema`,
  generated code goes to `internal/database`. If you change a query, re-run
  `sqlc generate`.
- [goose](https://github.com/pressly/goose) for migrations — everything in `sql/schema`
  is a goose migration file
- `godotenv` for config

## Running it

Needs Go, Docker and [goose](https://github.com/pressly/goose)
(`go install github.com/pressly/goose/v3/cmd/goose@latest`) for the migrations.

1. Bring up Postgres (and pgAdmin, if you want it):

   ```sh
   docker compose up -d
   ```

   Postgres is on `5432` (`postgres`/`password`, db `rssaggdb`), pgAdmin on
   `http://localhost:5050` (`admin@example.com`/`password`).

   You would need to create a new database in pdAdmin if in case you want to write your own queries or play around with the database

2. Create `.env` in the project root:

   ```
   PORT=8080
   DB_URL=postgres://postgres:password@localhost:5432/rssaggdb?sslmode=disable
   CONCURRENCY=5
   TIME_BTW_REQS=60
   ```

   `CONCURRENCY` is how many feeds get scraped in parallel per tick, `TIME_BTW_REQS`
   is the seconds between ticks.

3. Run the migrations with goose:

   ```sh
   goose -dir sql/schema postgres "$DB_URL" up
   ```

   `goose ... down` rolls back the last one if you need it.

4. Run it:

   ```sh
   go build && ./rss-aggregator
   ```

   Server starts on whatever `PORT` you set.

## Try it

```sh
# create a user
curl -X POST localhost:8080/v1/users -d '{"name": "harish"}'
# -> { "api_key": "..." }

# register a feed and follow it
curl -X POST localhost:8080/v1/feeds \
  -H "Authorization: ApiKey YOUR_KEY" \
  -d '{"name": "Hacker News", "url": "https://hnrss.org/frontpage"}'

curl -X POST localhost:8080/v1/feed_follows \
  -H "Authorization: ApiKey YOUR_KEY" \
  -d '{"feed_id": "FEED_UUID"}'

# wait for the scraper to do a pass, then
curl localhost:8080/v1/posts -H "Authorization: ApiKey YOUR_KEY"
```

## Notes / still to do

- Post limit is hardcoded at 10, no pagination yet.
- Auth is just an API key, no passwords or tokens.
- Feed scraping has no backoff - if a feed 500s every tick it just keeps trying.
