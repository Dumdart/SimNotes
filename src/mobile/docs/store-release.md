# SimNotes store release

Prepared 30 November 2026 for the offline mobile app. This is a submission
workbook, not a guarantee of store approval. The separate prototype API is not
connected to this app. Do not describe this release as syncing or self-hosted.

## Items that still block submission

Hosting and contact follow-up: [GitHub issue #2](https://github.com/Dumdart/SimNotes/issues/2).

- Publish `docs/store-site/` on a stable, public HTTPS host. No website has been
  provided. Use its `privacy.html` URL in both consoles and `support.html` as the
  App Store support URL. Google requires a non-editable, publicly accessible,
  non-geofenced privacy page, including for apps that collect no data. An
  editable GitHub issue is a work tracker, not the final privacy-policy URL.
- Supply a monitored support email for Google Play. The Git author address in
  `pyproject.toml` is a GitHub noreply address and is not a support mailbox.
  The in-app policy currently uses the public GitHub issue tracker as its
  inquiry mechanism. Add the real mailbox to the policy and support document
  when available, then regenerate the pages.
- Confirm the publisher details for Paul Thumfart in both developer accounts,
  including any address, phone, identity verification, and regional trader
  disclosures required by the consoles. Complete applicable legal review for
  the countries where you distribute the app.
- Confirm and reserve the existing identifiers: Android `android.simnotes` and
  iOS `android.simnotes.SimNotes`. The iOS identifier no longer changes with the
  signing team. Check identifier availability before the first store release;
  changing it creates a different installation with separate data.
- Configure your private Android upload key and Apple signing team. Do not
  commit keys, profiles, passwords, or account credentials.
- Build and run the actual iOS application on macOS/Xcode, including iPhone
  and iPad, review its generated privacy report and native SDK notices, and
  validate an archive in Xcode Organizer. Kotlin compilation on Windows does
  not verify the Swift app, asset packaging, signing, or App Store validation.
- Capture current store-sized screenshots from the final Android and iOS app.
  The Google Play 1024 x 500 feature graphic is ready in
  `docs/brand/google-play-feature.png`. Existing verification sheets are
  development evidence, not store screenshots.
- Complete content ratings, target audience, pricing, distribution regions,
  store privacy forms, and any testing requirement shown for your account.
  Run Google Play pre-launch checks and TestFlight before production release.

## Policy and support pages

The source of truth is `shared/src/commonMain/composeResources/files/`:
`privacy_policy.txt`, `terms_of_use.txt`, `support.txt`,
`third_party_notices.txt`, and `comic_neue_ofl.txt`. The app reads them offline
from **Notebooks > information button (About & privacy)**. The documents remain
accessible if saved notebooks cannot be opened.

After editing any document, run from `src/mobile`:

```powershell
python scripts/build_policy_site.py
python scripts/build_policy_site.py --check
```

Deploy the generated directory as plain static HTML. It has no analytics,
remote fonts, cookies, scripts, or login. A host may still keep web-server logs;
review and disclose the chosen host's practices before publication. Visit each
public URL without signing in and on a phone. Update both the bundled text and
public pages before distributing any change in data practices.

## Store privacy answers for this version

| Question | Answer and evidence |
| --- | --- |
| App Store data collection | Data Not Collected for the app's current behavior; no notes or identifiers are sent to the developer. Verify the final binary and any later SDK changes. |
| Google Play collection/sharing | No user data collected off-device or shared by the app. Complete the Data safety form even with this answer. |
| Tracking / ads / advertising ID | None. No tracking permission or advertising SDK. |
| Account or sign-in | None. Reviewers can use every feature immediately; account deletion is not applicable. |
| Local content | Notebook names, note text, random note/notebook IDs, order, and Done status in app-private `notebooks.json`. |
| Retention and deletion | User controls retention. Individual deletion and confirmed Delete all notes remove saved content; tests reopen the file to verify deletion. Done only hides notes. Existing OS backups are separate. |
| Backups | OS backup/transfer may include the notebook file. Android rules restrict the backup to that file. iOS Application Support remains eligible for system backup. |
| Encryption | OS protection only; no separate app encryption and no app network transfer. Do not claim end-to-end encryption or forensic secure erasure. |
| Permissions | No Internet or personal-data permissions. The merged Android manifest has only AndroidX's app-private signature permission for internal receiver protection. No contacts, camera, microphone, photos, location, notifications, or advertising ID access. |
| Support | User-initiated browser link to public GitHub issues. No note content is attached automatically. GitHub processes submissions separately. |
| Payments | No in-app purchase or subscription code in this version. |

The iOS app contains `PrivacyInfo.xcprivacy` in the Xcode synchronized source
folder, with no collection/tracking, file-timestamp access for app-container
files (`C617.1`), and elapsed-time access for rendering/animation (`35F9.1`).
The shared framework is static, so its code is linked into the app executable.
Check the final archive for required reasons in every executable/framework;
dependency changes can alter them. Do not add unused categories speculatively.
Open-source notices and the full Comic Neue license are available offline.
Android packaging preserves upstream license/notice resources. Review the
resolved iOS renderer and its transitive native notices before distribution.

## Android release

Use JDK 21 and the configured Android SDK. The current compile and target SDK
are 37, minimum SDK 29; confirm Play's current accepted target in the console.
Debug builds retain the existing application ID and data. UI tooling is only
included through the Android app's debug dependency.

Configure these environment variables in your local shell or CI secret store:

| Variable | Value |
| --- | --- |
| `SIMNOTES_UPLOAD_STORE_FILE` | Absolute path to your private upload keystore |
| `SIMNOTES_UPLOAD_STORE_PASSWORD` | Keystore password |
| `SIMNOTES_UPLOAD_KEY_ALIAS` | Upload-key alias |
| `SIMNOTES_UPLOAD_KEY_PASSWORD` | Key password |

Release APK/AAB packaging fails with an actionable error when signing variables
are missing; it does not silently emit an unsigned store artifact. Debug builds
and lint do not need these secrets. With your real upload key configured:

```powershell
.\gradlew.bat :shared:testAndroidHostTest check :androidApp:lintRelease :androidApp:bundleRelease
```

The bundle is `androidApp/build/outputs/bundle/release/androidApp-release.aab`.
Verify its signature and use Play App Signing. Increase `versionCode` for every
subsequent upload; update `versionName` and the iOS versions together. Current
versions are 1 / 1.0. Check supported native page sizes and device compatibility
in Play's bundle explorer if any native dependencies are introduced.

## iOS release

On a Mac, configure `TEAM_ID` in `iosApp/Configuration/Config.xcconfig` locally,
or provide it through your signing setup. Use a current supported Xcode with
an SDK accepted by App Store Connect (Apple's minimum since 28 April 2026 is
Xcode 26 and iOS 26 SDK). The deployment target remains iOS 18.2.

```sh
./gradlew :shared:iosSimulatorArm64Test
```

Open `iosApp/iosApp.xcodeproj`. Run the app on iPhone and iPad, check icons,
large text, offline policy access, note editing, Done/Restore, deletion
confirmation, and persistence after reopening. Archive for a generic iOS
device, inspect bundled resources and privacy report, validate, and distribute
to TestFlight. Upload required screenshots, support/privacy URLs, contact
details, encryption/export answers based on the actual archive, and age rating.
Use Apple's standard EULA unless you deliberately supply a reviewed custom one.

## Listing copy

Name: **SimNotes**

Apple subtitle: **A quiet place for your notes**

Google Play short description: **Write notes, keep notebooks, and find your thoughts offline.**

Full description:

> Make room for your thoughts with SimNotes. Create notebooks for ideas,
> reading, recipes, or everyday notes, then write and edit at your own pace.
>
> Keep the page clear by moving finished notes into each notebook's Done view.
> Restore them whenever you need them, in their original order.
>
> Your notes are saved on your device and work offline from the first launch.
> There are no accounts, ads, or analytics in this version. Your operating
> system's backup settings may include your notes.
>
> Read privacy information inside the app and delete all saved notebooks and
> notes whenever you choose.

Suggested category: Productivity. Complete the age/target-audience questionnaires
from actual functionality; local private text is not a public sharing service.

Reviewer notes: No login, server, or special configuration is required. Create
a notebook, add a note, check it, and choose the notebook menu > View Done >
Restore. Use the information button on the Notebooks screen for policies and
confirmed local-data deletion. All note operations and legal documents work
offline. The support website opens an external browser only on request.

## Verified on Windows

- Android debug APK build, full Gradle `check`, and release lint passed.
  Release lint reported zero errors; remaining warnings concern dependency
  updates and legacy launcher-resource shapes/duplication.
- Nine common/Android host tests passed, including on-disk deletion persistence
  and preserving saved notes when a deletion write fails.
- All 13 Python mobile checks passed: seven UI flows on an isolated API 36
  Pixel 7 emulator with Wi-Fi and mobile data disabled, plus six policy/asset
  checks. This includes all legal documents, confirmed deletion after restart,
  cancellation, corrupt-storage privacy access, and existing composer flows.
- All 12 API regression tests passed with `PYTHONPATH=src` from the repository
  root. The API code was not changed.
- Both iOS Kotlin targets and simulator test sources compiled. Xcode app
  build, simulator execution, native privacy report, signing, and archive
  validation remain unverified and require macOS.
- `:androidApp:bundleRelease` correctly failed at `validateReleaseSigning`
  without upload credentials. A store-signed release bundle has not been built.

Captured from the verified Android app: [logo and notebooks](android-logo.png),
[About & privacy](android-privacy.png), and [privacy policy](android-privacy-policy.png).

## Official references

- [Apple App Review Guidelines, including 5.1.1](https://developer.apple.com/app-store/review/guidelines/)
- [Apple privacy manifest requirements](https://developer.apple.com/documentation/bundleresources/describing-use-of-required-reason-api)
- [Kotlin/Compose privacy-manifest guidance](https://kotlinlang.org/docs/multiplatform/multiplatform-privacy-manifest.html)
- [Apple SDK minimum requirements](https://developer.apple.com/news/upcoming-requirements/?id=04282026a)
- [Google Play User Data policy](https://support.google.com/googleplay/android-developer/answer/10144311)
- [Google Play Data safety declarations](https://support.google.com/googleplay/android-developer/answer/10787469)
- [Play setup, contact email, signing, and listing requirements](https://support.google.com/googleplay/android-developer/answer/9859152)
- [Android system backup rules](https://developer.android.com/identity/data/autobackup)
