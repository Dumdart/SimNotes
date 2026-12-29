# Deploying the SimNotes sync server

Choose one Docker Compose setup. **Cloudflare Tunnel** connects directly to the API without publishing a host port. **NGINX** serves HTTPS on port 443 using a certificate you supply. Both run the same Go server and use the same SQLite volume. Stop one stack before starting the other.

Run the commands below from the repository root with Docker Compose v2.

## Prepare the API

1. Copy [api.env.example](../src/api/api.env.example) to `src/api/api.env` if you don't already have one. Set `SIMNOTES_API_KEY` to a long, random secret before you publish the server. Leaving it blank gives anyone who can reach the server access to the shared library.
2. Create the external volume once with `docker volume create simnotes-data`. Both stacks mount this volume at `/data` and use `/data/sqlite/sim_notes.db`. Compose reuses an existing volume with this name. A database from a Go server run outside Docker lives separately, by default at `src/db/sim_notes.db`.

## Cloudflare Tunnel

Create a remotely managed tunnel and copy its token to `TUNNEL_TOKEN` in `src/api/cloudflare.env`. Use [cloudflare.env.example](../src/api/cloudflare.env.example) as a template. Keep the tunnel token in `cloudflare.env` and the API key in `api.env`.

In Cloudflare, add a published application route for your hostname with the origin service **`http://api:8167`**. Cloudflare serves HTTPS for the public hostname and `cloudflared` reaches `api` on the Compose network. If you previously routed the tunnel to `http://nginx:80`, update the origin service. [Cloudflare published applications](https://developers.cloudflare.com/cloudflare-one/networks/connectors/cloudflare-tunnel/routing-to-tunnel/)

```sh
docker compose -f src/api/docker-compose.yml up -d --build
```

If Compose reports the old NGINX container as an orphan, verify it belongs to the earlier SimNotes stack before removing it. For routine starts, you can also run `docker compose up -d` from `src/api`.

## NGINX with your own certificate

Point your hostname at the Docker host and make TCP port 443 reachable. The [NGINX stack](nginx/compose.yaml) needs that port free. It requires no Cloudflare account or token.

Place the certificate chain and matching private key for your hostname in the following files. Use actual files so both are readable inside the mounted directory.

```text
deployment/nginx/certs/fullchain.pem
deployment/nginx/certs/privkey.pem
```

The directory is ignored by Git. Keep the private key accessible only to the deployment account and the container. The [proxy configuration](nginx/nginx.conf) accepts HTTPS for a single site and forwards requests to `http://api:8167` on the Compose network.

Android uploads the whole library in each sync. NGINX accepts requests up to 32 MiB at `/sync` and returns HTTP 413 for larger requests. If your library needs more space, increase `client_max_body_size` in the sync location and reload NGINX. Other routes use the default 1 MiB limit. [NGINX request body limits](https://nginx.org/en/docs/http/ngx_http_core_module.html#client_max_body_size)

```sh
docker compose -f deployment/nginx/compose.yaml up -d --build
```

Manage certificate issuance and renewal outside Compose. After replacing the certificate files or editing the proxy configuration, validate it and reload NGINX. During API-only updates, NGINX refreshes the API container address through Docker DNS.

```sh
docker compose -f deployment/nginx/compose.yaml exec nginx nginx -t
docker compose -f deployment/nginx/compose.yaml exec nginx nginx -s reload
```

## Verify and connect

Replace the hostname below and set `SIMNOTES_API_KEY` in your terminal to the same value as in `api.env`. Compose reads that file for the container only.

```sh
curl -i -H "Authorization: $SIMNOTES_API_KEY" https://notes.example.com/
```

In PowerShell, use `curl.exe -i -H "Authorization: $env:SIMNOTES_API_KEY" https://notes.example.com/`. Expect HTTP 200 and `{"status":"ok"}` with the configured key, and HTTP 401 without it.

In [Android Server settings](../src/mobile/README.md#android-sync), enter the public HTTPS URL and the API key. The tunnel token stays on the server.

## Operate and switch stacks

Use the active stack's Compose file with `ps` to check service status or `logs api` to inspect server startup and request logs. For example, `docker compose -f src/api/docker-compose.yml logs api` shows the API logs for the tunnel stack.

To switch, run `docker compose -f <active-compose-file> down` before starting the other stack. The external `simnotes-data` volume survives shutdown and the next stack opens the same database. A different Docker host needs its own copy of the data. Stop the API before backing up the volume for a host migration.
