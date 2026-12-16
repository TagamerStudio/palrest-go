# Compatibility

`palrest-go` targets Palworld game versions. The REST API reference version is
recorded as the schema source and may lag behind the game.

| palrest-go | Palworld | REST API reference | Fixtures | Status |
|------------|----------|--------------------|----------|--------|
| v0.4.x     | v1.1.0   | 1.1.0              | testdata/contract/v1.1.0 | documented |

Compatibility target: Palworld v1.1.0.

## Policy

- The Palworld game version is the primary compatibility axis.
- Fixtures are named after the Palworld game version they target.
- Hotfixes without API changes do not require a new fixture; update the
  compatibility target and status in this file instead.
- `documented` means based on the reference and patch notes; `tested` means
  verified against a live server.
- Fields observed on game servers but missing from the reference are tracked in
  the Go types and fixtures, but they are best-effort: a type change can fail
  decoding for the whole response.
- The REST API reference version documents schema provenance, not a
  compatibility promise.

## Notes

- Palworld v1.1.0 documents the same REST API endpoints and schemas as 1.0.4.
- The v1.1.0 admin command `/DestroyPlayerBuilding` is not a REST endpoint and
  is not covered by this library.
- `FishingDifficultyRate` comes from the server configuration documentation;
  it is tracked as a best-effort observed setting in `ServerSettings`.
- The v1.0.4 fixture directory was renamed to v1.0.5 once to migrate from
  API-reference naming to game-version naming. The v1.1.0 fixtures are carried
  forward from that schema because no documented REST changes were introduced.
- The current fixtures were built from the official API reference 1.0.4 plus
  observed fields; they are not a live capture of a v1.1.0 server.
- Fixture provenance is recorded in `testdata/contract/v1.1.0/README.md`.
