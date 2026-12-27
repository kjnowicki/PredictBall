# PredictBall

PredictBall is a sports prediction web application built with a Go backend (`api/`) and an Angular 20 frontend (`ui/predictball/`).

## Repository Structure

```text
.
├── api/                     # Go HTTP API (ports :8080 main, :8081 template mock)
├── ui/predictball/          # Angular 20 web application (port :4200 in dev)
├── docker-compose.test.yml  # Docker setup for running the API in offline mock mode
└── .github/
    ├── CODEOWNERS           # Repository code owners (@kjnowicki)
    └── workflows/
        ├── ci.yml           # PR & main branch build + unit tests (API & UI)
        ├── pr-e2e.yml       # PR comment (/test <url> [test_ref]) E2E check via PredictBallTests
        ├── deploy-test.yml  # Nightly & manual deploy to test environment
        └── deploy.yml       # Manual production deploy
```

---

## Prerequisites

- **Go** `1.23+` (Dockerfile and `go.mod` target Go `1.26`)
- **Node.js** `24` & **npm**
- **Chrome / Chromium** (for headless Angular unit tests via Karma)
- **Docker** *(optional, for running the API via `docker-compose.test.yml`)*
- **Tailscale** *(to expose your dev environment on a `*.ts.net` URL for E2E smoke tests)*

---

## Local Development Setup

### 1. Backend (`api/`)

Copy the example environment file:

```bash
cd api
cp .env.example .env
```

Edit `api/.env`:

- For local development without an external Football-Data API key, set `OFFLINE_MOCK_MODE=true`.
- Otherwise, set `OFFLINE_MOCK_MODE=false` and provide `football_data_token=<your-token>`.

| Variable | Description | Default / Example |
| --- | --- | --- |
| `OFFLINE_MOCK_MODE` | Disables external Football-Data calls and serves cached/mock data | `true` for local/test |
| `football_data_token` | Football-Data API key (required when `OFFLINE_MOCK_MODE=false`) | *(empty)* |
| `ALLOWED_ORIGINS` | Comma-separated frontend origins allowed by CORS | `https://predict-ball.eu,https://www.predict-ball.eu,http://localhost:4200` |
| `COOKIE_SAMESITE` | Session cookie `SameSite` policy (`lax`, `none`, `strict`) | `lax` (use `none` for cross-origin HTTPS dev setups) |
| `SESSION_KEY` | Optional hex-encoded session encryption key | *(auto-generated per run if empty)* |
| `ADMIN_USERNAME` / `ADMIN_PASSWORD` / `ADMIN_TOKEN` | Optional credentials for admin endpoints | *(empty)* |

Start the API:

```bash
cd api
go run main.go
```

Or run the API with Docker in offline mock mode:

```bash
docker compose -f docker-compose.test.yml up -d --build
```

The API listens on `http://localhost:8080` (and the template mock server on `http://localhost:8081`).

### 2. Frontend (`ui/predictball/`)

Install dependencies and create local environment files from the templates:

```bash
cd ui/predictball
npm ci
cp src/environments/environment.ts.example src/environments/environment.ts
cp src/environments/environment.development.ts.example src/environments/environment.development.ts
```

Update `src/environments/environment.development.ts` so `apiUrl` points to your running backend (e.g., `http://localhost:8080` for local-only development):

```ts
export const environment = {
  production: false,
  apiUrl: 'http://localhost:8080'
};
```

Start the Angular dev server:

```bash
npm start
```

The UI will be available at `http://localhost:4200`.

> **Note:** Never commit `.env`, `environment.ts`, `environment.development.ts`, `environment.test.ts`, `api/data/`, or `api/cache/` (these are gitignored).

---

## Contributing & Pull Request Workflow

All changes to `main` go through Pull Requests, require passing CI checks, passing E2E smoke tests, and approval from code owners (see [`.github/CODEOWNERS`](.github/CODEOWNERS)).

### Step 1: Sync `main` and Create a Feature Branch

Always branch off a fresh `main`:

```bash
git checkout main
git pull origin main
git checkout -b <type>/<short-description>
```

Suggested branch prefixes: `feat/`, `fix/`, `chore/`, `docs/`, `refactor/`.

### Step 2: Implement Changes & Run Local Checks

Before exposing your environment or opening a PR, run the same build and unit test checks executed by [`.github/workflows/ci.yml`](.github/workflows/ci.yml):

**Backend (Go):**

```bash
cd api
go build -v ./...
go test -v ./...
```

**Frontend (Angular):**

```bash
cd ui/predictball
npm run build
npx ng test --watch=false --browsers=ChromeHeadless
```

