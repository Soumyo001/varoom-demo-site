# Varoom — Activities by Location

A Beego (Go) MVC application that shows tours, activities and things to do for any location.
It exposes a JSON API that aggregates data from TravelAPI, and a server-rendered website
(no JavaScript) that consumes that API.

## Features

- **JSON API**: `GET /api/v1/get-activities/:location`, protected by an `X-Api-Key` header
- **Website**: a landing page with a destination search box, and an activities page for any
  location, by keyword (`/activities/destin`) or by slug path (`/activities/usa/florida/destin`)
- **Concurrency**: controllers run every outgoing call in a goroutine and receive the result
  over a channel; services are plain synchronous functions
- **Shared HTTP layer**: one shared transport, a logging `http.RoundTripper`, one client per
  timeout, and a single `HTTPGet` helper
- **Server-side rendering only**: Beego templates (layouts, partials, pages) and plain CSS,
  no JavaScript at all
- **Graceful errors**: JSON errors with the right status codes on the API, friendly HTML error
  pages on the website

## Tech stack

- Go 1.25, Beego v2.1 (MVC framework), bee v2 (dev tool)
- Go `html/template` through Beego views (`.tpl`)
- Plain CSS (Inter and Mulish fonts)
- Testify (suite, assert, mock) for tests

## Project structure

```
varoom/
├── conf/
│   ├── app.conf                   # real configuration (git-ignored, never committed)
│   └── app.conf.sample            # template to copy from
├── controllers/
│   ├── base.go                    # config loading + BaseController (layout, setTemplate, helpers)
│   ├── index.go                   # home page
│   ├── search.go                  # search form -> redirect to the activities page
│   ├── activities.go              # activities page (calls our own API)
│   ├── activities_api.go          # JSON API (calls TravelAPI)
│   └── errors.go                  # custom 404 / 405 / 500 responses
├── filters/apikey.go              # X-Api-Key check for /api/v1/*
├── helpers/http.go                # shared transport, RoundTripper, client per timeout, HTTPGet
├── models/
│   ├── travelapi.go               # structs for the raw TravelAPI responses
│   └── activities.go              # our API response contract
├── routers/
│   ├── router.go                  # routes, filters and dependency wiring
│   └── template_funcs.go          # template helper: image addresses
├── services/
│   ├── travelapi/client.go        # TravelAPI client (location lookup, category details)
│   └── activities/client.go       # client the website uses to call our own API
├── static/                        # CSS, logo, hero image, icons
├── views/
│   ├── layouts/main.tpl           # site layout
│   ├── partials/                  # header, search form, breadcrumb, category tabs, tour card
│   └── pages/                     # index, activities, error
└── main.go
```

## Configuration

Copy the sample and fill in the values you were given:

```bash
cp conf/app.conf.sample conf/app.conf
```

`conf/app.conf` holds credentials, is listed in `.gitignore`, and must never be committed.
Keys are grouped into sections. The app refuses to start, listing every problem, if a key is
missing or invalid.

| Section | Key | Purpose |
|---|---|---|
| `[APP]` | `appname`, `httpport`, `runmode`, `autorender`, `copyrequestbody`, `enabledocs` | Beego settings. `httpport` is the one port for the whole app; the internal API client uses it too |
| `[API]` | `X-Api-Key` | Secret required in the `X-Api-Key` header of every `/api/v1/*` request |
| `[TRAVELAPI]` | `travelapi_base_url` | Base address of TravelAPI (provided by the team) |
| | `travelapi_origin` | Value sent in the `Origin` header to TravelAPI |
| | `travelapi_timeout_seconds` | Timeout of each TravelAPI call |
| `[INTERNALAPI]` | `internal_api_host` | Scheme and host of this app (no port; the port comes from `httpport`) |
| | `internal_api_timeout_seconds` | Timeout of the website's call to our own API; must be greater than twice the TravelAPI timeout (one request can make two TravelAPI calls) |
| `[IMAGES]` | `image_base_url` | Image service path for file-name images |
| | `image_token_base_url` | Image service path for token images |

Beego only reads its built-in settings from the top of the file, outside any section, so
`LoadConfig` copies the `[APP]` values into Beego's settings before the server starts.

## Running

```bash
go mod tidy
bee run          # or: go run .
```

The server listens on the port set by `httpport` (8080 by default). Open the root path in a
browser and search for a destination, e.g. `destin` or `usa`.

## Routes

| Method | Path | Returns |
|---|---|---|
| GET | `/` | Landing page with the search box |
| GET | `/search?location=...` | Redirects to `/activities/{location}` |
| GET | `/activities/{keyword}` | Activities page for a typed location, e.g. `/activities/destin` |
| GET | `/activities/{slug path}` | Activities page for a slug, e.g. `/activities/usa/florida/destin` |
| GET | `/api/v1/get-activities/:location` | Activities (JSON); `:location` is a keyword (`destin`) or a slug (`usa:florida:destin`) |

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
  "activityCount": 367,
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

1. The browser opens `/activities/usa/florida/destin` (or `/activities/destin`).
   `ActivitiesController.Get` reads the path and turns a slug path into TravelAPI's slug
   format: `usa/florida/destin` becomes `usa:florida:destin`. A keyword stays as it is.
2. In a goroutine, the controller calls this app's own `/api/v1/get-activities/{location}`
   over HTTP, sending the configured `X-Api-Key`, and waits for the result on a channel.
   If the browser disconnects, the wait and the call stop.
3. The API filter checks the key, then `ActivitiesAPIController.Get`:
   - For a **keyword**, runs the location lookup in a goroutine, giving the slug
     (`usa/florida/destin`). A **slug** is already resolved, so this call is skipped.
   - Runs the category details call for the slug (`/` replaced with `:`, `items=1`, `Origin`
     header) in a goroutine.
   - Maps the response to our API contract and returns it as JSON.
4. The page controller passes the data to the template through `c.Data` (`Location`,
   `Activities`, breadcrumbs and more), and Beego renders `pages/activities.tpl` inside
   `layouts/main.tpl`. Each breadcrumb links to its slug path, like the original site.

Every outgoing call goes through `helpers.HTTPGet`, using the client for its timeout. All
clients share one connection pool, and the logging `RoundTripper` records the method, URL,
status and duration of each call.

## Error handling

- **API**: JSON errors with correct status codes (see the table above). Upstream details are
  logged, never returned.
- **Website**: friendly HTML error pages with a search box (404 not found, 400 empty search,
  502 unavailable, 504 timeout). Unknown URLs get the site's own 404 page.
- **TravelAPI failures**: timeouts, non-200 responses and invalid JSON are each detected and
  mapped to 504 or 502.

## Tests

```bash
go vet ./...
go test ./... -race
```

The controller layer is tested with Testify suites (`stretchr/testify/suite`), one test
file per controller. The tests send real requests through Beego's router and templates
using `httptest`, and replace the TravelAPI and internal API clients with `testify/mock`
fakes, so no network is needed. They cover config loading, the search redirect, the home
and error pages, slug handling, and every API error status.

Other packages (`helpers`, `routers`, `services`) have their own tests using local fake
servers, never the real TravelAPI.

## Notes

- The search box is a plain text field. A Google Places autocomplete search is planned as a
  future task.
- The Discover text and Key Highlights on the activities page use fixed copy with the location
  name filled in, because TravelAPI does not provide per-location descriptions.