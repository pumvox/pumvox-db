# Contributing

Thanks for looking. Issues and pull requests are welcome.

## Ground rules

- **The cast engine has one answer.** Any change to its rules starts in `spec/cast-vectors.json`, and every SDK must
  pass the new vectors in the same pull request. Ports keep the tie rules in [docs/cast.md](docs/cast.md).
- **Read only.** Nothing in this repository signs, sends or holds anything. Pull requests that add signing, keys or
  transaction building will not be merged.
- **No new runtime dependencies** without a reason in the pull request. Today the TypeScript, Python and Go SDKs use
  their standard libraries only; the Rust SDK uses serde, serde_json and ureq.
- **Tests never touch the network.** Use a fake transport, the way the existing client tests do.

## Running the tests

```bash
cd sdk/typescript && npm install && npm run build && npm test
cd sdk/python && python -m pytest -q
cd sdk/go && go vet ./... && go test ./...
cd sdk/rust && cargo test
```

## Pull requests

- One change per pull request, with a line on what it does for someone using Pumvox.
- Commit messages follow Conventional Commits: `feat:`, `fix:`, `docs:`, `test:`, `ci:`, `chore:`.
- Add a line under a new heading in [CHANGELOG.md](CHANGELOG.md) when the change is visible to users.

## Reporting a problem

Open an issue with the command or call you ran, what you expected and what you got. For anything that could touch a
user's funds or keys, follow [SECURITY.md](SECURITY.md) instead.
