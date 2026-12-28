# Changelog

All notable changes to this project are recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Second lab, "Small transactions, empty pool" (Python): a FastAPI and SQLAlchemy
  service that runs out of PostgreSQL connections when the theatre doors open, with
  four checks and a reference fix.
- `Deploy web` workflow: runs CI, builds and scans the website image, publishes it
  to Docker Hub and deploys it by digest to `refaultlab.apexvoid.net`.
- `deployment-template/`: the production Compose template for the website.
- OCI version, revision and creation labels on the website image.

### Changed

- The website is served behind `apexvoid-routing`, not an nginx installed on the host.
  `deploy/compose.yaml` is now for local preview and CI only.

### Removed

- `deploy/nginx-refaultlab.conf`, which would have conflicted with the central router.

### Security

- The website image upgrades its Alpine packages at build time, and moves nginx to
  1.30.9 or newer. The base image still ships 1.30.6, which has known HIGH and
  CRITICAL vulnerabilities. Its unused nginx modules are removed.

### Fixed

- The deploy pins an `ansible-library` revision that defines `apexvoid-refault-web`.

## [0.1.0] - 2026-12-28

### Added

- `refault` runner: start, investigate, predict, get hints, check, reset and stop labs with Docker Compose.
- First lab, "Backups that never ran", with four checks and a reference fix.
- Website with the lab catalogue and lab briefs, and deployment files for `refaultlab.apexvoid.net`.
- CI that proves each lab fails when broken and passes with the reference fix, every night and on every change.
- Release workflow that builds the runner for Linux, macOS and Windows.

[Unreleased]: https://github.com/st-mich43l/apexvoid-refault/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/st-mich43l/apexvoid-refault/releases/tag/v0.1.0
