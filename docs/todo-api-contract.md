# `POST /api/todos` — pilot contract

This contract defines one backend-only write flow for the health-go migration pilot; `h-dashboard` remains read-only.

## Request

- **Method and path:** `POST /api/todos`
- **Authentication:** a valid Bearer token. Token issuance accepts an optional `abilities` array containing only `calendar` and/or `todos:write`; omitted abilities default to an empty list. Either privileged ability can be issued only to an account with effective calendar permission. The pilot stores explicit grants in `users.can_access_calendar` (default `false`) and treats `is_super_admin` as the legacy all-permissions `admin` role.
- **JSON body:**

```json
{
  "title": "Prepare the monthly report",
  "start_at": "2026-12-12T09:00:00+03:30",
  "end_at": "2026-12-12T10:00:00+03:30",
  "is_completed": false,
  "unit_id": 42
}
```

`title` is required and must contain 3–255 characters. `start_at` is required and must be RFC3339 with an explicit UTC offset (`Z` or `±HH:MM`); the pilot rejects legacy timezone-naive date-time strings. `end_at` is optional or `null`; if present it must use the same format and represent a moment on or after `start_at`. `is_completed` is optional and defaults to `false`. `unit_id` is required and must be a positive integer; callers cannot omit it or select a default/primary unit.

## Authorization and disclosure

The token must carry both `calendar` and `todos:write`, and the account must still have effective calendar permission; a missing token ability or account permission returns `403` before input validation. Effective permission is rechecked on each request, so removing the grant (and any superadmin status supplying it) disables already-issued tokens. After that gate, the authenticated user may create a todo only in a unit directly linked by `user_units`; a superadmin may use any existing unit. Unit lookup is scoped before insertion. A nonexistent unit and an existing but inaccessible unit both return `404`, so the API does not reveal which case occurred. Missing or invalid Bearer tokens return `401`.

The author is always taken from the authenticated user; any client-supplied `user_id` is ignored. The endpoint performs one insert only, so there is no multi-step transaction or rollback contract beyond the database's atomic insert.

## Response and errors

A successful request returns `201 Created` with the legacy-style envelope and only these resource fields:

```json
{
  "success": true,
  "data": {
    "id": 123,
    "title": "Prepare the monthly report",
    "start_at": "2026-12-12T05:30:00Z",
    "end_at": "2026-12-12T06:30:00Z",
    "is_completed": false,
    "unit_id": 42,
    "unit": {"id": 42, "name": "Operations"},
    "user_id": 7,
    "created_at": "2026-12-12T05:00:00Z",
    "updated_at": "2026-12-12T05:00:00Z"
  }
}
```

The response omits credentials and unrelated user data. Validation failures, including unsupported token abilities at issuance, return `422`; requests attempting to issue privileged abilities without account permission, or missing either Todo ability at use, return `403`; inaccessible and nonexistent units return the same `404`; database write failures use the framework's server-error response and leave no todo row.

## Storage decision

Create a `todos` table with `unit_id` nullable and `ON DELETE SET NULL`, matching the legacy schema so legacy rows and unit deletion semantics remain representable; the API still requires a positive `unit_id` on every create. `user_id` is nullable and `ON DELETE SET NULL`, as in the legacy migration, while API-created rows always set the authenticated author. Store a 255-character title, `start_at` and nullable `end_at` as UTC `Timestamp` values, `is_completed` defaulting to false, and standard timestamps.

## Migration gaps recorded from the legacy review

- The legacy route checks the user's effective `calendar` permission and the token's `todos:write` ability. The pilot stores explicit permission grants in `users.can_access_calendar`, defaulting to false; `is_super_admin` is treated as the legacy `admin` role, which receives every permission. Direct/role-based legacy grants are not migrated, and the account-management panel has no permission-grant control yet, so ordinary accounts remain denied until a grant is explicitly provisioned.
- Legacy requests may fall back from omitted `unit_id` to `primaryUnit()` and then `person.u_id`; the pilot requires an explicit `unit_id`, because the Go model has no equivalent primary/person fallback.
- Legacy tests use timezone-naive timestamps and the PHP endpoint accepts general date input. The pilot requires RFC3339 offsets. Legacy `dateTime` columns represent timezone-naive wall-clock values, while the pilot stores UTC instants; a future data migration needs an explicit timezone-normalization rule.
- Legacy returns `403` for an inaccessible unit; the pilot returns `404` for both inaccessible and nonexistent units to prevent unit disclosure.
- The legacy storage schema permits null `unit_id` and `user_id`, and sets either to null when the related row is deleted. The pilot preserves these storage semantics, but its API create flow requires a real, directly accessible unit and sets the author.
