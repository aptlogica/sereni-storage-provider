# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]
- Initial open-source hygiene files added.

### Added
- `STORAGE_API_KEY`: when set, the `/storage` endpoints require a matching `X-API-Key` header. When it is not set, the service logs a warning; a future release will require it.
- Upload accepts a `content_type` form field, stored as it is sent.

### Changed
- `MAX_UPLOAD_SIZE_BYTES` no longer sets how much of an upload is kept in memory (now always 32 MB).
- Downloading a file that doesn't exist answers 404 instead of 500 with the RustFS and S3 drivers.

### Removed
- `/uploads`, which served the files of the local driver without a key. Use `/storage/download`.
