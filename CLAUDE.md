# Mijote — Project rules

Mijote is a self-hosted family weekly menu planner (native Android app in Kotlin/Compose + Go backend + PostgreSQL, target: Raspberry Pi 3B+ with 1 GB RAM). See `requirements.md`.

## Language
- All code, code comments, documentation and commit messages are written in **English**.
- Conversation with the user happens in **French**.
- Keep answers to the user short and to the point: no long tables or exhaustive detail unless asked; ask only the questions that matter.

## Commits and pull requests
- Never push directly to `main`. For every change, create a dedicated working branch, push it, and open a pull request targeting `main`.
- Follow the branch/pull request CI (GitHub Actions) until it finishes; if it fails, fix it on the same branch and push again.
- Do not merge the pull request without the user's explicit approval. Once it is approved and merged, follow the `main` CI and any resulting release the same way before reporting the work as done.
- Use Conventional Commits: `feat:`, `fix:`, `docs:`, `refactor:`, `test:`, `chore:`, `build:`, `ci:`…

## Branches
- Name each new branch after the change in progress, e.g. `feat/recipe-import`, `fix/menu-swap`, `docs/sync-policy`.
- Once a branch is merged into `main`, delete it (locally and on the remote).

## Scope and decisions
- `requirements.md` is a reference for product intent, scope and recorded decisions, but it is not the sole source of truth. For every task, check it against the existing code and tests, which show the actual current behavior, before implementing a feature or deciding how to proceed.
- If `requirements.md`, the code and the tests diverge, report the discrepancy to the user and do not treat the point as decided without their agreement. Update `requirements.md` when a decision changes.
- Record significant technical decisions in `requirements.md` (or here for dev rules). **Never create ADR files or other standalone decision docs**: either write code or document in `requirements.md`.
- Never treat undecided points as decided. Ask the user first.

## Constraints
- Low resources: justify any new dependency or service; prefer the standard library when reasonable.
- No WebSockets / real-time; REST only, versioned API.
- Keep the backend stateless apart from PostgreSQL and the image directory, so the instance stays easy to back up and redeploy.
- Never store images in the database.
- The backend never scrapes recipe web pages; extraction happens on the device.

## Development environment (cloud sandbox, verified 2026-10-30)
- JDK 21 (system), Gradle 8.14.3 at `/opt/gradle` (projects ship a Gradle wrapper).
- Android SDK is **not** preinstalled. Install it into `~/android-sdk`:
  1. download `commandlinetools-linux-11076708_latest.zip` from `dl.google.com/android/repository/` and unzip it to `~/android-sdk/cmdline-tools/latest`;
  2. `yes | sdkmanager --licenses`, then `sdkmanager "platforms;android-35" "build-tools;35.0.0" "platform-tools"`;
  3. write `sdk.dir=$HOME/android-sdk` to the project's `local.properties` (git-ignored).
- No `/dev/kvm`: the Android emulator cannot run. Screenshots are rendered on the JVM with **Paparazzi** (`./gradlew :app:recordPaparazziDebug`).
- Maven Central may answer `429 Too Many Requests`: just retry the build.
- Verified toolchain for Android prototypes: AGP 8.7.3, Kotlin 2.0.21, Compose BOM 2024.12.01, Paparazzi 1.3.5, compileSdk/targetSdk 35, minSdk 26.
- Fonts: Google Fonts GitHub raw URLs are blocked; static TTFs are available from `cdn.jsdelivr.net/fontsource/fonts/<family>@latest/latin-<weight>-normal.ttf`.

