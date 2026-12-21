# puffsy-module-hello

The starting point for a puffsy Module. It's a complete, working Module: a `/hello` Command whose `wave` subcommand waves at the channel or at someone and counts each member's waves in a Collection, and whose `top` subcommand lists the members who wave most.

Click **Use this template** on GitHub to start your own Module from it. Then follow [Getting started](https://github.com/trevorphillipscoding/puffsy-sdk/blob/main/docs/getting-started.md) in the puffsy SDK.

## What you need

- Go 1.26
- TinyGo 0.45 ([install](https://tinygo.org/getting-started/install/))
- A **public** GitHub repo. puffsy installs only Releases whose build attestation proves they came from that repo, and GitHub's attestations need a public repo on its free plans.

## Make it yours

1. Give the Go module your repo's path:

   ```sh
   go mod edit -module github.com/you/your-module
   ```

2. Rename the Command, write your subcommands, and update the tests.
3. Run the tests, then build and check a Release locally:

   ```sh
   go test ./...
   make release
   ```

## Release it

Push a tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The release workflow tests the Module, builds `module.wasm` with TinyGo, checks its manifest, attests the build, and publishes a GitHub Release with that one `.wasm` attached. A Server Admin then installs it with:

```
/puffsy install github.com/you/your-module
```

## Files

| File | Purpose |
|---|---|
| `hello.go` | The manifest and the handlers. |
| `hello_test.go` | Tests that drive `/hello` through `sdktest`, the SDK's fake puffsy. |
| `Makefile` | `make release` runs the same steps as the release workflow. |
| `.github/workflows/release.yml` | Builds, attests and publishes a Release when you push a tag. |
