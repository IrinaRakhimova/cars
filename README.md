# Hakamada & Nicacio Car Rental Viewer

A car-rental showroom with a React and TypeScript frontend, a Go web server, and an Express data API. Visitors can browse and filter the fleet, receive recommendations based on recently viewed cars, compare vehicles, calculate rental prices, and submit a rental request.

## Quick start for reviewers

### Requirements

- Go 1.25 or newer
- Node.js 20.19+ or 22.12+ and npm
- Two terminal windows

The API must run on port `3000` and the Go application runs on port `8080`.

### 1. Start the data API

From the repository root:

```bash
cd api
make build
make run
```

Confirm it is available at [http://localhost:3000/api](http://localhost:3000/api).

`make build` installs the Node.js dependencies, and `make run` starts the Express API.

### 2. Start the web application

In a second terminal, from the repository root:

```bash
npm ci
npm run build
cd server
go run .
```

Open [http://localhost:8080](http://localhost:8080) with JavaScript enabled.

For frontend development, run `npm run watch` from the repository root in another terminal. Refresh the browser after each rebuild. Run `npm run build` to type-check and create the production bundle.

> Run each service from its own directory. Both applications use relative paths for templates, assets, images, and persisted requests.

## Features to review

### Fleet browsing

- React model cards
- Name search
- Engine and model-year filters
- Responsive card layout
- Detailed model, manufacturer, and specification view

### Personalized recommendations

- Recently viewed car IDs are stored in the `visited_car_ids` HTTP-only cookie.
- Up to ten recent, unique visits are retained, newest first.
- Unvisited cars are ranked by category and manufacturer similarity.
- Recently viewed cars backfill the list when fewer than three unvisited cars remain.
- The showroom returns three recommendations whenever the fleet contains at least three cars.

To review recommendations from a clean state, delete the `visited_car_ids` cookie or use a private browser window.

### Car comparison

- A maximum of three cars can be compared.
- Comparison IDs are stored in the `compare_car_ids` HTTP-only cookie.
- Add/remove controls update the UI and navigation counter.
- The comparison page supports empty, populated, and limit-reached states.
- The specification table is horizontally scrollable on narrow screens.

To reset comparison state, remove all cars through the UI or delete the `compare_car_ids` cookie.

### Rental requests

- Supported rental periods: 1, 3, 7, 14, and 30 days
- Category-based daily pricing with a default fallback rate
- Server-side name and phone validation
- Successful requests are persisted to `server/orders.json`
- Writes use a temporary file followed by an atomic rename

`server/orders.json` is local runtime data and is excluded from Git. Delete it before reviewing submissions from a clean state.

### Error states

- Custom 404 page for unmatched routes
- Custom 500 page for application failures
- Responsive, scrollable detail and request panels

## Architecture

```text
Browser (React + TypeScript)
  |
  | HTTP :8080
  v
Go web application (server/)
  |-- handlers and validation
  |-- HTML shell with embedded JSON page data
  |-- shared CSS/assets
  |-- in-memory fleet cache (5-minute TTL)
  |-- cookie-based visit and comparison state
  |-- local rental request persistence
  |
  | HTTP :3000/api
  v
Express data API (api/)
  |-- data.json
  `-- vehicle images
```

The Go application fetches models, manufacturers, and categories concurrently when warming its cache. Fleet data is cached for five minutes. Direct visits return HTML with initial page data. React handles internal links, form submissions, and browser history without reloading the document. The same Go routes return page data for requests with `Accept: application/json`. Vite builds the frontend into `server/assets/dist/`.

## Important routes

| Method | Route | Purpose |
|---|---|---|
| GET | `/` | Showroom and recommendations |
| GET | `/models` | Searchable and filterable fleet |
| GET | `/models/{id}` | Car details and rental estimate |
| GET | `/models/{id}/request` | Rental request form |
| POST | `/models/{id}/request` | Validate and save a request |
| GET | `/compare` | Side-by-side comparison |
| GET | `/compare/count` | Current comparison count as JSON |
| POST | `/compare/{id}` | Add a car to comparison |
| POST | `/compare/{id}/remove` | Remove a car from comparison |
| POST | `/api/chat` | Ask the fleet concierge a question |

The Express API exposes models, manufacturers, categories, and images below `/api` on port `3000`.

## Project structure

```text
.
|-- api/
|   |-- data.json              # Fleet source data
|   |-- img/                   # Vehicle images
|   `-- main.js                # Express API
|-- frontend/                 # React pages, components and TypeScript types
|-- server/
|   |-- assets/                # Shared CSS and branding assets
|   |-- templates/             # Go HTML shell
|   |-- cache.go               # Thread-safe fleet cache
|   |-- compare.go             # Cookie-based comparison logic
|   |-- handlers.go            # Page and form handlers
|   |-- pricing.go             # Rental periods and estimates
|   |-- recommendations.go     # Visit history and ranking
|   |-- orders.go              # Request persistence
|   `-- main.go                # Routes and server startup
`-- README.md
```

## Fleet concierge chat (AI assistant)

Every page has an **Ask our concierge** button. It opens a chat that answers
questions about the fleet using Claude through the Anthropic Go SDK. The Go
server (`server/chat.go`) runs the tool-use loop with the same read-only
catalogue tools as the MCP server, so answers come from the Express API data,
not from the model's general knowledge. It cannot check availability or submit
rental requests; it links to car pages (`/models/{id}`) instead.

Set credentials in the server's environment before starting it:

```bash
cd server
ANTHROPIC_API_KEY=sk-ant-... go run .
```

| Variable | Default | Purpose |
|---|---|---|
| `ANTHROPIC_API_KEY` | none | Required for the chat; other pages work without it |
| `CHAT_MODEL` | `claude-opus-5-5` | Override the model, e.g. `claude-haiku-5-5` for lower cost |

`POST /api/chat` takes `{"messages":[{"role":"user","text":"..."}]}`, with
alternating user and assistant turns, and returns `{"reply":"..."}`. The
browser keeps the conversation; the server stores nothing. Requests are
limited to 20 turns of 2,000 characters, at most 4 chats run at once, and each
answer makes at most 8 model calls.

## Local MCP server

Start the Express API as described in Quick start and leave it running.
From the repository root, build the Go executable in a second terminal.

```bash
cd server
go build -o "$HOME/car-rental-mcp" .
```

Configure a local stdio MCP client to launch the executable with `--mcp`.
For clients using this JSON format, replace the example path with the absolute
path to your binary.

```json
{
  "mcpServers": {
    "car-rental": {
      "command": "/home/yourname/car-rental-mcp",
      "args": ["--mcp"]
    }
  }
}
```

To explore the tools without an AI client, run
`npx @modelcontextprotocol/inspector "$HOME/car-rental-mcp" --mcp`.
The client starts the process. MCP mode uses stdin and stdout, requires no
frontend build or web server, and opens no listening port. Set `API_URL`
in the process environment to override `http://localhost:3000/api`.
Running the server without `--mcp` still starts the website.

| Read-only tool | Example arguments |
| --- | --- |
| `list_cars`, `list_categories`, `list_manufacturers` | `{}` |
| `get_car` | `{"id":1}` |
| `search_cars` | `{"name":"Corolla","engine":"Inline","year":2023,"minHorsepower":130,"categoryId":2,"manufacturerId":1}` |
| `compare_cars` | `{"ids":[1,2]}` |
| `recommend_cars` | `{"visitedCarIds":[2,1]}` |
| `calculate_rental_price` | `{"carId":1,"days":7}` |

All search filters are optional and combined. Compare two or three distinct
models. Recommendations use up to ten distinct IDs, newest first, independently
of browser cookies. Estimates use the website's EUR rates for 1, 3, 7, 14 or
30 days. Tools cannot check availability, read customer orders or submit requests.

Run `go test ./...` from `server/` to test with a temporary API fixture.

## Optional shared Redis cache

The website and local MCP server can share cached public catalogue responses.
Leave `REDIS_URL` unset to run without Redis. To enable it locally, start the
Express API as in Quick start and run these commands from the repository root
after building the frontend.

```bash
docker compose up -d --wait redis
docker compose exec redis redis-cli ping
cd server
REDIS_URL=redis://127.0.0.1:6379 go run .
```

Expect `PONG`. Open http://localhost:8080/models to populate the cache.
In another terminal, from the repository root, inspect the keys and start
the MCP Inspector with a freshly built executable.

```bash
docker compose exec redis redis-cli --scan --pattern 'cars:v1:*'
cd server
go build -o "$HOME/car-rental-mcp" .
REDIS_URL=redis://127.0.0.1:6379 npx @modelcontextprotocol/inspector "$HOME/car-rental-mcp" --mcp
```

For a configured MCP client, add `"env": {"REDIS_URL": "redis://127.0.0.1:6379"}`
alongside `command` and `args`. Use the same API_URL and REDIS_URL in both
processes. Call `list_cars` within five minutes of loading the page. A cold
website logs `Redis miss /models` and the MCP server logs `Redis hit /models`
on stderr. Clients may capture stderr. To check Redis counters directly, run
`docker compose exec redis redis-cli info stats` and look for `keyspace_hits`.

Redis keys include a hash of the API URL and the endpoint path. Lists and
individual model details expire independently after five minutes. The website
also keeps a local snapshot for 15 seconds with Redis enabled, or five minutes
without it. Unreachable Redis falls back to Express. A malformed REDIS_URL
stops startup. Customer data, cookies and orders stay out of Redis.

The Compose service binds to localhost, caps Redis data memory at 64 MB and
disables persistence. Stop it with `docker compose stop redis`. The cache
repopulates on demand after restart. Run `go test ./...` in server/ to exercise
cache sharing, expiry and fallback without Docker.
