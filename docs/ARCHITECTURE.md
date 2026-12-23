# Architecture

This repository showcases a simple layering:

- cmd: server entrypoint
- internal/zk: cryptographic primitives and proof schemes
- internal/store: persistence models and DB initialization
- internal/api: HTTP layer built with Gin exposing simple endpoints

Design goals:
- Small, readable implementations of ZKP patterns
- Clear separation between crypto, storage and API
- Tests covering unit logic and basic integration

Security note: This project is educational. Group parameters and secret handling are intentionally simplified and not secure. Always use vetted cryptographic libraries for production work.
