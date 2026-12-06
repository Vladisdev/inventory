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
| `task lint` | Lint the module |
| `task test` | Run Go tests |
| `task build` | Compile Go packages |
| `task tidy` | Update module dependencies |
| `task check` | Lint, test, and build |
| `task check:generated` | Check the committed bindings and module metadata |

## Releases

Set `origin` to the standalone remote matching the module path
(`git@github.com:Vladisdev/inventory.git`). Run `task check:generated`
and `task check` on the release commit, then tag and push it.

```sh
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```
