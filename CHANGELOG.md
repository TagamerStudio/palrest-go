# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html);
while on `v0.x`, breaking changes bump the minor version.

## [Unreleased]

## [0.5.0] - 2026-12-16

### Breaking Changes
- `Actor.MarshalJSON` removed; `Actor` remains decode-only for the flat API
  payload and its standard encoding nests the typed payloads.

### Changed
- URL validation errors no longer echo the sanitized authority; they name the
  rejected component without including any part of the input.
- CI runs lint, formatting, vet and coverage once on Go 1.27; the Go 1.26 job
  runs tests only. The lint timeout comes from `.golangci.yml`, and release
  checks are filtered by the `github-actions` app.
- Pruned redundant tests and switched write-payload checks to semantic JSON
  comparison.
- Corrected fixture provenance metadata and `make check` documentation after
  the v0.4.2 compatibility update.

## [0.4.2] - 2026-12-16

### Added
- `ServerSettings.FishingDifficultyRate` as a best-effort observed setting.

### Changed
- Compatibility target updated to Palworld v1.1.0 and REST API reference 1.1.0.
  Contract fixtures are carried forward from v1.0.5 because the documented
  REST schema is unchanged.
- Documented that the v1.1 admin command `/DestroyPlayerBuilding` is not a REST
  endpoint covered by this library.

## [0.4.1] - 2026-12-12

### Fixed
- Restore 16 idle connections per host so concurrent requests reuse connections.
- Reject final 1xx responses as protocol errors instead of reading their bodies.
- Make `Close` safe when the internal HTTP client is nil and reject empty ports
  without panicking.

### Changed
- Tests cover request timeouts, context cancellation, status boundaries and
  response-size boundaries without adding new test infrastructure.
- Document that `ServerSettings` fields beyond the API reference are best-effort
  and may fail decoding if a server changes their types.
- The contract capture script now sets connection and request timeouts, preserves
  password whitespace and treats its URL as a value rather than an option.
- Formatting is checked through `make fmt-check`, and `make check` now includes
  it; golangci-lint no longer runs duplicate formatters.
- Dependabot groups CodeQL action updates so init, autobuild and analyze stay on
  the same version.
- Documented client concurrency, strict actor decoding and PII handling.
- The security contact template no longer requires a public personal contact.
- Dependabot no longer watches Go modules while the library has no dependencies.
- Updated the CodeQL and upload-artifact GitHub Actions.

## [0.4.0] - 2026-12-12

### Breaking Changes
- `APIError.ResponseBody` is now a `string` instead of `any`.
- `RESTClient`, `Client.String`, and `Client.GoString` were removed.
- Unbracketed IPv6 base URLs are rejected; use brackets, for example
  `[::1]:8212`.
- POST success no longer validates response text, Content-Type, or body size.

### Added
- `scripts/capture-contract.sh` for capturing GET fixtures from a live server.

### Changed
- POST success is now determined only by the HTTP status. Confirmation text,
  Content-Type, and body size no longer affect a 2xx response.
- Base URL normalization no longer validates DNS labels; hostnames are accepted
  as parsed by the standard URL parser. Unbracketed IPv6 literals are rejected,
  and bracketed zone-scoped IPv6 addresses remain supported.
- `APIError.ResponseBody` is now the trimmed raw body string (capped at 1 KiB)
  instead of a decoded JSON value.
- `Actor` marshaling now normalizes the `Type` discriminator and rejects
  inconsistent payload combinations; actors without `Type` no longer invalidate
  the whole `/game-data` snapshot.
- CI enforces a 90% project coverage floor, discovers fuzz targets dynamically,
  uploads failing corpora, and adds CodeQL and actionlint.
- The release workflow relies on the `CI success` check instead of rerunning
  lint, tests and vulnerability scans.
- The internal transport keeps only the proxy, TLS and timeout settings that
  affect this client; idle-connection count tuning was removed.
- The fuzz workflow delegates target discovery to `make fuzz`, and `make fmt`
  no longer runs `gofmt` redundantly with `gofumpt`.
- CI resolves the latest Go patch releases so vulnerability scans run against
  fixed standard-library versions.
- Updated the pinned `gofumpt` and `goimports` versions.
- Document that `main` requires a pull request and `CI success`.

### Fixed
- Reject base URLs containing an empty fragment marker (`#`).
- Make `Close` safe to call on a nil client.
- Return `*APIError` when an error response body cannot be read.

### Security
- Redact the password when formatting copied `Client` values with numeric verbs.
- Keep the admin password out of process arguments in
  `scripts/capture-contract.sh` and create captured fixtures with restricted
  permissions. The script now also warns that player data may contain PII.

### Removed
- `RESTClient`; callers can use `*Client` directly or declare the minimal
  interface they need.
- `Client.String` and `Client.GoString`; `Client` formatting is handled by
  `Format`, which also redacts numeric verbs and value copies.
- Codecov integration, including `codecov.yml`, the CI upload step and the
  README badge.
- Scheduled Go tip workflow; the CI matrix continues to cover Go 1.26 and 1.27.

## [0.3.3] - 2026-10-29

### Added
- Compatibility policy in `COMPATIBILITY.md` tracking Palworld game versions.
- Fixture provenance notes in `testdata/contract/v1.0.5/README.md`.
- Security contact request issue template for the private reporting fallback.
- Redacted `String` and `GoString` representations for `Client` values.

### Changed
- Contract fixtures now follow the Palworld game version (`v1.0.5`); the REST
  API reference (`1.0.4`) is recorded as the schema source.
