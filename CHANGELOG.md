# Changelog

Every release of this repository. Dates are UTC.

## 0.1.0, 2026-12-14

The first public release.

- **SDKs** in TypeScript, Python, Go and Rust, each with:
  - a client for every public read of the API: the board, a coin, its holders with funders, the dev's bag, search,
    many coins at once, quotes, holdings, SOL in USD, the license, and the reel read batch by batch into a whole film;
  - the cast engine, the same one the site runs, tested against shared vectors;
  - funder clusters for the top 50 holders;
  - a terminal film renderer;
  - the `pumvox` CLI: `board`, `coin`, `film`, `cast`, `funders`, `quote`, `search`, `license`.
- **Docs** for the API, the film, the cast, the funders, the four screens, the 3D glasses, the way in, the Director's cut
  and the architecture.
- **spec/cast-vectors.json**: the cast engine's reference answers, used by every SDK's tests.
- **CI** runs all four test suites on every push and pull request.
