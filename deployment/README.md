# Deploying the SimNotes sync server

Choose one Docker Compose setup. **Cloudflare Tunnel** connects directly to the API without publishing a host port. **NGINX** serves HTTPS on port 443 using a certificate you supply. Both run the same Go server and use the same SQLite volume. Stop one stack before starting the other.

Run the commands below from the repository root with Docker Compose v2.

## Prepare the API

1. Copy [api.env.example](../src/api/api.env.example) to `src/api/api.env` if you don't already have one. Set `SIMNOTES_API_KEY` to a long, random secret. Leaving it blank gives anyone who can reach the server access to the shared library.
2. Create the external volume once with `docker volume create simnotes-data`. Compose mounts it at `/data`. The database lives at `/data/sqlite/sim_notes.db` inside the API container. An existing volume with this name is reused.

## Cloudflare Tunnel

Copy [cloudflare.env.example](../src/api/cloudflare.env.example) to `src/api/cloudflare.env` and set `TUNNEL_TOKEN` to your tunnel token. Only the API needs `SIMNOTES_API_KEY`.

In Cloudflare, route your public hostname to the HTTP service **`http://api:8167`**. If you previously routed the tunnel to `http://nginx:80`, update that target. The [default stack](../src/api/docker-compose.yml) now connects directly to the API.

```sh
docker compose -f src/api/docker-compose.yml up -d --build
```

If Compose reports the old NGINX container as an orphan, check that it's the only orphan before adding `--remove-orphans` to the command. For routine starts, you can still run `docker compose up -d` from `src/api`.

## NGINX with your own certificate

Point your hostname at the Docker host and make TCP port 443 reachable. The [NGINX stack](nginx/compose.yaml) needs that port free. It requires no Cloudflare account or token.

Place the certificate chain and matching private key for your hostname in the following files. Use actual files so both are readable inside the mounted directory.

```text
deployment/nginx/certs/fullchain.pem
deployment/nginx/certs/privkey.pem
```

The directory is ignored by Git. Keep the private key accessible only to the deployment account and the container. The [proxy configuration](nginx/nginx.conf) accepts HTTPS for a single site and forwards requests to `http://api:8167` on the Compose network.

```sh
docker compose -f deployment/nginx/compose.yaml up -d --build
```

Manage certificate issuance and renewal separately. After replacing the files, run `docker compose -f deployment/nginx/compose.yaml exec nginx nginx -s reload`.

## Verify and connect

Replace the hostname below and set `SIMNOTES_API_KEY` in your terminal to the same value as in `api.env`. Compose reads that file for the container only.

```sh
curl -i -H "Authorization: $SIMNOTES_API_KEY" https://notes.example.com/
```

In PowerShell, use `curl.exe -i -H "Authorization: $env:SIMNOTES_API_KEY" https://notes.example.com/`. Expect HTTP 200 and `{"status":"ok"}`. Repeat without the header to check that unauthenticated requests are rejected.

In [Android Server settings](../src/mobile/README.md#android-sync), enter the public HTTPS URL and the API key. The tunnel token stays on the server.

To stop the stack, use the same `docker compose -f` command with `down` in place of `up` and its options. The external volume survives shutdown. Back it up with the API stopped before migrating hosts.
