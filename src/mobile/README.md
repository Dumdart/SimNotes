# SimNotes Mobile

Android and iOS client for SimNotes, built with Kotlin Multiplatform and Compose Multiplatform. Both apps use the UI and Kotlin code in `shared`.

Tap a notebook cover to open it. Each cover previews the first unfinished note. Create notebooks and write or edit multiline notes. Checking a note moves it to that notebook’s **⋮ → View Done** menu. Choose **Restore** to return it to its original place. SimNotes saves changes in app-private storage and works offline from the first launch.

See the [current notebook overview](docs/notebook-overview/home.png) and [Android server settings](docs/notebook-overview/settings.png) for the implemented design. The [original wireframes](../../docs/wireframes/README.md) are historical and show older layouts.

The shared interface bundles [Comic Neue](https://github.com/crozynski/comicneue) under the [SIL Open Font License](shared/src/commonMain/composeResources/files/comic_neue_ofl.txt).

The notebook logo is used in the shared app header and both platform launchers.
Reusable artwork and the generation prompt are in [docs/brand](docs/brand/README.md).

Open the information button on the Notebooks screen for **About & privacy**:
offline privacy policy, terms, support, licenses, and confirmed deletion of all
saved notes. Device backups may separately contain copies of your notes.

Store submission steps, remaining account/hosting requirements, signing setup,
and suggested listing copy are in [the release workbook](docs/store-release.md).
The public policy pages in [docs/store-site](docs/store-site/) are ready to host;
they have not been published. Regenerate them after editing bundled policies
with `python scripts/build_policy_site.py`.

## Android sync

Open **Notebooks → ⋮ → Server settings**, enable sync, enter your server base URL and optional API key, then choose **Connect**. The first connection combines your local notebooks with those on the server. Everyone using that server shares the same library. Use HTTPS with a trusted certificate. For an emulator with the development server running on the host, use `http://10.0.2.2:8167`. For a phone on the same local network, enter the computer's LAN address, such as `http://10.98.52.72:8167`. Unencrypted HTTP is restricted to private or loopback IP literals without API keys.

For HTTP addresses, tap **!** in the orange Server URL field to read the security warning.

Android syncs while the app is open, after edits and every 30 seconds. Tap the cloud beside **About & privacy** on the Notebooks screen to sync immediately. Server settings also explains the three icons when sync is enabled.

- A red cloud with a cross means changes are waiting to upload or sync failed.
- A yellow cloud with a slash means there are no pending edits, but the app has yet to confirm the server’s current state.
- A green cloud with a check means the last sync succeeded and there are no pending edits.

Edits to different fields combine. A pending local change wins if both sides changed the same field. Editing a remotely deleted note preserves a new copy. **View Done** and **Restore** sync too.

Disabling sync pauses transfers and keeps the library on the device. Switching servers first saves to the previous server, then replaces this device’s library with the new server’s notebooks. If either server is unavailable, retry later. **Delete all notes** clears this device and disconnects it. Deleting a single note syncs that deletion.

## Project layout

| Directory | Purpose |
| --- | --- |
| `androidApp/` | Android application, manifest, and launcher resources |
| `iosApp/` | SwiftUI entry point, Xcode project, and iOS configuration |
| `shared/src/commonMain/` | Shared Compose UI, resources, and Kotlin logic |
| `shared/src/androidMain/` | Android platform implementation |
| `shared/src/iosMain/` | iOS platform implementation and Compose view controller |
| `shared/src/commonTest/` | Tests shared between platforms |
| `shared/src/androidHostTest/` | Android host tests that run on the JVM |
| `shared/src/iosTest/` | iOS tests |
| `gradle/` | Dependency version catalog, wrapper, and JVM configuration |

## Setup

Open `src/mobile` as the Gradle project in Android Studio. Run all commands below from this directory.

- Use JDK 21 for Gradle, as configured in `gradle/gradle-daemon-jvm.properties`.
- Install Android SDK Platform 37. The Android app requires API 29 or later.
- Let Android Studio configure the SDK path, or set `sdk.dir` in a local `local.properties` file. This file is ignored by Git.
- Building and testing iOS requires macOS and Xcode. The Xcode project targets iOS 18.2 or later; Kotlin targets are `iosArm64` and `iosSimulatorArm64`.

Use the included Gradle wrapper. Dependency and plugin versions are defined in `gradle/libs.versions.toml`.

## Run Android

Select the `androidApp` run configuration in Android Studio and choose an emulator or connected device.

To build a debug APK from PowerShell:

```powershell
.\gradlew.bat :androidApp:assembleDebug
```

The APK is written to `androidApp/build/outputs/apk/debug/`. To build and install it on a running emulator or connected device:

```powershell
.\gradlew.bat :androidApp:installDebug
```

On macOS or Linux, replace `.\gradlew.bat` with `./gradlew`.

## Run iOS

On a Mac, open `iosApp/iosApp.xcodeproj` in Xcode, select the `iosApp` scheme, choose an iPhone simulator, and run the app.

Xcode's build phase invokes `:shared:embedAndSignAppleFrameworkForXcode` to build and embed the shared `Shared` framework. For a physical device, configure your signing team through `TEAM_ID` in `iosApp/Configuration/Config.xcconfig` and check the target's Signing & Capabilities settings.

## Tests

Run the Android host tests, including the common tests:

```powershell
.\gradlew.bat :shared:testAndroidHostTest
```

Run the project checks:

```powershell
.\gradlew.bat check
```

On an Apple Silicon Mac, run the iOS simulator tests:

```sh
./gradlew :shared:iosSimulatorArm64Test
```

The common tests cover creating, editing, completing, and restoring notes. Each platform also has a test that reopens a persisted notebook file. Running the iOS simulator tests requires macOS and Xcode.

Composer UI regression checks can run on an isolated Android emulator with the debug APK installed and `adb` on PATH. Set `SIMNOTES_TEST_SERIAL` to its serial, then run `python -m unittest discover -s tests -v`. These checks replace SimNotes data on that emulator with a fixture.

The same command also checks policy-page parity and platform declarations.
With an isolated emulator selected it additionally tests offline legal-document
navigation, cancellation and persistence of data deletion, and privacy access
when notebook storage is corrupt.

## Go API

The Go API lives in `../api`. See the [repository README](../../README.md#run-the-go-api) for setup and tests.
