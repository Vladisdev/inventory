# Inventory Service

Add your gRPC contract under `proto/`, then run `task gen` and `task tidy`.
Buf writes Go bindings under `pkg/proto/` using the same directory structure.
Request validation uses Protovalidate. Generation also exports Protobuf schemas
to `bin/proto-deps/` for editor import paths.

From the repository root, use Go 1.27.1 and [Task](https://taskfile.dev/).

| Command | Purpose |
| --- | --- |
| `task gen` | Generate Go bindings from Protobuf with Buf |
| `task fmt` | Format Go and Protobuf files |
| `task fmt:check` | Verify Go and Protobuf formatting |
| `task lint` | Lint the module |
| `task test` | Run Go tests with the race detector |
| `task build` | Compile Go packages |
| `task tidy` | Update module dependencies |
| `task proto:breaking` | Check Protobuf compatibility against the previous tag |
| `task check` | Format check, lint, test, and build |
| `task check:generated` | Check the committed bindings and module metadata |

## Configuration

| Environment variable | Default | Purpose |
| --- | --- | --- |
| `INVENTORY_GRPC_ADDR` | `:50051` | gRPC listen address |

The service registers the standard gRPC health service and server reflection.
`ListParts` returns parts ordered by UUID.

## Releases

Set `origin` to the standalone remote matching the module path
(`git@github.com:Vladisdev/inventory.git`). Run `task check:generated`
and `task check` on the release commit, then tag and push it.

```sh
git tag -a v1.0.5 -m "Release v1.0.5"
git push origin v1.0.5
```
