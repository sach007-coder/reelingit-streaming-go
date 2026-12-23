# ReelingIt

A movie discovery app: browse and search about 4,800 movies, watch trailers, and keep your own favorites and watchlist.

It has a Go backend and a frontend in plain HTML, CSS and JavaScript, with no web frameworks on either side.

> Based on the Frontend Masters course
> [Build a Fullstack App in Vanilla JS & Go](https://frontendmasters.com/courses/vanilla-js-go/) by Max Firtman.
> The course provided the design, the movie data and the step-by-step guide.
> See [what I changed](#differences-from-the-course).

## Features

- **Browse:** the 10 most popular movies and 20 random picks
- **Search:** by title or description, with a genre filter and four sort orders, all kept in the URL
- **Movie pages:** trailer, score, genres and cast, rendered on the server for the first load
- **Accounts:** register, log in and log out
- **Passkeys:** log in with a fingerprint, face or PIN, without typing an email
- **Favorites and watchlist:** add and remove movies
- **Offline:** installable, and pages you have opened still work without the server

## Tech stack

| Part | Uses |
|---|---|
| Backend | Go standard library: `net/http`, `database/sql`, `html/template` |
| Frontend | Web Components, History API, `<template>`, `<dialog>`, service worker |
| Database | PostgreSQL 16 in Docker |

The Go libraries cover only what the standard library doesn't:

| Library | Why |
|---|---|
| `lib/pq` | PostgreSQL driver |
| `joho/godotenv` | Loads `.env` |
| `golang.org/x/crypto/bcrypt` | Hashes passwords |
| `golang-jwt/jwt` | Signs login tokens |
| `go-webauthn/webauthn` | Verifies passkeys |

## Architecture

```mermaid
flowchart LR
    subgraph Browser
        Router --> Components[Web Components]
        Components --> API[API.js]
        API --> SW[Service worker]
        SW <--> Cache[(Saved pages)]
    end

    subgraph Server[Go server]
        Auth[RequireLogin] --> Handlers
        Pages[Page handler]
        Handlers --> Repositories
        Pages --> Repositories
    end

    SW -- "JSON: public data" --> Handlers
    SW -- "JSON: account data" --> Auth
    SW -- HTML --> Pages
    Repositories -- SQL --> DB[(PostgreSQL)]
    Components -. posters and trailers .-> External[TMDB and YouTube]
```

- **Handlers** deal with HTTP only: they check input and choose the status code.
- **Repositories** hold all the SQL. Handlers use them through interfaces, so handler tests run without a database.
- **`index.html` is a Go template.** The server fills in the movie on `/movies/{id}`, and the browser uses the same markup when you click from page to page.

```
main.go        startup and routes
handlers/      HTTP handlers and the login check
data/          SQL repositories and their interfaces
models/        shared data types
token/         login tokens (JWT)
logger/        info to the terminal, errors to movies.log
import/        loads the movie data
public/        frontend: components/, services/, sw.js, index.html
```

## Key design decisions

- **Standard library `net/http`, no framework:** Go's router already matches methods and path values, such as `GET /api/movies/{id}`, so a framework would add a dependency without adding much.
- **No frontend framework:** Web Components split the page into parts, and a small router on the History API changes pages without a reload.
- **Trailers are embedded, not streamed:** the database stores a YouTube link for each movie, and `<youtube-embed>` turns it into YouTube's player. YouTube handles the video, so this server and repo hold no video files.
- **Authentication:** passwords are hashed with bcrypt. Logging in returns a signed JWT, and the `RequireLogin` middleware checks it on every account route. The user ID always comes from the token, never from the request.
- **Passkeys:** the server stores only public keys, and each login challenge works once.

## Run it

You need [Go 1.26+](https://go.dev/dl/) and [Docker](https://www.docker.com/).

1. Create your settings file:
   ```
   cp .env.example .env
   ```
   In `.env`, replace `change-me` in both places with one password, and set `JWT_SECRET` to the output of `openssl rand -hex 32`.

2. Download the movie data. It belongs to the course, so it isn't included here:
   ```
   curl -fL -o import/database-dump.sql https://raw.githubusercontent.com/firtman/go-vanillajs/main/import/database-dump.sql
   ```

3. Start the database and load the movies (once):
   ```
   docker compose up -d --wait
   go run ./import
   ```

4. Start the app:
   ```
   go run .
   ```
   Open **http://localhost:9835**. Passkeys only work on `localhost`, not on `127.0.0.1`.

`docker compose stop` stops the database and keeps the data. `docker compose down -v` deletes the data, including accounts.

## Tests

```
go test ./...
```

Tests for SQL and routes need the running database with the movies loaded. They are skipped if `DATABASE_URL` is not set. Test users are deleted afterwards.

## API

Errors are plain text with a matching status code. "Login" means the request needs an `Authorization: Bearer <token>` header.

| Method | Path | Login | Returns |
|---|---|---|---|
| GET | `/api/movies/top` | | 10 most popular movies |
| GET | `/api/movies/random` | | 20 random movies |
| GET | `/api/movies/search?q=&genre=&order=` | | Up to 20 movies. `order`: `popularity`, `score`, `date` or `name` |
| GET | `/api/movies/{id}` | | One movie with genres, cast and keywords |
| GET | `/api/genres` | | All genres |
| POST | `/api/account/register` | | `{"jwt"}`, from `{"name", "email", "password"}` |
| POST | `/api/account/authenticate` | | `{"jwt"}`, from `{"email", "password"}` |
| GET | `/api/account` | Yes | Your ID, name and email |
| GET | `/api/account/{list}` | Yes | Movies in `favorites` or `watchlist` |
| PUT | `/api/account/{list}/{id}` | Yes | 204, movie added |
| DELETE | `/api/account/{list}/{id}` | Yes | 204, movie removed |
| POST | `/api/passkey/registration-begin` | Yes | Options for creating a passkey |
| POST | `/api/passkey/registration-end` | Yes | 204, passkey saved |
| POST | `/api/passkey/authentication-begin` | | Options for logging in with a passkey |
| POST | `/api/passkey/authentication-end` | | `{"jwt"}` |

## Differences from the course

- **Security:** no default JWT secret, input checked on the server, movie text never inserted as HTML, and account data never saved for offline use
- **Passkeys:** no email needed, no extra browser library, and each challenge works only once
- **Missing data:** movies without a year, poster or trailer no longer cause errors
- **New:** removing movies from lists, logging out, title matches first in search, Docker setup and automated tests

## Known limits

- Login tokens are kept in `localStorage` and stay valid for 72 hours, even after logging out.
- There is no limit on login attempts, no email verification and no password reset.
- Passkeys can't be listed or deleted in the app.
- Search shows the first 20 results, without paging.
- The address is fixed to `http://localhost:9835`. Going online needs a real domain, HTTPS and secure cookies.