### Step 3: Expose Your Dev Environment via Tailscale (`*.ts.net`)

E2E smoke tests live in [`kjnowicki/PredictBallTests`](https://github.com/kjnowicki/PredictBallTests) and run against a **single Tailscale (`*.ts.net`) URL** (`https://<host>.<tailnet>.ts.net`). For security, [`.github/workflows/pr-e2e.yml`](.github/workflows/pr-e2e.yml) only accepts `*.ts.net` URLs.

Because Playwright runs in a browser on the Actions runner, the UI cannot call `http://localhost:8080` directly. Instead, keep a **single exposed URL** by routing `/api` to your local Go backend through the same origin — this avoids exposing a second port and eliminates CORS and cross-site cookie (`COOKIE_SAMESITE=none`) issues.

> **UI-only PRs:** If your PR does not modify `api/`, you can optionally skip running the local backend and set `apiUrl` to the shared test API (`https://test-api.predict-ball.eu`), then expose only `:4200`. For any PR touching `api/` (or full-stack changes), proxy `/api` to your local backend using one of the options below.

#### Option A: Built-in Angular Dev Proxy + Tailscale (Recommended)

[`ui/predictball/proxy.conf.json`](ui/predictball/proxy.conf.json) is already wired into `ng serve` (via `angular.json`) to forward `/api/*` → `http://localhost:8080/*`, so you only need to expose port `4200`:

1. **Start the local backend (`api/`):**
   ```bash
   cd api
   go run main.go
   ```
   *(Make sure `OFFLINE_MOCK_MODE=true` is set in `api/.env` so tests do not hit live Football-Data quotas or production data.)*

2. **Point the UI to the same-origin `/api` prefix** in `ui/predictball/src/environments/environment.development.ts`:
   ```ts
   export const environment = {
     production: false,
     apiUrl: '/api'
   };
   ```

3. **Start the Angular dev server allowing your Tailscale hostname:**
   ```bash
   cd ui/predictball
   npx ng serve --allowed-hosts <host>.<tailnet>.ts.net
   ```

4. **Expose port `4200` on your Tailscale hostname:**
   - If the self-hosted Actions runner is on your tailnet (private to your tailnet):
     ```bash
     tailscale serve --bg 4200
     ```
   - Or expose publicly over the internet via Tailscale Funnel:
     ```bash
     tailscale funnel --bg 4200
     ```
   Your URL will be `https://<host>.<tailnet>.ts.net`.

#### Option B: Tailscale Path Routing (Without Angular Proxy)

If you serve a static production/test build instead of `ng serve`, Tailscale can route `/` and `/api` directly under one `*.ts.net` URL (Tailscale strips `/api` before forwarding):

1. Set `apiUrl: '/api'` in your UI environment and start both services (`:4200` and `:8080`).
2. Expose both routes under one `*.ts.net` URL (use `tailscale serve` for tailnet-only or `tailscale funnel` for public internet):
   ```bash
   tailscale funnel --bg --set-path=/ 4200
   tailscale funnel --bg --set-path=/api http://127.0.0.1:8080
   ```

Before triggering tests, open `https://<host>.<tailnet>.ts.net` in an incognito window to verify the app loads and login/API requests succeed.

> **Security reminder:** Tear down your Tailscale exposure as soon as your smoke tests complete (`tailscale funnel reset` / `tailscale serve reset`). Never expose production data or real secrets from a dev environment.

---

### Step 4: Open the Pull Request & Trigger E2E Smoke Tests via `/test`

Push your branch and open a PR targeting `main`:

```bash
git push -u origin <type>/<short-description>
```

Automated build and unit tests ([`.github/workflows/ci.yml`](.github/workflows/ci.yml)) run automatically when the PR is opened or updated.

**E2E smoke tests do NOT run automatically when a PR is opened.** Once your dev environment is up on Tailscale, trigger the E2E suite by commenting on the PR (allowed for repository owner and collaborators):

```text
/test https://<host>.<tailnet>.ts.net
```

- [`.github/workflows/pr-e2e.yml`](.github/workflows/pr-e2e.yml) reacts with 🚀, invokes the reusable workflow `kjnowicki/PredictBallTests/.github/workflows/e2e.yml@main` (checking out `main` of `PredictBallTests` by default), and attaches the `playwright-report` artifact to the run.
- The result is reported as the **`PR E2E Tests`** PR check on the PR's current head commit, along with a summary comment linking directly to the workflow run and Playwright report.
- Keep your Tailscale dev environment running until the PR check completes.
- If you push new commits to the PR afterward, re-run `/test https://<host>.<tailnet>.ts.net` so the check passes on the latest commit.

---

### Step 5: Handling Expected E2E Failures (Sibling Branch Requirement)

Evaluate the `PR E2E Tests` check results carefully:

- **Unexpected failure (bug/regression):**
  Fix the issue in your PredictBall branch, update/restart your dev environment, push your fix, and re-run `/test https://<host>.<tailnet>.ts.net` until the PR check turns green.

- **Expected failure (intentional breaking/behavioral change in PredictBall):**
  If your changes in PredictBall intentionally alter UI flows, selectors, validation rules, or API contracts such that existing E2E tests on `main` legitimately fail, your PR **must** pass smoke tests on a **sibling branch** in [`kjnowicki/PredictBallTests`](https://github.com/kjnowicki/PredictBallTests):

  1. In `kjnowicki/PredictBallTests`, create a sibling branch from `main` — use the **same branch name** as your PredictBall PR branch (e.g., `feat/my-change`) so the pairing is clear.
  2. Update the E2E smoke tests on that sibling branch to match the new expected behavior and push it.
  3. Trigger the E2E check against your sibling branch by passing it as the optional `test_ref` argument on your PredictBall PR:
     ```text
     /test https://<host>.<tailnet>.ts.net <sibling-branch-name>
     ```
     For example:
     ```text
     /test https://mybox.tailnet.ts.net feat/my-change
     ```
  4. Open a PR in `kjnowicki/PredictBallTests` from your sibling branch to `main`.
  5. Cross-link both PRs in your PredictBall PR description and explain why the baseline tests failed.
  6. Coordinate merging both PRs together so the shared test environment and subsequent PRs stay green.

---

### Step 6: PR Review & Merge Checklist

Before requesting final review from code owners ([`.github/CODEOWNERS`](.github/CODEOWNERS)), verify:

- [ ] Clear summary of the change and motivation in the PR description
- [ ] Local API (`go build` / `go test`) and UI (`npm run build` / `ng test`) checks pass
- [ ] GitHub Actions CI (`ci.yml`) is green on the latest commit
- [ ] `/test https://<host>.<tailnet>.ts.net` PR check (`PR E2E Tests`) is green on the latest commit
- [ ] *(If baseline E2E tests failed due to expected changes)* Sibling branch PR in `kjnowicki/PredictBallTests` is linked and `/test https://<host>.<tailnet>.ts.net <sibling-branch>` passed
- [ ] Tailscale serve/funnel exposure stopped/cleaned up after verification

---

## Maintainer Setup for `/test` E2E Workflow

[`.github/workflows/pr-e2e.yml`](.github/workflows/pr-e2e.yml) calls [`kjnowicki/PredictBallTests/.github/workflows/e2e.yml@main`](https://github.com/kjnowicki/PredictBallTests) directly as a reusable workflow — no cross-repo PAT is required when `PredictBallTests` allows workflow reuse.

1. **Optional PredictBall repository secrets** (omit to fall back to `config/env.ts` defaults in `PredictBallTests`):
   - `TEST_USERNAME`
   - `TEST_PASSWORD`
2. **Optional branch protection**: Add `PR E2E Tests` as a required status check on `main` so PRs cannot merge until `/test` passes on the latest commit.
3. **Note on `issue_comment` triggers**: GitHub only runs `issue_comment` workflows from the default branch (`main`), so `/test` becomes active once `pr-e2e.yml` is merged to `main`.

---

## CI/CD Overview

| Workflow | Trigger | Purpose |
| --- | --- | --- |
| [`.github/workflows/ci.yml`](.github/workflows/ci.yml) | PRs & pushes to `main`, manual | Builds and runs unit tests for both Go API and Angular UI |
| [`.github/workflows/pr-e2e.yml`](.github/workflows/pr-e2e.yml) | PR comment (`/test <url> [test_ref]`) | Runs `kjnowicki/PredictBallTests/.github/workflows/e2e.yml@main` and reports the `PR E2E Tests` check |
| [`.github/workflows/deploy-test.yml`](.github/workflows/deploy-test.yml) | Nightly (`02:00 UTC`), manual | Deploys UI to test FTP and recreates the Docker test API (`OFFLINE_MOCK_MODE=true`) |
| [`.github/workflows/deploy.yml`](.github/workflows/deploy.yml) | Manual (`workflow_dispatch`) | Deploys production UI (FTP) and backend binary (Hetzner SSH) |

---

## License

This project is licensed under the [Apache License 2.0](LICENSE).
