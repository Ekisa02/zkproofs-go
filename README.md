# zkproofs-go

A compact Go project demonstrating Zero-Knowledge Proof (ZKP) implementations and an API using Gin and GORM. It includes:

- A simple Schnorr ZKP over a prime-order group (using big.Int arithmetic) for demonstrating ZKP flows.
- A toy accumulator-based membership proof (non-cryptographic example) showing commit/prove/verify lifecycle.
- REST API endpoints to create identities, generate/verify proofs, and list stored proofs.
- SQLite (via GORM) for persisting keys and proofs.
- Unit tests and an integration test hitting the HTTP API.

This repository is educational and intentionally compact. It is not production-ready cryptography; for real systems, use audited libraries and standards.

Quickstart
---------

Prerequisites: Go 1.20+

1. Build:

   go build ./...

2. Run API server:

   go run ./cmd/server

   Server runs on :8080

3. Run tests:

   go test ./...

Project layout
--------------

- cmd/server: API server bootstrap
- internal/zk: Schnorr and accumulator implementations
- internal/store: GORM models and DB helpers
- internal/api: Gin routes and handlers
- docs: design notes and protocols
- tests: integration tests

License
-------
MIT
