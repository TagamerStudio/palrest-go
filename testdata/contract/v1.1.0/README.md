# Palworld v1.1.0 contract fixtures

- Palworld game version: v1.1.0
- REST API reference source: 1.1.0
- v1.1.0 documents the same REST API endpoints and schemas as 1.0.4.
- The fixture files were carried forward from the v1.0.5 schema (reference
  1.0.4 plus observed fields); they are not a live capture of a v1.1.0 server.
- `settings.json` covers every field in `ServerSettings`, including observed
  fields that are absent from the reference, such as `BaseCampMaxNumInGuild`.
- `FishingDifficultyRate` comes from the server configuration documentation and
  is tracked as a best-effort observed setting; its fixture value is illustrative.
- `game-data.json` contains complete `Character` and `PalBox` actor payloads.
- Payload values are illustrative, not a live capture.

The admin command `/DestroyPlayerBuilding` added in v1.1.0 is not a REST
endpoint and is not covered by this library.

The GET contract tests compare the full decoded-and-re-encoded JSON with these
fixtures. This checks field mappings without requiring every field at runtime.

When a game release changes the API, add a new versioned directory and update
`COMPATIBILITY.md`.
