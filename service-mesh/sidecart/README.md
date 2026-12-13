# sidecart

Sidecar for the service mesh. It serves the API declared in
[`api/sidecart.yaml`](../../api/sidecart.yaml) and talks to the control plane
through a client generated from
[`api/control-plane.yaml`](../../api/control-plane.yaml).

## Code generation

`internal/api/` contains two generated files, produced with
[oapi-codegen](https://github.com/oapi-codegen/oapi-codegen):

- `sidecart.gen.go` — models + server interface (net/http), from
  `api/sidecart.yaml` (`internal/api/sidecart.yaml`)
- `controlplane.gen.go` — models + client, from `api/control-plane.yaml`
  (`internal/api/controlplane.yaml`)

Both configs map `format: uuid` to the stdlib `uuid.UUID`. The `tool`
directive in `go.mod` pins the oapi-codegen version, and
`internal/api/generate.go` holds the `//go:generate` directives.

To regenerate after changing a spec:

```sh
go generate ./...
```

## Using the control-plane client

```go
client, err := api.NewClientWithResponses("http://localhost:8080")

resp, err := client.RegisterWithResponse(ctx, api.RegisterJSONRequestBody{
    Service: "notes",
    Address: "127.0.0.1:9090",
})
if err != nil { /* network error */ }

switch {
case resp.JSON200 != nil:
    // LeaseResponse in resp.JSON200
default:
    // unexpected status: resp.Status()
}
```

The client depends on `github.com/oapi-codegen/runtime` (its pluggable JSON
codec) — the only runtime dependency of the generated code.
