# Changelog
<!-- markdownlint-disable MD024 -->
All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - 2026-12-14

[1.0.0]: https://github.com/ypjama/conflictless-keepachangelog/releases/tag/v1.0.0

### Changed

- Version links no longer use the 'v' prefix by default. If your tags start with 'v', pass the new `-p` / `--use-v-prefix-in-version-links` flag to `generate` and `preview` to keep the old links.

### Fixed

- Malformed version links when the git remote is an SSH remote whose group name contains a dash or a dot (e.g. git@gitlab.com:my-group/project.git), or an ssh:// URL
- Wrong flag in usage example of create --types

## [0.3.0] - 2024-10-06

[0.3.0]: https://github.com/ypjama/conflictless-keepachangelog/releases/tag/v0.3.0

### Added

- New command 'preview' which prints a preview of the next changelog entry.

## [0.2.0] - 2024-10-05

[0.2.0]: https://github.com/ypjama/conflictless-keepachangelog/releases/tag/v0.2.0

### Added

- New command 'create'
- New flag for "generate" command: "-c, --changelog" for overriding the default changelog file name

### Changed

- Errors are outputted to stderr instead of stdout

## [0.1.1] - 2023-10-16

[0.1.1]: https://github.com/ypjama/conflictless-keepachangelog/releases/tag/v0.1.1

### Added

- Automatic release building with goreleaser
- Golangci-lint step to go workflow
- Codecov step to go workflow

## [0.1.0] - 2023-10-15

[0.1.0]: https://github.com/ypjama/conflictless-keepachangelog/releases/tag/v0.1.0

### Added

- CLI tool for validating YAML and JSON files containing change information
- CLI tool for generating version sections to CHANGELOG.md files
