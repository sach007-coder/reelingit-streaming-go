# ReelingIt

Movie discovery app: Go standard library backend, vanilla JS frontend, PostgreSQL. All 10 planned phases are done.
`README.md` has the architecture, setup and API. `docs/COURSE.md` (local only, not in git) is the original course guide: use it for background only, its code has known bugs.

## Commands

```
docker compose up -d --wait   # database on port 5433
go run ./import               # load movies, once, into an empty database
go run .                      # http://localhost:9835
go vet ./... && go test ./... # SQL and route tests need the database
```

Never run `docker compose down -v` without asking: it deletes the user's accounts and data.

## Rules

- No frameworks and no new libraries unless essential. Explain why if one is needed.
- Never commit `.env`, `import/database-dump.sql` or `docs/COURSE.md`. Add new settings to `.env.example`.
- Keep `README.md` in step with features and endpoints.
- The owner is learning: explain important changes in 1-2 lines they could use in an interview.

## Backend conventions

- SQL lives only in `data/`. Use `queryAll` for lists: it returns `[]`, never `null`.
- Handlers depend on the interfaces in `data/interfaces.go`. Handler tests use fakes, `data/` tests use the real database and delete what they create.
- New routes go in `newRouter` in `main.go`, and into the table in `main_test.go`. Account routes need `RequireLogin`; get the user with `userID(r)`, never from the request.
- Errors go to the user as short plain text. Details go to `movies.log`, without emails, passwords or tokens.
- Most movie columns can be NULL, so they are pointers in `models.Movie`.

## Frontend conventions

- One Web Component per file in `public/components/`. Pages are listed in `services/Routes.js`.
- All API calls go through `services/API.js`. Use `fetchLoggedIn` for account data.
- Put data into the page with `textContent` or properties, never `innerHTML`.
- Internal links need `class="navlink"` to go through the router.
- New JS files must be listed in `public/sw.js`. A test checks this.
- `public/index.html` is a Go template, loaded at startup: restart the server after editing it. The movie markup is shared by server and browser. Genre and cast items are also built in `MovieDetailsPage.js`, so change both.
- The service worker must never store `/api/account` or `/api/passkey`.

## Gotchas

- Passkeys are tied to `localhost` and the port in `address` in `main.go`.
- `shortcut:` comments mark known limits and when to fix them.
