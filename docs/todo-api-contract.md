# Todo API contract

This document describes the Todo backend slice in the health-go migration pilot. The legacy repository `h-dashboard` remains read-only; the frontend is outside this API-only pilot.

## Shared authentication, authorization, and scope

All routes require a valid Bearer token. The account must have effective calendar permission (`users.can_access_calendar`, with `is_super_admin` acting as the pilot's admin mapping). That account permission is rechecked on every request, so an old token stops working for Todo operations if the grant is removed.

Read operations (`GET /api/todos` and `GET /api/todos/{todo}`) require the token ability `calendar` and either `todos:read` or `todos:write`. Write operations (`POST`, `PUT`, `DELETE`, and `toggle-complete`) require both `calendar` and `todos:write`. `todos:read` is an explicit supported ability when issuing tokens. Missing/invalid Bearer tokens return `401`; missing abilities or account permission return `403`.

For ordinary users, a Todo with a `unit_id` is accessible only when that unit is directly linked in `user_units`. A Todo whose `unit_id` is `null` is accessible only to its `user_id` creator. A superadmin may access Todo rows belonging to any unit; unitless rows still remain creator-only. A missing row returns `404`, while an existing row outside the caller's scope returns `403`. For `POST /api/todos`, an inaccessible and nonexistent unit both return `404` to avoid disclosing whether that unit exists.

The legacy `UnitScopedRequest::accessibleIds()` can represent organizational scope beyond direct membership. The current Go model only has a safe direct `user_units` membership mapping, so descendants and other role-based scope are not inferred.

## `GET /api/todos`

Lists accessible Todo rows, ordered by `created_at DESC, id DESC`, with the loaded unit relation.

| Query parameter | Behavior |
|---|---|
| `date` | Optional exact date in `YYYY-MM-DD`; filters by `start_at` date. |
| `month` | Optional integer from 1 to 12. It is validated even when `year` is absent. |
| `year` | Optional integer from 1 to 9999. It is validated even when `month` is absent. |
| `is_completed` | Optional boolean: `1`, `true`, `on`, `yes`, `0`, `false`, `off`, or `no` (case-insensitive). |
| `per_page` | Defaults to 15; must be 1–100. |
| `page` | Framework pagination page parameter. |

Month/year filtering is applied only when both `month` and `year` are present. A lone but valid `month` or `year` does not filter the result. Invalid query values return `422`.

The response is a paginated object with `data` and `meta` fields:

```json
{
  "data": [
    {
      "id": 123,
      "title": "Prepare the monthly report",
      "start_at": "2026-12-12T05:30:00Z",
      "end_at": "2026-12-12T06:30:00Z",
      "is_completed": false,
      "unit_id": 42,
      "user_id": 7,
      "created_at": "2026-12-12T05:00:00Z",
      "updated_at": "2026-12-12T05:00:00Z",
      "unit": {
        "id": 42,
        "name": "Operations",
        "parent_id": null,
        "is_active": true,
        "created_at": "2026-12-11T00:00:00Z",
        "updated_at": "2026-12-12T00:00:00Z"
      }
    }
  ],
  "meta": {"current_page": 1, "last_page": 1, "per_page": 15, "total": 1}
}
```

## `GET /api/todos/{todo}`

Returns `{ "success": true, "data": <todo> }` with its unit relation when the row is in scope. Missing Todo IDs return `404`; existing but out-of-scope rows return `403`.

## `POST /api/todos`

Creates a Todo in an explicit unit.

```json
{
  "title": "Prepare the monthly report",
  "start_at": "2026-12-12T09:00:00+03:30",
  "end_at": "2026-12-12T10:00:00+03:30",
  "is_completed": false,
  "unit_id": 42
}
```

`title` is required and must contain 3–255 characters. `start_at` is required and must be RFC3339 with an explicit UTC offset (`Z` or `±HH:MM`); timezone-naive values are rejected. `end_at` is optional or `null`; when present it must use the same format and represent a moment on or after `start_at`. `is_completed` is optional and defaults to `false`. `unit_id` is required and must be a positive integer; the caller must have direct membership in that unit, unless the caller is a superadmin. The author is always the authenticated user; a client-supplied `user_id` is ignored.

A successful request returns `201 Created` with `{ "success": true, "data": <todo> }`. The API does not fall back to `primaryUnit()` or `person.u_id` when `unit_id` is absent.

## `PUT /api/todos/{todo}`

Partially updates an accessible Todo. All fields are optional; omitted fields stay unchanged.

| Field | Validation and behavior |
|---|---|
| `title` | If present, required string of 3–255 characters. |
| `start_at` | If present, required RFC3339 timestamp with an explicit offset. |
| `end_at` | Optional RFC3339 timestamp with an explicit offset, or `null` to clear it. |
| `is_completed` | Optional boolean. |

If either date field is included, the effective stored-plus-submitted `end_at` must not precede the effective `start_at`; otherwise the response is `422`. A title-only update does not reject a legacy row merely because that row already has an inverted date range. A successful update returns `{ "success": true, "data": <todo> }`.

## `DELETE /api/todos/{todo}`

Permanently deletes an accessible Todo. Success returns HTTP 200:

```json
{"success": true, "message": "Todo deleted successfully"}
```

## `POST /api/todos/{todo}/toggle-complete`

Requires no request body. The endpoint opens a transaction, locks the Todo row with `FOR UPDATE`, and toggles `is_completed` from the locked value to prevent concurrent lost updates. Success returns `{ "success": true, "data": <updated todo> }`. If the row disappears after the initial scoped lookup and before the locked read, the response is `422`.

## Storage and remaining migration gaps

The `todos` table keeps nullable `unit_id` and `user_id` with `ON DELETE SET NULL` semantics to represent legacy rows. API creation still requires an explicit accessible unit and sets the authenticated author. The API stores timestamps as UTC instants; legacy wall-clock data needs a timezone rule before import.

The Go Todo scope uses direct `user_units` membership and does not reproduce the legacy organizational `accessibleIds()` scope. Existing legacy grants and token abilities are not imported automatically. Legacy date parsing is broader than the target's strict `YYYY-MM-DD` list filter and RFC3339 write values. The target toggle preserves row locking, but target create/update/delete/toggle mutations do not yet reproduce the legacy model-event invalidation of report, dashboard, and calendar caches. Todo-related external effects and references (including legacy ticket/task relationships) need a separate schema and migration decision before broader rollout.

Legacy references: `h-dashboard/routes/api.php:237-248`, `app/Http/Controllers/Api/TodoController.php`, `app/Http/Resources/TodoResource.php`, `app/Models/Todo.php`, and `app/Http/Requests/UnitScopedRequest.php`. Target implementation: `health-go/routes/api.go:54-59`, `handlers/todos/todos.go`, `models/todo.go`, and `tests/feature/todo_read_write_test.go`.
