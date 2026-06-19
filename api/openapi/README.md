# Kloka OpenAPI Contracts

Single source of truth for all Kloka API contracts. Contracts live inside the
Kloka monolith (api/openapi/) so spec and implementation move in one PR.

## Structure
- apis/                 specs grouped by business domain (BR-002)
  - identity/v1/        auth, tenant, user, MFA, sessions
  - workforce/v1/       tenants, users, workers, org structure
  - attendance/v1/      clocking, timesheets, exceptions
- components/           reusable, shared across domains (BR-003)
  - schemas/common/     ProblemDetails (RFC 7807), PageMeta
  - responses/          standard error responses
  - securitySchemes/    TenantJWT, UserJWT
- examples/

## Conventions
- Organisation (BR-002): one folder per business domain under apis/.
- Versioning (BR-004): each domain carries a v{N}/ folder. Breaking changes
  create a new version folder (v2/); the old version stays until consumers
  migrate. Non-breaking additions go into the current version.
- Reuse (BR-003): shared types live in components/ and are referenced via
  relative $ref. Never duplicate ProblemDetails, pagination, or security
  schemes into a domain spec.
- Errors: all error responses use application/problem+json (RFC 7807).
- Spec version: OpenAPI 3.1.0.

## Standards enforcement (BR-005)
.spectral.yaml lints every spec in CI. Run locally:
    spectral lint "api/openapi/apis/**/*.yaml"

## Adding a new API
1. Create/pick the domain folder under apis/<domain>/v<N>/.
2. Reference shared components via relative $ref; do not inline shared types.
3. Use application/problem+json for all error responses.
4. spectral lint must pass before PR.
