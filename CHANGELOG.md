# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/)
and this project adheres to [Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added

- Add plan GetName, GetCPU, and GetNameAndCPU methods
- Add `--log-format` flag
- Add auth command to manually verify OVH credentials
- Add a display name to every country and an icon to the Asia, Quebec and World countries.
- Add FindPlansByProduct method to list the catalog plans of a product.
- Add the `WithHTTPClient` option to set the HTTP client of `NewService` and `NewMultiService`.

### Changed

- Use plan product to cut generic part in addon with AddonGenericName
- Upgrade to Go 1.27
- Rename the `Other` region to `Canada & others` and change its icon.

### Fixed

- Fix kimsufi.Service request method
  - Add request method, body hash to cache key, for cache entries unique identification
  - Add needAuth to cache key to avoid cache entries sharing between authenticated and non-authenticated requests
  - Only cache GET / HEAD methods
  - Store JSON encoded byte slice in cache, to not cache pointer address and avoid cache entries sharing between different requests
  - Replace reflect with generics
- Add missing "united-states" to us Region
- Keep concurrent requests on one `Service` free of data races.

## [1.3.0] - 2025-10-26

### Added

- Add IsPreferredPaymentMethodInvalidError (#29)
- Add frontend status component and improve typing definitions (#25)

### Changed

- Change Github actions to run on pull requests (#26)

### Fixed

- Fix missing categories by matching short categories code in plan code (#28)
- Fix README badge

## [1.2.0] - 2025-01-21

### Added

- Add nextjs frontend (#7)
- Add error IsPlanNotFoundError and matcher kimsufi.IsAvailabilityNotFoundError and kimsufi.IsPreferredPaymentMethodNotSetError
- Add possibility to try many options combinations at once
- Add more datacenters name and --list-datacenters flag to check command

### Changed

- Update order command, add capability to try all datacenters
- Upgrade Go dependencies
- Update order command, add capability to try all datacenters

### Fixed

- Show unknown categories
- Fix kimsufi.WithAuth

## [1.1.0] - 2024-12-01

### Added

- Add Golang CLI
- Add check command --list-options flag
- Add --human flag in list command, and unify --help text
- Add Github test action badge
- Build all binaries in CI

### Changed

- Update order command, better help and return error from printPrices
- Update USAGE and add command examples
- Update README examples
- Let goreleaser handle builds
- Let goreleaser publish binaries
- Keep Makefile simple
- Update Go dependencies: go mod tidy
- Update goreleaser to reflect Makefile
- Restore .github/workflows/release.yaml
- Update Makefile: output into build directory
- Nancy ignore dependencies not-included in final binary

### Removed

- Remove Bash scripts
- Remove CircleCI config
- Remove RUN_IN_CI.md
- Remove unneeded assets

### Fixed

- Fix CI: install dependencies
- Fix releaser Github action
- Fix options.Merge: check existing Family
- Fix linting errors

[Unreleased]: https://github.com/TheoBrigitte/kimsufi-notifier/compare/v1.3.0...HEAD
[1.3.0]: https://github.com/TheoBrigitte/kimsufi-notifier/compare/v1.2.0...v1.3.0
[1.2.0]: https://github.com/TheoBrigitte/kimsufi-notifier/compare/v1.1.0...v1.2.0
[1.1.0]: https://github.com/TheoBrigitte/kimsufi-notifier/releases/tag/v1.1.0
