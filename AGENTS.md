# Repository Guidelines

## Product Goals

SimNotes organizes short, free-form notes in notebooks. The first milestone is a shared shopping list you can edit offline on Android and sync with a self-hosted Go server. Android and iOS already save notes locally. Sync and persistent server storage are planned.

## Mobile Design

- Use the running app and shared Compose UI as the design reference. See the [current notebook overview](src/mobile/docs/notebook-overview/home.png) and [Android server settings](src/mobile/docs/notebook-overview/settings.png) for examples. The [original wireframes](docs/wireframes/README.md) are stale and retained for historical context.
- Use Comic Neue and a grayscale palette for the shared interface. The notebook overview uses an adaptive grid of covers with a subtle spine, a visible page edge, and a preview of the first unfinished note. Keep the grid readable on narrow screens and at larger text sizes.
- Reserve color for Android sync status and the HTTP warning. Use a red cloud with a cross for pending edits or sync errors, a yellow cloud with a slash when there are no pending edits and the server is unverified or unreachable, and a green cloud with a check after a successful sync with no pending edits. Put the tappable cloud beside the information button on the Notebooks screen when sync is enabled. Explain the icons in Server settings and provide accessible labels so color is never the only cue.
- In Server settings, use an orange outline and tappable exclamation icon for HTTP URLs. The icon shows the warning in a toast.
- Checking a note moves it to that notebook's **View Done** screen, where **Restore** returns it to its original position.

## Project Structure

- `src/api/` contains the Go server entry point in `cmd/api/` and Chi routes, handlers, models, storage, and tests in `internal/`. The retired Python prototype is in `archive/api/`.
- `src/mobile/` contains the Android and iOS apps. Shared Compose UI, note logic, and resources live in `shared/src/commonMain/`. Platform integrations live in `androidMain` and `iosMain`. Brand and store assets live in `src/mobile/docs/`.

## Build and Development

- From `src/api`, use the version in `go.mod`. Run `go run ./cmd/api` on `localhost:8000`, add `-env dev` for Swagger, or use `go build ./cmd/api` to compile.
- From `src/mobile`, use JDK 21 and Android SDK Platform 37. Build with `.\gradlew.bat :androidApp:assembleDebug` or use `./gradlew` on macOS/Linux. See the [mobile README](src/mobile/README.md) for Xcode setup.

## Making Changes

Keep changes focused. Share note behavior across Android and iOS and keep platform-specific storage in its source set. Format Go with `gofmt`. Use four spaces in Kotlin, PascalCase for types and UI composables, and lower camel case for other functions and properties. Keep signing credentials out of Git.

Document API changes in [openapi.yml](src/api/cmd/api/openapi.yml) as part of the same change. Update the README endpoint table when the HTTP contract changes.

## Verification

- From `src/api`, run `go test ./...`. Use `TestXxx` in `*_test.go` and assert HTTP status and JSON fields for route changes.
- From `src/mobile`, run `.\gradlew.bat :shared:testAndroidHostTest`. Use `kotlin.test` in `*Test.kt`. On Apple Silicon with Xcode, run `./gradlew :shared:iosSimulatorArm64Test`.
- Exercise changed UI flows on a device or emulator and report which platforms you verified. Check both completion and restoration when either changes. Run `python -m unittest discover -s tests -v` for asset checks. Device tests replace app data, so use an isolated emulator.

## Commits and Pull Requests

Use short, action-oriented subjects, with prefixes such as `API:`, `Bug:`, or `Docs:` where helpful. In the PR, summarize the problem, fix, and checks performed. Link related issues and include before-and-after screenshots for visible changes.
