# conflictless-keepachangelog

[![go](https://github.com/ypjama/conflictless-keepachangelog/actions/workflows/go.yml/badge.svg?branch=main)](https://github.com/ypjama/conflictless-keepachangelog/actions/workflows/go.yml)
[![codecov](https://codecov.io/gh/ypjama/conflictless-keepachangelog/graph/badge.svg?token=9Q4JK8VNPO)](https://codecov.io/gh/ypjama/conflictless-keepachangelog)
[![release](https://img.shields.io/github/v/release/ypjama/conflictless-keepachangelog.svg)](https://github.com/ypjama/conflictless-keepachangelog/releases/latest)

CLI tool for generating sections to "Keep a Changelog" files without causing frustrating merge conflicts.

## Why?

[Keep a changelog format](https://keepachangelog.com/en/1.1.0/) is really great for tracking changes between versions. What is not so great is having to solve merge conflicts when project has multiple merge/pull requests and each branch has additions to the `## [Unreleased]` section. This CLI tool aims to alleviate this nuisance by introducing an alternative workflow when it comes to updating the `CHANGELOG.md` file.

## Installation

Install with go

```sh
go install github.com/ypjama/conflictless-keepachangelog/cmd/conflictless@latest
```

..or use [prebuilt binaries](https://github.com/ypjama/conflictless-keepachangelog/releases/latest).

### Verification

Use GnuPG to verify prebuild binaries.

Go to [latest release](https://github.com/ypjama/conflictless-keepachangelog/releases/latest) and
download `*_checksums.txt` and `*_checksums.txt.sig` files as well as any binary archive you wish to verify.

```sh
# Change this to match the version you downloaded.
VERSION="x.y.z"

# Import the public key from this repository.
curl --silent \
  https://raw.githubusercontent.com/ypjama/conflictless-keepachangelog/refs/heads/main/73D48E8B35873132.key \
  | gpg --import

# Verify that the signature is good on the checksums file.
# You will get a warning about the key not being certified with a trusted signature unfortunately.
gpg --verify \
  conflictless-keepachangelog_${VERSION}_checksums.txt.sig \
  conflictless-keepachangelog_${VERSION}_checksums.txt

# Compute checksums and check that they match.
sha256sum --ignore-missing --check conflictless-keepachangelog_${VERSION}_checksums.txt
```

## Usage

`conflictless help`

``` txt
Usage: conflictless <command> [flags]

The commands are:

        check           Checks that change-files are valid
        create          Creates a new change-file
        generate        Generates a version entry to changelog file
        help            Prints this help message
        preview         Prints a preview of the next changelog entry

Use "conflictless help <topic>" for more information about that topic.
```

## Suggested workflow

Each project should have a directory for storing unreleased changes, e.g. a directory named `changes`. In this directory developers can create _YAML_ or _JSON_ files for each merge/pull request. The filename can be freely chosen and can be derived from the branch name, e.g. `fix-broken-dependency.yml`. This way each merge/pull request would have its own `changes` file and there would not be any merge conflicts regarding the changelog.

When it's time to do a release a maintainer of the project (or pipeline automation) can generate a new version entry to the `CHANGELOG.md` file by running `conflictless generate`.

## Version links

`conflictless generate` and `conflictless preview` add a link to the release page for each version when the repository is hosted on GitHub or GitLab, e.g.

```md
[1.2.3]: https://github.com/owner/repo/releases/tag/1.2.3
```

By default the link uses the version number as the tag name, without a prefix. If your tags start with `v` (e.g. `v1.2.3`), pass `-p` / `--use-v-prefix-in-version-links`:

```sh
conflictless generate --use-v-prefix-in-version-links
```

To leave the links out altogether, pass `-s` / `--skip-version-links`.

> **Note:** Before this change the `v` prefix was always added. If your tags start with `v`, add `-p` to your release command or pipeline, or the generated links will point to tags that don't exist.

This repository's own tags start with `v`, so its releases are generated with:

```sh
conflictless generate --use-v-prefix-in-version-links --bump <major|minor|patch>
```

## JSON Schema for change-files

The schema for change-files is pretty simple. You can check the [JSON Schema file here](pkg/schema/jsonschema.json).

Here's an example of a valid change-file

```yml
---
added:
  - Very important feature
  - >-
    This entry is long so I'm using this different yaml syntax.
    This will all be a single line in the CHANGELOG.md file, don't worry.
    Anyway, here's important info about the addition:
    "Lorem ipsum dolor sit amet, consectetur adipiscing elit,
    sed do eiusmod tempor incididunt ut labore et dolore magna aliqua."
changed:
  - All fonts are replaced by Comic Sans!
fixed:
  - That really annoying bug
```
