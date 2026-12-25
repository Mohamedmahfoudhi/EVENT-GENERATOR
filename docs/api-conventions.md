# API conventions

Base path: `/api/v1`. The OpenAPI document is generated from the handlers and served at
`/swagger/index.html` when `SWAGGER_ENABLED=true`.

## Requests

- JSON in `snake_case`. Unknown fields are rejected. Bodies are limited to 1 MB, except uploads.
- Resources are plural nouns. Tenant resources are nested: `/organizations/{orgId}/members`.
- `PUT` replaces the editable fields of a resource. `PATCH` changes one attribute, such as a role.
- Secrets such as one-time tokens travel in the body, never in the path, so they stay out of logs.
- Timestamps are RFC 3339 in UTC.
- Booking tickets needs an `Idempotency-Key` header of 16 to 64 characters. Repeat it when repeating a request.
- A participant proves who they are with the `Booking-Token` header, taken from the link in their email.

## Responses

```json
{ "data": { "id": "..." } }
```

Lists add `meta`: `{ "data": [], "meta": { "page": 1, "per_page": 20, "total": 0 } }`.
Use `?page=` and `?per_page=` (100 at most).

Errors always have the same shape:

```json
{
  "error": {
    "code": "validation_failed",
    "message": "Some fields are invalid.",
    "fields": [{ "field": "email", "code": "email" }],
    "request_id": "0198..."
  }
}
```

`code` is stable and is what clients use to translate. `message` is in English and is meant for
developers.

| Status | Use |
|---|---|
| 200, 201, 204 | Success, created, no content |
| 202 | Accepted, an email will follow |
| 400 | Malformed request |
| 401 | Not signed in, or wrong credentials |
| 403 | Signed in but not allowed |
| 404 | Not found, or belongs to an organization you are not in |
| 409 | Conflict with the current state |
| 413, 415 | Upload too large, unsupported type |
| 422 | Validation failed |
| 429 | Rate limited, with `Retry-After`. The limits are in [production.md](production.md#limits-per-visitor) |
| 503 | A required dependency is down |

Every response carries `X-Request-ID`, which also appears in the logs.
