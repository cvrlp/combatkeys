# 2. A spec-first REST API

**Status:** Accepted

## Context

The browser (TypeScript) and the API (Go) have to agree on every path, request body, response and error code. Types written by hand on each side drift apart silently, and the mistake only shows up when a request fails.

## Decision

- The contract is written first, in `backend/api/openapi.yaml` (OpenAPI 3.0.3). Code is generated from it, never the other way round.
- **Go:** oapi-codegen, pinned as a tool in `go.mod` and run by `go generate`, generates the routing, request parsing and types in `internal/api/apigen`. The handlers implement the generated interface.
- **TypeScript:** openapi-typescript generates `apps/web/src/shared/api/schema.d.ts`, and openapi-fetch turns it into a typed client with no generated runtime code.
- `task generate:api` regenerates both sides. CI's "Generated code" job runs `task generate` and fails if anything changes, so the generated code can't fall behind the contract.

## Consequences

- When the contract changes, code on either side that no longer matches fails to compile or typecheck, instead of failing at runtime.
- The contract also documents the API for future clients.
- The generated Go wrapper only checks that required parameters are present and have the right type. It doesn't enforce `pattern`, `maxLength`, `minimum` or `maximum`, so the handlers check those themselves (the `Idempotency-Key` header and the `limit` parameter), with tests.
- There are two generators to keep pinned, and the generated files are committed. `.gitattributes` marks them as generated, so GitHub collapses them in diffs.
- The real-time race messages are a separate contract, written in Protobuf.
