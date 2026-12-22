# Repository Guidelines

## Product Goals

SimNotes organizes short, free-form notes in notebooks. The first milestone is a shared shopping list you can edit offline on Android and sync with a self-hosted Go server. Android and iOS already save notes locally. Sync and persistent server storage are planned.

Consult [the wireframes](docs/wireframes/) before changing notebook flows. Keep the interface grayscale with Comic Neue. Checking a note moves it to that notebook's **View Done** screen, where **Restore** returns it to its original position.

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
