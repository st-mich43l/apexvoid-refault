# Changelog

All notable changes to this project are recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Second lab, "Small transactions, empty pool" (Python): a FastAPI and SQLAlchemy
  service that runs out of PostgreSQL connections when the theatre doors open, with
  four checks and a reference fix.

## [0.1.0] - 2026-12-28

### Added

- `refault` runner: start, investigate, predict, get hints, check, reset and stop labs with Docker Compose.
- First lab, "Backups that never ran", with four checks and a reference fix.
- Website with the lab catalogue and lab briefs, and deployment files for `refaultlab.apexvoid.net`.
- CI that proves each lab fails when broken and passes with the reference fix, every night and on every change.
- Release workflow that builds the runner for Linux, macOS and Windows.

[Unreleased]: https://github.com/st-mich43l/apexvoid-refault/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/st-mich43l/apexvoid-refault/releases/tag/v0.1.0
