# Varoom — Activities by Location

A Beego (Go) MVC application that shows tours, activities and things to do for any location.
It exposes a JSON API that aggregates data from TravelAPI, and a server-rendered website
(no JavaScript) that consumes that API.

## Features

- **JSON API**: `GET /api/v1/get-activities/:location`, protected by an `X-Api-Key` header
- **Website**: a landing page with a destination search box and an activities page per location
- **Concurrency**: every upstream call runs in a goroutine and returns its result over a channel, with context timeouts
- **Server-side rendering only**: Beego templates and plain CSS, no JavaScript at all
- **Graceful errors**: JSON errors with the right status codes on the API, friendly HTML error pages on the website

## Tech stack

- Go 1.24, Beego v2 (MVC framework), bee v2 (dev tool)
- Go `html/template` through Beego views (`.tpl`)
- Plain CSS (Inter and Mulish fonts)

## Project structure

```
varoom/
├── conf/app.conf                  # all configuration and credentials
├── config/config.go               # loads and validates app.conf at startup
├── controllers/
│   ├── activities_api.go          # JSON API controller
│   ├── pages.go                   # landing, search, activities and error pages
│   └── errors.go                  # custom 404 / 405 / 500 responses
├── filters/apikey.go              # X-Api-Key check for /api/v1/*
├── models/
│   ├── travelapi.go               # structs for the raw TravelAPI responses
│   └── activities.go              # our API response contract
├── routers/
│   ├── router.go                  # routes, filters and dependency wiring
│   └── template_funcs.go          # template helper: image addresses
├── services/
│   ├── travelapi/client.go        # TravelAPI client (goroutines + channels)
│   └── activities/client.go       # internal client the website uses to call our own API
├── static/                        # CSS, logo, hero image, icons
├── views/                         # layout.tpl, home.tpl, activities.tpl, error.tpl
└── main.go
```

## Configuration

All settings live in `conf/app.conf`. The app refuses to start, listing every problem,
if a key is missing or invalid.

| Key | Purpose |
|---|---|
| `X-Api-Key` | Secret required in the `X-Api-Key` header of every `/api/v1/*` request |
| `travelapi_base_url` | Base address of TravelAPI (provided by the team) |
| `travelapi_origin` | Value sent in the `Origin` header to TravelAPI |
| `travelapi_timeout_seconds` | Deadline for the whole TravelAPI flow (location + category) |
| `internal_api_base_url` | Address the website uses to call this app's own API (same host and port as the app) |
| `internal_api_timeout_seconds` | Deadline for that internal call; must be greater than the TravelAPI timeout |
| `image_base_url` | Image service path for file-name images |
| `image_token_base_url` | Image service path for token images |

## Running

```bash
go mod tidy
bee run          # or: go run .
```

The server listens on the port set by `httpport` in `conf/app.conf` (8080 by default).
Open the root path in a browser and search for a destination, e.g. `destin` or `usa`.

## Routes

| Method | Path | Returns |
|---|---|---|
| GET | `/` | Landing page with the search box |
| GET | `/search?location=...` | Redirects to `/activities/{location}` |
| GET | `/activities/:location` | Activities page (HTML) |
| GET | `/api/v1/get-activities/:location` | Activities (JSON) |

## API

**Request header:** `X-Api-Key: <value from app.conf>`

**Success (200):**

```json
{
  "location": "destin",
  "locationName": "Destin",
  "fullName": "Destin, Florida, USA",
  "locationSlug": "usa/florida/destin",
  "breadcrumbs": [{ "name": "USA", "slug": "usa" }],
  "activityCount": 361,
  "totalResults": 11594,
  "averageRating": 9.85,
  "activities": [
    {
      "id": "HA-321470648",
      "name": "Luxury Beach Front",
      "price": 300.33,
      "reviewScore": 10,
      "ratingLabel": "Excellent",
      "reviewCount": 276,
      "featureImage": "luxury-beach-front-0.jpg"
    }
  ]
}
```

**Errors** (always `{"error": "..."}`):

| Status | When |
|---|---|
| 401 | `X-Api-Key` header missing or wrong (`{"error":"unauthorized"}`) |
| 400 | Location missing or empty (`{"error":"location is required"}`) |
| 404 | Location not found, no activities, or unknown API path |
| 502 | TravelAPI unreachable, non-200 response, or invalid JSON |
| 504 | TravelAPI did not answer before the timeout |

## How a request flows

1. The browser opens `/activities/destin`. `PagesController.Activities` validates the location.
2. The internal client calls this app's own `/api/v1/get-activities/destin` over HTTP, in a
   goroutine, sending the configured `X-Api-Key`. It waits on a channel, with a deadline.
3. The API filter checks the key, then `ActivitiesAPIController` calls the TravelAPI client:
   - **Location lookup** by keyword gives the location slug, e.g. `usa/florida/destin`.
   - Every `/` in the slug is replaced with `:`, giving `usa:florida:destin`.
   - **Category details** for that slug (`items=1`), sent with the `Origin` header.
   - Each call runs in its own goroutine and sends its result over a buffered channel.
     A `select` waits for the result or the context deadline.
4. The response is parsed into Go structs, mapped to our API contract and returned as JSON.
5. The page controller decodes the JSON, passes it to the template through `c.Data`
   (`Location`, `Activities` and more), and Beego renders `activities.tpl`.

## Error handling

- **API**: JSON errors with correct status codes (see the table above). Upstream details are logged, never returned.
- **Website**: friendly HTML error pages with a search box (404 not found, 400 empty search,
  502 unavailable, 504 timeout). Unknown URLs get the site's own 404 page.
- **TravelAPI failures**: timeouts, non-200 responses and invalid JSON are each detected and
  mapped to 504 or 502.

## Tests

```bash
go vet ./...
go test ./... -race
```

The tests use local fake servers (`httptest`), never the real TravelAPI. They cover the slug
transform, the `Origin` header, response mapping, timeouts, non-200 responses, invalid JSON,
cancellation, and image address building.

## Notes

- The search box is a plain text field. A Google Places autocomplete search is planned as a
  future task.
- The Discover text and Key Highlights on the activities page use fixed copy with the location
  name filled in, because TravelAPI does not provide per-location descriptions.