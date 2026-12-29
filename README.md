# SimNotes

SimNotes is a project for keeping short notes in notebooks, with Android as the first client and a server you can host yourself. The first milestone is a shared shopping list you can update even when your phone is offline.

## Product vision

- Browse notebook covers with previews of unfinished notes, then open a notebook to read, add, or edit notes. A checked note clears from the active list and remains available in that notebook's **View Done** screen.
- Edit on Android while offline, then sync with a server you configure in settings. Tap the cloud in the Notebooks header to sync immediately.
- Keep the notebooks black, gray, and white with Comic Neue lettering. Reserve color for Android sync status and the HTTP warning. A browser client or extension is a possible follow-up.
- Run the Go service in a container with a database for persistent storage. The sketch explores Nginx in front of the service and a setup command for generating credentials for the mobile client. HTTPS and client authentication are planned.

## Original architecture sketch

![SimNotes sketch showing the Android notebook overview and editor, offline sync, and a self-hosted Go service backed by a database](docs/SimNotes.svg)

The sketch and [original mobile wireframes](docs/wireframes/README.md) are historical. See the [current notebook overview](src/mobile/docs/notebook-overview/home.png) and [Android server settings](src/mobile/docs/notebook-overview/settings.png) for the implemented design.

## Current status

The Go API is the active backend. It stores checklists and their notes in SQLite and keeps them across restarts. The Python prototype is archived under [archive/api](archive/api).

The Android and iOS apps support creating notebooks, editing notes, and restoring completed notes from **View Done**. Both apps save notes locally and work offline. Android also supports optional [self-hosted sync](src/mobile/README.md#android-sync).

## Mobile

Open [src/mobile](src/mobile) in Android Studio and run the `androidApp` configuration on an emulator or device. See the [mobile README](src/mobile/README.md) for SDK requirements, iOS setup, and test commands.

## Run the Go API

Install Go 1.27.3 or later as required by [go.mod](src/api/go.mod). Run these commands from the repository root.

```sh
cd src/api
go run ./cmd/api
```

The server listens on port `8167` on all network interfaces by default. Run `curl http://localhost:8167/` (or `curl.exe` in Windows PowerShell) to check that it returns HTTP 200 with `{"status":"ok"}`. To reach it from another device on the same network, use the computer's LAN address, such as `http://10.98.52.72:8167/`. You can restrict it to the local computer with `-listen localhost:8167`. Binding all interfaces makes the API reachable on every network connected to the computer, so use it only on trusted networks. API authentication is disabled unless `SIMNOTES_API_KEY` is set.

The server opens `../db/sim_notes.db` relative to its working directory. When launched from `src/api`, it creates or opens `src/db/sim_notes.db` at startup. A new database starts empty. For a compiled server, pass `-db-path` with an absolute filename and reuse it across launches.

On Unix, the server restricts the default database directory and creates new database directories with mode `0700` to protect the database and SQLite journal files. An existing custom database directory must already be accessible only to its owner. On Windows, use a directory whose access permissions are restricted to the service account.

Run `go run ./cmd/api -env dev` to enable [Swagger UI](http://localhost:8167/docs). The compiled binary also accepts `-env dev`.

To enable API authentication, set `SIMNOTES_API_KEY` in the server process environment before starting it. Send the raw key in the `Authorization` header for every API operation, including the health check. An unset or empty variable leaves API authentication disabled. In dev mode, open Swagger UI without a key and use **Authorize** to enter the key for API requests.

From `src/api`, run `go test ./...` for the full backend test suite. If you have Make, use `make run` or `make test` as shortcuts. To build a runnable Windows binary, use `go build -o bin/simnote.exe ./cmd/api`.

### API logs

The API writes one JSON record per line to stderr and appends the same records to `logs/simnotes.log` relative to the working directory. It creates the parent directory if needed. If the file cannot be opened, startup exits with an error on stderr.

```sh
go run ./cmd/api -env dev -log-file logs/dev.log -log-level info
```

`-log-file` accepts an absolute or relative path. `-log-level` defaults to `info`. Use `warn` to retain client and server failures or `error` to retain server failures only. `trace` and `debug` are also accepted.

Request completion records include a server-generated request ID, HTTP method, route template, response status, bytes written, and duration in milliseconds. At `debug` level, the API also records when each request starts. Handler panics record the stack and panic type under the same request ID. Logs omit note and checklist content, raw URLs, query strings, and request headers. Log files grow as the server runs. To rotate a file, stop the API, archive the file, and restart the API.

### Endpoints

| Method | Path | Action |
| --- | --- | --- |
| GET | / | Health Check |
| GET | /sync | Read the library, server ID and revision |
| POST | /sync | Apply a complete library at a matching revision and return the current snapshot |
| GET | /checklists | List checklists with their notes |
| POST | /checklists | Create a checklist |
| GET | /checklists/{checklist_id} | Read a checklist |
| PUT | /checklists/{checklist_id} | Rename a checklist |
| DELETE | /checklists/{checklist_id} | Delete a checklist and its notes |
| GET | /checklists/{checklist_id}/notes | List notes in a checklist |
| POST | /checklists/{checklist_id}/notes | Create a note |
| GET | /checklists/{checklist_id}/notes/{note_id} | Read a note |
| PUT | /checklists/{checklist_id}/notes/{note_id} | Replace a note's editable fields |
| DELETE | /checklists/{checklist_id}/notes/{note_id} | Delete a note |
| GET | /notes | List all notes as `{"notes": [...]}` |
| GET | /docs | Redirect to Swagger UI in dev mode without an API key |
| GET | /openapi.yaml | Serve the OpenAPI specification in dev mode without an API key |
