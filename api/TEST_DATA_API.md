# PredictBall Test Data Ingestion API

Test-only endpoints for Playwright E2E suites (`PredictBallTests`) to inject, update, score, seed, and reset deterministic match/competition fixtures using real timestamps relative to `time.Now()` (no clock mocking).

---

## Production Safety & Configuration

The Test Data API is **disabled by default** and **never registered on the HTTP router** unless explicitly opted in.

### Required Environment Variables

| Variable | Required | Description |
| --- | --- | --- |
| `ENABLE_TEST_DATA_API` | Yes (`true`) | Explicit opt-in flag. Defaults to `false` (routes are unregistered and return `404`). |
| `APP_ENV` | Yes | Must be an explicit non-production environment: `test`, `local`, `development`, or `dev`. Unset, `prod`, `production`, `staging`, or `live` causes startup to fail immediately. |
| `TEST_DATA_TOKEN` | Yes (or `ADMIN_TOKEN`) | Shared secret token required on all test endpoints. Falls back to `ADMIN_TOKEN` if unset. Startup fails immediately if both are empty. |
| `ALLOWED_ORIGINS` | Optional | Must **not** contain production origins (`https://predict-ball.eu` or `https://www.predict-ball.eu`) when `ENABLE_TEST_DATA_API=true`. `https://test.predict-ball.eu` and `http://localhost:4200` are permitted. |

### Startup Fail-Fast Guards
If `ENABLE_TEST_DATA_API=true` is combined with any of the following, the backend refuses to start with a fatal error:
- `APP_ENV` is unset or not in `{test, local, development, dev}`
- `GO_ENV` or `ENVIRONMENT` is `prod`, `production`, or `live`
- `ALLOWED_ORIGINS` includes `predict-ball.eu` or `www.predict-ball.eu`
- Neither `TEST_DATA_TOKEN` nor `ADMIN_TOKEN` is configured

### Authentication & CORS
- Send the shared secret in `X-Test-Token: <token>` (also accepts `X-Admin-Token: <token>` or `Authorization: Bearer <token>`).
- Missing or invalid tokens return `401 Unauthorized`.
- `Access-Control-Allow-Headers` includes `X-Test-Token` and `X-Admin-Token` for browser contexts.

### Route Prefix Note
All endpoints are mounted under `/api/test/...` and also aliased under `/test/...` so requests work both directly against the Go API (`https://test-api.predict-ball.eu/api/test/...` or `http://localhost:8080/api/test/...`) and through Angular's dev proxy (`http://localhost:4200/api/test/...`, which strips `/api`).

---

## Endpoints

### 1. Upsert / Inject Matches
- `POST /api/test/competitions/{code}/matches` (`{code}` accepts competition code like `PL` or numeric ID like `2021`)
- `POST /api/test/matches` (provide `competitionCode` in JSON body)

Inserts synthetic matches or overrides existing baseline matches in the in-memory overlay without mutating disk baseline caches.

#### Request Example
```json
{
  "season": "2026",
  "currentMatchday": 17,
  "recalculate": false,
  "matches": [
    {
      "id": 990001,
      "matchday": 17,
      "stage": "REGULAR_SEASON",
      "homeTeamId": 57,
      "awayTeamId": 65,
      "startOffsetHours": 2,
      "status": "TIMED",
      "isMatchOfTheWeek": true,
      "matchDetails": {
        "homeScore": 0,
        "awayScore": 0,
        "duration": "REGULAR",
        "scorers": [],
        "homeLineup": {
          "teamId": 57,
          "players": [
            { "id": 101, "name": "Bukayo Saka", "position": "Forward" }
          ]
        },
        "awayLineup": {
          "teamId": 65,
          "players": [
            { "id": 102, "name": "Erling Haaland", "position": "Forward" }
          ]
        }
      }
    }
  ]
}
```

**Start time fields** (first provided wins):
- `startTime`: ISO-8601 UTC timestamp (e.g. `"2026-12-28T15:00:00Z"`)
- `startOffsetSeconds`: integer offset relative to `time.Now().UTC()` (positive = future, negative = past)
- `startOffsetMinutes`: integer offset in minutes
- `startOffsetHours`: integer offset in hours
- `startOffset`: Go duration string (e.g. `"+2h30m"`, `"-15m"`)

**Allowed `status` values:** `SCHEDULED`, `TIMED`, `IN_PLAY`, `PAUSED`, `LIVE`, `FINISHED`, `POSTPONED`, `LINEUPS-READY`, `SUSPENDED`, `CANCELLED`, `AWARDED`.

