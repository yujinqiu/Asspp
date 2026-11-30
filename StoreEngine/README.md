# Bundled App Store engine

This Go module accepts one JSON request on stdin and emits newline-delimited JSON progress/result events on stdout. A process handles one request and exits. There are no network listeners, credential arguments, shell commands, or automatic account discovery.

Swift `ModernStore` serializes operations and stores the opaque returned state in a separate local Keychain entry for each account. State contains Store tokens, AMD provisioning and cookies. The Go keychain is memory-only; the original Apple password is removed before returning a session. Account replacement or deletion invalidates in-flight state writes.

Operations include login, explicit import of the existing ipatool session, account inspection, free-license acquisition, official package download, version history and version metadata. Import only reads the original ipatool Keychain/cookie storage. Authentication and signing use the pinned upstream library; this module does not implement Apple's algorithms.

Downloads report progress, receive cancellation through SIGTERM/context and preserve upstream HTTP range validation. Swift validates package identity/platform before final placement and keeps partial files for paused downloads.

Mobile download completion includes two required SDK operations: `Download`, then `ReplicateSinf` with the returned authorization data and destination path. A successful transfer alone is not an installable licensed package. Authorization-write errors must propagate before Swift marks the package completed. Native Mac packages with no mobile SINF follow the SDK's Mac packaging path.

Build with `go build -trimpath`. `Resources/Scripts/build.store-engine.sh` embeds the result in `Asspp.app/Contents/Helpers`. CI pins dependencies with go.mod/go.sum and runs `go test -race ./...`. Never print or commit a real helper response: opaque state is private authentication data.

Upstream: https://github.com/majd/ipatool (MIT). The pinned commit includes local modern authentication and the restore-image User-Agent compatibility fix.

The `go.mod` replacement pins https://github.com/yujinqiu/ipatool at `fac94c767e45`: base `f137223276dd` with upstream storefront fix `3b02b4c55576` backported. Apple's legacy availableStoreFronts endpoint now returns 404; the resolver reads the account-scoped bag, validates its actual country/ID, and uses only a trusted Apple list URL when necessary. This keeps the fix independent of unrelated authentication and purchase changes in newer upstream revisions.

`ASSPP_LIVE_STORE_TEST=1 go test -run TestLiveMuzeStorefrontLookup -v` exercises the live public Muze listing without credentials. Ordinary tests remain offline.
