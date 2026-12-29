# Basketball Expansion — Design Doc

Status: approved (design interview 2026-12-12, branch `feature/basketball-expansion`)

PredictBall currently predicts football matches sourced from football-data.org. This
expansion adds **basketball** game prediction. The first basketball league is the NBA,
but the feature is designed as a generic *basketball* concept so additional leagues
(EuroLeague, etc.) can be added later without renames or rework.

Iteration 1 scope: **winner prediction only** ("who wins the game"). A "more or less"
score prediction feature (total-points over/under style) is planned for a later
iteration and the data model below is shaped to accommodate it.

---

## Settled decisions

### D1 — Data source: ESPN public scoreboard API

- Endpoint: `https://site.api.espn.com/apis/site/v2/sports/basketball/nba/scoreboard`
  (single day via `?dates=YYYYMMDD`). Note: `dates=A-B` ranges are rejected with
  HTTP 400, so windows are fetched one day at a time and merged (discovered live
  2026-12-12). Event `date` values may omit seconds, so parsing is lenient.
- Keyless, no signup, no quota (verified live 2026-12-12). Returns events with team
  IDs/names/logos, scores (final + per quarter), game status (`pre`/`in`/`post`),
  venue, broadcast.
- Risk: undocumented API; may change shape. Mitigation: all ESPN response types live
  in one adapter module; nothing else in the codebase references ESPN JSON.
- Rejected alternatives: balldontlie.io (requires key, unstable history), RapidAPI
  providers (key + quota), stats.nba.com (unofficial, anti-bot headers).

### D2 — Integration depth: full competition integration

Basketball is not a standalone side feature. Leagues, leaderboards and the existing
prediction/locking machinery apply. Powerups and casual-match generation are excluded
(see D7).

### D3 — UI: dedicated `/basketball` hub page

- New route `/basketball` + top-nav entry "Basketball". Football pages untouched.
- The hub lists basketball competitions (leagues). A league selector is shown **only
  when 2+ basketball competitions exist**; with only the NBA it goes straight to the
  NBA game view.
- The game view is custom: games grouped by game day, winner picker per game, link
  into the user's basketball league(s).

### D4 — Backend shape: adapter onto `models.Match`

- ESPN events are mapped onto the shared `models.Match` (ESPN event ID as match ID,
  ESPN team IDs as team IDs, status mapped `pre`→`SCHEDULED`, `in`→`LIVE`,
  `post`→`FINISHED`).
- Storage reuses the existing layout: `data/users/{userId}/competition/NBA/predictions.json`.
- Predictions, locking rules (locked once the game starts) and league code paths are
  reused, not duplicated.

### D5 — Winner representation

- `models.Prediction` gains `Winner int` (`omitempty`) holding the winning team ID.
- Football predictions never set it; basketball iteration 1 never sets scores. Both
  fields coexist when score prediction lands in a later iteration.

### D6 — Game-day grouping

- Games are grouped by **game day**, not by local calendar date: a game starting
  23:00 CET and one starting 01:30 CET the next morning belong to the same game day.
- Implementation: group by the ESPN event date normalized to **US Eastern time**
  (the scoreboard's own date axis). 23:00 CET ≈ 17:00 ET and 01:30 CET ≈ 19:30 ET
  share the same ET date, so midnight-spanning games group correctly.
- Default view: current game day + next 3 game days; finished games show the final
  score and whether the user's pick hit.

### D7 — Iteration-1 feature package

Included:

- User prediction leagues for basketball (join code, public/private).
- Global league leaderboard.
- Seasons as data (e.g. `2025-26`).

Excluded:

- Powerups (top scorer / double / triple / reversal are football-shaped; no basketball
  equivalent in iteration 1).
- Casual match generation (football-specific plumbing).
- Season retire flow for basketball.
- Admin registration: the NBA is a **virtual competition** registered in code, not via
  the football-data.org-driven admin "add competition" flow.

### D8 — Scoring for winner predictions

- New configurable field `ScoringSystem.WinnerPoints` (generic name — not
  `NbaWinner` — so any basketball league uses it).
- Correct winner = `WinnerPoints`; wrong winner = 0; no partial credit in iteration 1.
- Defaults to the existing football `Result` points value.

### D9 — League UI reuse

- Basketball league pages reuse the existing `league-page` component via
  `/competition/NBA/league/:id` (already competition-parameterized).

### D10 — Access control

- `/basketball` requires login, consistent with `authGuard` on all other pages.

### D11 — Naming

- Concept/route/nav: **basketball** (`/basketball`, "Basketball").
- Backend compID for the first league: `NBA` (matches ESPN's sport key).
- No user-facing string says "NBA" except the league name itself; EuroLeague slots in
  later with no renames.

---

## Implementation sketch

### Backend (Go, `api/`)

1. `models/basketball/espn.go` — ESPN scoreboard response types (isolated here).
2. `services/espn_service.go` — fetch + disk-cache (reuse existing cache helpers),
   event→`models.Match` adapter, game-day (ET date) grouping helper.
3. Competition registry — virtual basketball competitions (`NBA` first); hub listing.
4. `PredictballAPIService` methods branch on basketball compIDs to the ESPN adapter
   (schedule, match, teams); predictions/leagues/storage unchanged.
5. `models.Prediction.Winner`, `models.ScoringSystem.WinnerPoints`; scoring/points
   updater handles winner-only predictions for basketball competitions.

### Frontend (Angular, `ui/predictball/`)

1. `basketball-page` component (hub + game-day view + winner picker), route
   `/basketball`, auth-guarded, lazy-loaded.
2. Top-nav entry "Basketball".
3. Basketball service (or extension of existing API service) for games + picks.
4. League links reuse `league-page`.

### Later iterations (out of scope now)

- More basketball leagues (EuroLeague, …) as additional virtual competitions.
- Score over/under prediction using the existing `HomeScore`/`AwayScore` fields.
