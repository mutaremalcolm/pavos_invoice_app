# Pavos API Conventions

## 1. Overview

Pavos exposes a RESTful HTTP API using JSON for request and response payloads.

These conventions establish a consistent approach to API versioning, response structures, error handling, request identification and HTTP status codes.

All API resources should follow these conventions.

## 2. API Versioning

API endpoints are versioned through the URL path.

The current API version is:

`/api/v1`

Example:

```http
GET /api/v1
```

Future API resources should be registered under the appropriate version prefix.

Breaking changes should be introduced through a new API version rather than silently changing the existing contract.

Health and readiness endpoints are operational endpoints and remain outside the versioned API:

- `GET /health`
- `GET /ready`

## 3. Request Conventions

- Use HTTP methods according to REST conventions.
- Use JSON for request bodies.
- Set `Content-Type: application/json` when submitting JSON payloads.
- Use `Accept: application/json` when requesting JSON responses.
- Use lowercase, descriptive resource paths.
- Use query parameters for filtering, sorting and pagination.

## 4. Success Response Structure

Successful resource responses should use a standard JSON envelope containing a `data` property.

Example:

```json
{
  "data": {
    "id": "123",
    "name": "Example customer"
  }
}
```

The Go implementation uses the generic `apiresponse.Response[T]` structure.

### Paginated responses

Collection endpoints should use a consistent pagination structure.

Example:

```json
{
  "data": [
    {
      "id": "123",
      "name": "Example customer"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 100
  }
}
```

Pagination metadata:

| Property | Description |
|---|---|
| `page` | Current page number |
| `limit` | Maximum number of records per page |
| `total` | Total number of matching records |

Empty collections should return an empty array rather than `null`.

## 5. Error Response Structure

All API errors should use a consistent JSON envelope.

Example:

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "The request contains invalid fields.",
    "details": [
      {
        "field": "email",
        "message": "Must be a valid email address."
      }
    ],
    "request_id": "abc-123"
  }
}
```

### Error properties

| Property | Description |
|---|---|
| `code` | Machine-readable error identifier |
| `message` | Human-readable error description |
| `details` | Optional list of specific validation or field errors |
| `request_id` | Identifier used to trace the request |

The `details` property should be omitted when there are no additional details.

Error messages should be clear and safe for clients. Internal implementation details, database errors and stack traces must never be exposed in API responses.

## 6. Request ID Convention

Every incoming request should have a request ID.

Pavos uses Chi's request ID middleware to:

- Accept an existing `X-Request-ID` header when supplied.
- Generate a request ID when one is not supplied.
- Make the request ID available through the request context.
- Include the request ID in the HTTP response header.
- Include the request ID in error responses.
- Support request tracing through application logs.

Example request:

```http
GET /api/v1
X-Request-ID: client-req-001
```

Example response header:

```http
X-Request-ID: client-req-001
```

Clients should retain request IDs when reporting errors to help with troubleshooting.

## 7. HTTP Status Code Conventions

Pavos uses standard HTTP status codes to communicate the outcome of requests.

| Status | Code | Usage |
|---|---|---|
| 200 | OK | Successful GET, PUT or PATCH |
| 201 | Created | Resource successfully created |
| 204 | No Content | Successful operation with no response body |
| 400 | Bad Request | Malformed or invalid request syntax |
| 401 | Unauthorized | Authentication is required or credentials are invalid |
| 403 | Forbidden | Authenticated user does not have permission |
| 404 | Not Found | Requested resource does not exist |
| 405 | Method Not Allowed | HTTP method is unsupported for the resource |
| 409 | Conflict | Request conflicts with the current resource state |
| 422 | Unprocessable Entity | Request is syntactically valid but fails validation |
| 500 | Internal Server Error | Unexpected server-side failure |
| 503 | Service Unavailable | Required dependency or service is unavailable |

The HTTP status code should accurately reflect the outcome of the operation. Error responses must follow the standard error response structure.

## 8. Health and Readiness Endpoints

Pavos exposes two operational endpoints.

### GET /health

A liveness check that confirms the API process is running.

Example response:

```json
{
  "status": "ok"
}
```

Returns `200 OK` when the process is running.

This endpoint does not check external dependencies.

### GET /ready

A readiness check that confirms the API can serve requests.

It checks database connectivity through the PostgreSQL connection pool.

Successful response:

```json
{
  "status": "ready",
  "database": "available"
}
```

Returns `200 OK` when the database is reachable.

If the database is unavailable, it returns `503 Service Unavailable` using the standard error response structure.

## 9. Implementation Guidelines

New API endpoints should:

1. Be registered under `/api/v1`.
2. Use the standard response structures from `internal/platform/apiresponse`.
3. Return appropriate HTTP status codes.
4. Use the shared error response helper for failures.
5. Avoid exposing internal errors to clients.
6. Include request IDs in error responses.
7. Follow the conventions documented here.

These conventions provide the foundation for future API resources, authentication, validation, pagination and OpenAPI documentation.