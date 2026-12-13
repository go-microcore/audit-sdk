# Microcore Audit SDK

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

> **⚠️ Release Candidate — Not Production Ready**
>
> This project is currently in Release Candidate (RC) status and is not yet recommended for production use. The core architecture and public APIs are established, but the project is still undergoing production hardening, including further testing, operational validation, and refinement of edge cases. The current release is intended for evaluation, development, experimentation, and early adoption. Production readiness is planned for a future stable release.

Microcore Audit SDK provides reusable Go packages for integrating services with the Microcore Audit.

## Features

- Audit client
  - Provide a client API for writing audit log records
  - Extract operation context and authenticated actor information from the request context
  - Capture client metadata and distributed tracing identifiers
  - Serialize audit records according to the Audit service contract
  - Publish audit log records through the messaging system
  - Support both synchronous error handling and fire-and-forget logging

## Documentation

[https://microcore.dev/services/audit/sdk](https://microcore.dev/services/audit/sdk)

## License

This project is licensed under the terms of the [MIT License](LICENSE).

Copyright © 2026 Microcore