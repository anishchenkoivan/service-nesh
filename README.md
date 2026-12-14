# Service Mesh MVP

A minimalistic service mesh: every app runs next to a sidecart (Go agent + nginx) that mediates all HTTP traffic; a control plane tracks the world state and pushes routing config to the affected sidecars — no restarts.

| Component | Description |
|---|---|
| `control-plane` | Registration + heartbeats, in-memory world state, service rules, config recompute + push |
| `sidecart` | Registers with the control plane, receives config on `POST /config`, renders nginx config, validates (`nginx -t`) and applies it atomically (swap + graceful reload) |

| Default Port | Purpose |
|---|---|
| 9000 | control plane API |
| 9100 | sidecart agent API (`POST /config`) |
| 8443 | sidecart outbound listener (app → sidecar, plain HTTP) |
| 8444 | sidecart inbound listener (mesh → sidecar) |
| 8080/8081 | notes/email app ports |

## How the mesh is used

- Apps call outbound services through the sidecar using the service name as URL prefix: `http://localhost:8443/<service-name>/<path>` (the sidecar strips the prefix). For the notes app: `EMAIL_SERVICE_URL=http://localhost:8443/email-service`.
- Each sidecart registers itself: `service`, `manageAddress` (where the control plane pushes config), `servicePath` (the service's mesh address), `servicePort` (its inbound listener, 8444). It heartbeats every ~5 s and re-registers on failure.
- Traffic is policy-controlled: the control plane rules (`notes-control-plane/config.yaml`) define who may call whom — `inbound-services` on a service lists the services allowed to call it. The control plane derives outbound config for each sidecar and pushes it when the world changes (new instance, scale up/down).

To add a service to the mesh: give it a `.env` with `SERVICE_NAME` and `APP_PORT`, add a compose entry for the app plus a sidecar sharing its network namespace, and list it in the control plane rules.

## Running with docker compose

Two instances of each sample service run behind their sidecars, plus the control plane:

```sh
docker compose up --build -d
```

Verify the mesh:

```sh
curl -X POST http://localhost:8080/notes \
  -H 'Content-Type: application/json' \
  -d '{"title":"hello","content":"through the mesh"}'
docker compose logs email-service-1 email-service-2 | grep Delivering
```

The note is delivered by one of the two email instances through the mesh (nginx round-robin).

Configuration lives in `.env` files next to each component's dockerfile: app envs in `notes-service/.env` / `email-service/.env`, sidecart defaults in `service-mesh/sidecart/.env`, control plane in `notes-control-plane/.env` + `notes-control-plane/config.yaml`.