- Keep fields observed on game servers but absent from the reference.
- Contract tests validate decoded responses against complete settings and
  game-data fixtures.
- `make fuzz` runs all three fuzz targets instead of only the base URL target.
- CI exposes a stable `CI success` check; releases require it, verify the tag
  SHA and use the CHANGELOG section for release notes.
- `make fmt` runs the pinned formatters with `go run` instead of installing
  them globally.
- Documentation clarifies HTTPS port handling, module path migration, fixture
  policy, JSON zero-value tolerance and the release checklist.
- Correct the historical CHANGELOG attribution of exact POST validation to
  `0.1.4`.

### Fixed
- Prevent credential and query leakage in `NewClient` errors for malformed
  URLs.
- Truncate divergent POST response bodies embedded in errors.
- Return an initialization error instead of panicking for a zero-value or nil
  `Client`.
- Preserve `Character` and `PalBox` payloads when marshaling an `Actor`.
- Bump `govulncheck` to v1.9.0 so vulnerability scanning works with Go 1.27.

### Security
- Redact the password when formatting a copied `Client` value.

## [0.3.2] - 2026-10-28

### Added
- Security policy with a private vulnerability reporting channel.
- Contributing guide and GitHub issue/pull request templates.
- Weekly scheduled fuzz workflow covering all fuzz targets.

### Fixed
- POST requests now advertise `Accept: text/plain`, matching the documented
  plain-text success responses.

### Changed
- Test Go 1.26.x and 1.27.x in CI; govulncheck and the Go tip bootstrap run on
  Go 1.27.x.
- Upload Codecov coverage for internal pull requests so the patch coverage gate
  applies.
- Bump `golangci-lint` to v2.15.0.
- Bump `codecov-action` to 7.1.1.
- Clarify that `Close` only releases idle connections, is safe to call multiple
  times and does not invalidate the client.

## [0.3.1] - 2026-09-27

### Added
- Codecov coverage status thresholds for project and patch coverage.

### Fixed
- Reject POST success responses whose `Content-Type` only shares the
  `text/plain` prefix (e.g. `text/plainfoo`) and malformed content types.
- CI Go tip job builds the current `master` branch instead of a pinned
  historical commit.
- Show `timeout:n/a` when formatting a client that uses an injected HTTP
  client, whose timeout is caller-controlled.

### Changed
- Update the REST contract fixtures to the official API reference `v1.0.4`;
  the documented endpoint schemas are unchanged.
- Raise `MaxIdleConnsPerHost` of the internal transport to 16 to support
  concurrent requests.
- Add `make vet` and `make fuzz` targets; `make check` now runs `go vet`.
- Document rejected underscore hostnames, `/settings` fields beyond the API
  reference and module path case sensitivity; fix the README `Close` example.

## [0.3.0] - 2026-08-23

### Changed
- Move the public Go module path from `github.com/tagamer-net/palrest-go` to
  `github.com/TagamerStudio/palrest-go` and update import examples accordingly.

## [0.2.1] - 2026-08-22

### Fixed
- Keep credentials out of client-construction errors and `APIError.Error()` strings.
- Harden client initialization and isolate internal HTTP transport defaults from
  process-global transport changes.
- Reject base URLs with force-query markers or empty hostname labels.

### Added
- Independent REST contract fixtures and fuzz coverage for URL normalization,
  actor decoding and response-body decoding.
- Regression tests for custom HTTP client timeout, redirect and transport
  policies.

### Changed
- Document `WithHTTPClient` as a full transport escape hatch whose proxy, TLS,
  redirect and timeout policies are caller-controlled.

## [0.2.0] - 2026-08-21

### Fixed
- Normalize unbracketed IPv6 base URLs for compatibility with Go 1.26.7.

### Changed
- Minimum supported Go version raised from 1.25 to 1.26.

## [0.1.5] - 2026-08-21

### Fixed
- Accept `text/plain` content types case-insensitively when validating POST
  success responses.

### Added
- Runnable godoc examples covering client construction and common calls.
- Dependabot updates for GitHub Actions and Go modules.
- Codecov coverage reporting with a README badge.
- govulncheck vulnerability scanning in CI.
- Automated GitHub release creation on version tags.
- CI job testing against Go tip.

### Changed
- CI runs with minimal permissions and cancels superseded runs.
- Test suite reaches full statement coverage.

## [0.1.4] - 2026-08-18

### Added
- Full decoding of the `/settings` response schema (`ServerSettings`).

### Fixed
- POST endpoint responses are validated against the exact plain-text
  confirmation documented for each endpoint instead of accepting any body.

## [0.1.3] - 2026-08-04

### Fixed
- `text/plain` responses from POST endpoints are accepted again after the
  JSON-only content type check introduced in 0.1.1.

## [0.1.2] - 2026-08-04

### Changed
- Default HTTP timeout raised from 10s to 30s.

## [0.1.1] - 2026-08-03

### Fixed
- Base URLs with malformed scheme prefixes are rejected, and credentials are
  redacted from the resulting error message.
- POST success responses with a non-JSON content type are rejected.

### Changed
- Decode errors no longer embed the response body.

## [0.1.0] - 2026-08-01

### Added
- Initial release: typed client for the official Palworld server REST API
  (`/v1/api`) covering server info, player list, settings, metrics,
  announcements, kick, ban, unban, save, shutdown and stop, with context
  support, configurable timeouts, response size caps, custom HTTP client
  injection and structured `APIError` values.