## Presentation site (GitHub Pages)
- `site/`: static page (plain HTML/CSS/JS, no build step) describing the app, with download links and install docs; same "Sunny Kit" theme as the app and the same Inter fonts. Published at `https://julienbrunet.github.io/mijote/` by `.github/workflows/pages.yml` (deploys from `main` only; GitHub Pages source must be "GitHub Actions").
- **Every feature change or addition (app or server) must be reflected in `site/index.html`** (features list, project status note, install guide, environment variables table), in the same commit.
- Bilingual English/French: every text block exists twice, with `data-l="en"` and `data-l="fr"`; the language is detected from the browser and can be switched (choice saved in `localStorage`). CI fails if the two counts differ.
- Download links are fetched at runtime from the latest `android-v*` and `server-v*` GitHub releases (`site/app.js`): a release needs no site redeploy.
- Theme changes in `requirements.md` §8 must also be applied to `site/style.css`.

## CI/CD and releases
- GitHub Actions: `.github/workflows/android.yml` (`android/`) and `server.yml` (`server/`, API + web admin) and `pages.yml` (`site/`, presentation page). Each runs only when its directory changes; in-progress validation runs are cancelled; main release runs finish before the next starts; caches enabled.
- Android: every push to `main` touching `android/` publishes a signed release `android-vX.Y.Z` (highest stable Android tag + one patch) (APK + SHA-256); an `android-vX.Y.Z` tag still works. After merging, tell the user the published app version.
- Server: every push to `main` touching `server/` publishes release `server-vX.Y.Z` (highest stable server tag + one patch) automatically (a `server-vX.Y.Z` tag still works). After merging, tell the user the published server version.
- Android: Gradle reads `-PversionName` / `-PversionCode` (`MAJOR*10000+MINOR*100+PATCH`); release signing from env `MIJOTE_KEYSTORE`, `MIJOTE_KEYSTORE_PASSWORD`, `MIJOTE_KEY_ALIAS`, `MIJOTE_KEY_PASSWORD` (repo secrets `ANDROID_KEYSTORE_BASE64`, `ANDROID_KEYSTORE_PASSWORD`, `ANDROID_KEY_ALIAS`, `ANDROID_KEY_PASSWORD`).
- Server: static binaries for linux amd64, arm64, armv7; `main` declares `var version = "dev"` (set via `-X main.version`). Docker image not built yet.

## Android app
- `android/`: package `app.mijote`, same toolchain as the prototype. No DI or networking library: `HttpURLConnection` + `org.json`; tokens encrypted with an Android Keystore AES-GCM key. HTTPS only.
- Screenshots: `./gradlew :app:recordPaparazziDebug` (snapshots are git-ignored).

## Backend
- `server/`: Go module (Go 1.24, pgx v5), `main` package at its root. Schema changes = new file in `server/internal/migrate/migrations/` (see `requirements.md` §12).
- API documentation: `server/API.md` (guide for tools and LLM assistants) and `server/openapi.yaml` (OpenAPI 3.1). **Every API change (route, field, rule, error) updates both in the same commit**; `TestOpenAPIMatchesRoutes` fails when routes and spec differ.
- PostgreSQL 16 binaries are in `/usr/lib/postgresql/16/bin`; run them as the `postgres` user with a data dir outside the scratchpad (e.g. `/var/tmp`), then set `MIJOTE_TEST_DATABASE_URL`.

## Shared code graph

- Follow the [code navigation instructions](AGENTS.md#code-navigation) to use the versioned graph from any sandbox. Queries require Python 3 and Git. Go and JavaScript use SCIP symbol resolution. Kotlin uses syntax-based definitions and same-name references. HTML, SQL and configuration are handled by text search.
- When changing Go, Kotlin or JavaScript sources covered by the graph, or the server Go module files, regenerate `tools/codegraph/graph.jsonl` in the same change. The Code graph workflow regenerates it in CI and checks that the result matches the checked-in file.
- Install the generator dependencies once in a development environment with Go from `server/go.mod`, Node.js 24 and Python 3.12. Ensure `scip-go` is on `PATH`.

  ```sh
  go install github.com/sourcegraph/scip-go/cmd/scip-go@v0.1.26
  npm ci --prefix tools/codegraph
  python3 -m pip install -r tools/codegraph/requirements.txt
  python3 tools/codegraph/build.py
  ```
