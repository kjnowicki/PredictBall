# Sport provider registry for multi-sport support

PredictBall started as a football prediction app and gained basketball by adapting ESPN data onto football-shaped models with `if basketball` branches at four dispatch sites. With tennis and counter-strike planned, we decided to introduce a first-class **Sport** abstraction: a registry of code-defined sport providers, each owning its data source, scoring rules, and prediction-rule capabilities (e.g. power-ups), replacing the scattered sport branches.

## Considered Options

- **Keep `if basketball` branches** (status quo, tidied): rejected — it does not scale past two sports and leaves sport rules scattered across services, handlers, and the frontend.
- **Provider-owned competition catalogs** (each sport resolves its own competition IDs): rejected — competition registration is unified in the admin panel, with each competition assigned to a sport via a dropdown of code-defined sports.
- **Per-sport match models behind an interface**: rejected for now — one shared `Match` struct with an explicit `Sport` field covers football and basketball; revisit only if a future sport cannot fit the shape.

## Consequences

- Adding a sport = new provider implementation + registry entry + admin-panel registration; no changes to dispatch logic.
- Scoring moves from one global `scoringSystem.json` to per-sport configs (`data/scoring/{sport}.json`); power-ups become a provider capability (football supports them, basketball declares none).
- The API exposes a generic sport-scoped scheme (`/sport/{code}/...`) with a clean cutover — no compatibility aliases, frontend and backend ship together.
- Frontend gets per-sport subspaces (`/football`, `/basketball`) with a unified home across all sports and a top-bar sport dropdown; the Predictions Calendar is per sport.
- No migration path for pre-redesign local data: it is test-only and discarded at merge; competitions (including NBA) are re-registered via the admin panel.
