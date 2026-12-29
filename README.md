# SimNotes

SimNotes keeps short notes and lists in notebooks on Android and iOS. Both apps save notes on the device, so you can keep writing offline. On Android, you can optionally sync with a server you host and share a library across devices.

## Using the app

Open a notebook from the overview. Each cover shows a preview of its first unfinished note. When you check off a note, it moves to **⋮ → View Done**. Tap **Restore** to put it back in its original place.

On Android, set up sync under **Notebooks → ⋮ → Server settings**. The first connection combines the notebooks on your phone with those on the server. Everyone connected to that server shares the same library. Once sync is enabled, tap the cloud in the Notebooks header to sync immediately. [Android sync setup](src/mobile/README.md#android-sync)

[Notebook overview](src/mobile/docs/notebook-overview/home.png) · [Android server settings](src/mobile/docs/notebook-overview/settings.png)

## Building the mobile apps

Open `src/mobile` in Android Studio and run the `androidApp` configuration on a device or emulator. The mobile guide covers SDK requirements, building the iOS app in Xcode, and running tests. [Mobile development guide](src/mobile/README.md)

## Running the sync server

For self-hosting, Docker Compose runs the Go API with a persistent SQLite volume. Choose Cloudflare Tunnel for a public HTTPS URL without opening an inbound port, or use NGINX on port 443 with a certificate you manage. [Deployment guide](deployment/README.md)

### Running without Docker

Install Go 1.27.3 or later and run these commands from the repository root. [Go module](src/api/go.mod)

```sh
cd src/api
go run ./cmd/api
```

In a second terminal, check that the server responds. On Windows PowerShell, use `curl.exe`.

```sh
curl http://localhost:8167/
```

A running server returns HTTP 200 with `{"status":"ok"}`. By default, the server listens on port 8167 on all network interfaces. Use the host computer’s LAN address to connect from a phone on the same network. For local-only development, start the server with `-listen localhost:8167`.

### Authentication and storage

Set `SIMNOTES_API_KEY` in the server’s environment to require authentication. Send the key as the value of the `Authorization` header for API requests, including the health check. An empty or unset key leaves the API open. Android requires HTTPS for connections that use an API key. [Android connection requirements](src/mobile/README.md#android-sync)

The Go server stores notebooks and notes in SQLite. When you start it from `src/api`, it creates or opens `src/db/sim_notes.db`. Use `-db-path` with an absolute path to reuse the same database when running the server from another directory. On Unix, the server creates database directories with mode `0700` and requires an existing custom directory to be accessible only to its owner. On Windows, restrict the directory to the account running the server.

### Development commands

Run these commands from `src/api`.

| Command | What it does |
| --- | --- |
| `go run ./cmd/api -env dev` | Starts the server with Swagger UI and the OpenAPI specification |
| `go test ./...` | Runs the backend tests |
| `go build -o bin/simnote.exe ./cmd/api` | Builds a Windows executable |

If you use Make, `make run`, `make dev`, and `make test` are shortcuts. In dev mode, open Swagger UI at [localhost:8167/docs](http://localhost:8167/docs). If the API requires a key, enter it using **Authorize** before trying an API request.

### Logs

The server writes JSON logs to stderr and appends the same records to `logs/simnotes.log` relative to the working directory. It creates the parent directory if needed. If it can’t open the log file, startup fails and reports the error on stderr.

```sh
go run ./cmd/api -env dev -log-file logs/dev.log -log-level info
```

Use `-log-file` to choose another location and `-log-level` to adjust the amount of detail. The default is `info`. Use `warn` to keep client and server failures or `error` to keep server failures only. The server also accepts `debug` and `trace`.

Each completed request records its ID, method, route template, response status, bytes written, and duration. At `debug` level, the server also logs when requests start. If a handler panics, the server logs the panic type and stack under the same request ID. Logs omit note and checklist content, raw URLs, query strings, and headers. To rotate the log, stop the server, archive the file, and restart it.

### API endpoints

The API calls notebooks *checklists*. See the [OpenAPI specification](src/api/cmd/api/openapi.yml) for request and response details.

| Method | Path | Action |
| --- | --- | --- |
| GET | / | Check whether the server is running |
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

## Project history

The original architecture sketch and mobile wireframes show early design ideas. The old Python API prototype is also archived. [Architecture sketch](docs/SimNotes.svg) · [Historical wireframes](docs/wireframes/README.md) · [Python prototype](archive/api)