#### Response (`200 OK`)
```json
{
  "competitionId": "2021",
  "competitionCode": "PL",
  "season": "2026",
  "currentMatchday": 17,
  "recalculated": false,
  "matches": [
    {
      "id": 990001,
      "matchday": 17,
      "stage": "REGULAR_SEASON",
      "homeTeamId": 57,
      "awayTeamId": 65,
      "startTime": "2026-12-27T16:45:00Z",
      "status": "TIMED",
      "matchDetails": {
        "homeScore": 0,
        "awayScore": 0,
        "liveHomeScore": 0,
        "liveAwayScore": 0,
        "duration": "REGULAR",
        "scorers": [],
        "homeLineup": { "teamId": 57, "players": [{ "id": 101, "name": "Bukayo Saka", "position": "Forward" }] },
        "awayLineup": { "teamId": 65, "players": [{ "id": 102, "name": "Erling Haaland", "position": "Forward" }] }
      }
    }
  ]
}
```

---

### 2. Patch Match Lifecycle Mid-Test
- `PATCH /api/test/matches/{id}`

Updates an injected or baseline match in-place (e.g. `TIMED` → `IN_PLAY` → `FINISHED`), preserving unspecified fields such as lineups and team IDs. Set `"recalculate": true` to synchronously recompute global and casual standings before returning.

#### Request Example (Transition to Live)
```json
{
  "status": "IN_PLAY",
  "startOffsetMinutes": -20,
  "matchDetails": {
    "liveHomeScore": 1,
    "liveAwayScore": 0,
    "scorers": [{ "id": 101, "name": "Bukayo Saka" }]
  }
}
```

#### Request Example (Transition to Finished + Synchronous Scoring)
```json
{
  "status": "FINISHED",
  "recalculate": true,
  "matchDetails": {
    "homeScore": 2,
    "awayScore": 1,
    "scorers": [
      { "id": 101, "name": "Bukayo Saka" },
      { "id": 102, "name": "Erling Haaland" }
    ]
  }
}
```

#### Response (`200 OK`)
```json
{
  "competitionId": "2021",
  "competitionCode": "PL",
  "season": "2026",
  "recalculated": true,
  "match": { "...": "updated models.Match object" }
}
```

---

### 3. Synchronous Scoring Recalculation
- `POST /api/test/scoring/recalculate`

Synchronously recomputes Global League (`0.json`) and Global Casual League (`C.json`) standings without waiting for the 10-minute background ticker.

#### Request Example (body optional)
```json
{
  "competitionCode": "PL"
}
```
Omit `competitionCode` / `competitionCodes` to recalculate all active competitions.

#### Response (`200 OK`)
```json
{
  "message": "scoring recalculated",
  "competitionsProcessed": ["2021"]
}
```

---

### 4. Seed Fresh Baseline Fixtures
- `POST /api/test/seed`

Refreshes baseline matchday fixtures (defaults to `PL` and `PD` current matchdays) with `status: "TIMED"` and kickoff times starting `+12h` from `now` spaced by `2h` (all within the next 1–2 days, inside Predictions Calendar's `[-1d, +3d]` window and editable for prediction tests).

#### Request Example (body optional; `{}` uses defaults)
```json
{
  "competitions": ["PL", "PD"],
  "upcomingOffsetHours": 12,
  "spacingHours": 2,
  "status": "TIMED",
  "resetFirst": true,
  "recalculate": true
}
```

#### Response (`200 OK`)
```json
{
  "message": "baseline fixtures seeded",
  "seededAt": "2026-12-27T14:45:00Z",
  "competitions": [
    {
      "competitionId": "2021",
      "competitionCode": "PL",
      "season": "2026",
      "currentMatchday": 17,
      "matchCount": 10,
      "matchIds": [560702, 560703]
    }
  ],
  "recalculated": true
}
```

---

### 5. Reset to Clean Baseline
- `POST /api/test/reset`

Clears all in-memory match, competition `currentMatchday`, and `isMatchOfTheWeek` overrides, restoring the unmodified disk baseline immediately. Recalculates standings by default (`recalculate: true`).

#### Request Example (body optional; `{}` resets overrides and recalculates standings)
```json
{
  "recalculate": true,
  "clearPredictions": true,
  "clearPowerups": true,
  "userIds": ["1"],
  "competitionCodes": ["PL"]
}
```
- When `clearPredictions` / `clearPowerups` is `true` and `userIds` is omitted, cleanup is scoped only to match IDs that were overridden/injected during tests.

#### Response (`200 OK`)
```json
{
  "message": "test data reset to baseline",
  "clearedMatchOverrides": 3,
  "clearedCompetitionOverrides": 1,
  "clearedMotwOverrides": 1,
  "recalculated": true
}
```

---

### 6. Inspect Current Overlay State
- `GET /api/test/state`

Returns active override counts, overridden match IDs, synthetic match IDs, competition `currentMatchday` overrides, and `isMatchOfTheWeek` overrides for test debugging.
