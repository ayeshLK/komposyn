# KompoSyn Distribution Specification

## Purpose

Define source versioning and the signed distribution lifecycle for the experimental KompoSyn executable.

## Requirements

### Requirement: Repository-wide source version

The Go module and experimental komposyn binary SHALL use one repository-wide release version. The independent komposyn-lg executable keeps its own version and consumes a tagged Core release.

#### Scenario: Build the experimental executable

- **WHEN** the release builds this repository's command
- **THEN** the published executable is named komposyn and is built from cmd/harness

#### Scenario: Review a release PR

- **WHEN** the reviewed Release Please PR is merged into master
- **THEN** the merge alone creates no release tag or binary publication

#### Scenario: Tag an approved source release

- **WHEN** Release Please is explicitly dispatched from master after the approved release PR is merged
- **THEN** it creates the immutable source tag and draft release for the reviewed version

### Requirement: Validated and complete binary publication

The binary release workflow SHALL accept the stable version and exact tagged commit and publish the draft only after all required native checks and signed installer checks pass.

#### Scenario: Mismatched release inputs

- **WHEN** the submitted version or commit fails to match the tag, manifest, or draft source release
- **THEN** publication refuses the release

#### Scenario: Platform archives

- **WHEN** the signed release set is assembled
- **THEN** it includes Linux, macOS, and Windows archives for amd64 and arm64, each containing komposyn and the required license notices

#### Scenario: Authentic checksum manifest

- **WHEN** the workflow signs the aggregated checksums
- **THEN** the release includes the SHA-256 manifest and a Sigstore bundle for the expected repository workflow identity and issuer

#### Scenario: Incomplete release set

- **WHEN** a required artifact or native installation verification is missing
- **THEN** the workflow leaves the release unpublished

### Requirement: Verified install and removal

Installers SHALL verify the signed manifest, signer identity, selected archive digest, archive layout, and executable before installing or replacing komposyn.

#### Scenario: Invalid candidate update

- **WHEN** candidate signature, checksum, layout, or executable validation fails
- **THEN** the installer refuses replacement and preserves the existing executable

#### Scenario: Supported platform install

- **WHEN** verification succeeds for the requested platform and architecture
- **THEN** the installer stages the matching executable and supports normal version, help, and configuration checks

#### Scenario: Uninstall the experimental executable

- **WHEN** the user removes komposyn or repeats the uninstallation
- **THEN** the local auth and settings files and any neighboring komposyn-lg executable are preserved

### Requirement: Safe draft publication retry

The binary workflow SHALL allow a retry of a still-draft release for the same exact version and tag commit, verifying any assets that were already uploaded.

#### Scenario: Existing asset matches

- **WHEN** a draft asset matches the newly verified bytes
- **THEN** the workflow can reuse it and continue

#### Scenario: Existing asset differs or release is public

- **WHEN** a preexisting asset differs or the release is already public
- **THEN** the workflow refuses to overwrite or upload to that release
