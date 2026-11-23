# Inventory Service

Go bindings for the inventory gRPC API. The contract lives in
`proto/inventory/v1/`, and clients and servers use
`github.com/Vladisdev/inventory_service/pkg/proto/inventory/v1`. This project
currently provides the contract and bindings.

From the repository root, use Go 1.27.1 and [Task](https://taskfile.dev/).

| Command | Purpose |
| --- | --- |
| `task gen` | Generate Go bindings from Protobuf with Buf |
| `task fmt` | Format Protobuf and Go helper files |
| `task lint` | Lint the module |
| `task test` | Run Go tests |
| `task build` | Compile generated Go packages |
| `task tidy` | Update module dependencies |
| `task check` | Lint, test, and build |
| `task check:generated` | Check the committed bindings and module metadata |

## Releases

Set `origin` to the standalone remote matching the module path
(`git@github.com:Vladisdev/inventory_service.git`). Run `task check:generated`
and `task check` on the release commit, then tag and push it.

```sh
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```
