# Calendar permission administration API

The pilot exposes an API-only bridge for translating legacy calendar grants into the explicit `users.can_access_calendar` flag. No frontend or admin-panel UI is included.

## Endpoints

Both endpoints require a valid Bearer token and `is_super_admin=true` on the authenticated account.

- `GET /api/admin/users/{user}/calendar-permission` reads the target account's explicit and effective access.
- `PUT /api/admin/users/{user}/calendar-permission` sets the explicit grant. The JSON body must include a boolean `can_access_calendar` value:

```json
{"can_access_calendar": true}
```

The response uses a `data` envelope:

```json
{
  "data": {
    "user_id": 42,
    "can_access_calendar": true,
    "effective_calendar_access": true
  }
}
```

The update changes only `can_access_calendar`. Sending `false` revokes the explicit grant; account access is rechecked on every protected Todo request, so previously issued tokens lose calendar access immediately. A missing or invalid boolean returns `422`, non-superadmin callers receive `403`, missing bearer tokens receive `401`, and unknown target IDs receive `404`.

`effective_calendar_access` is true when either the explicit flag is true or the target is a superadmin. A superadmin may therefore have `can_access_calendar=false` while retaining effective access.

## Mapping legacy policy

The read-only legacy review found that Todo routes use `role_or_permission:calendar`: a direct `calendar` permission grant and a role that grants `calendar` both authorize the feature. The legacy `admin` role is assigned all permissions. The Go pilot does not read the legacy Spatie permission tables or perform an automatic cross-database import.

For each account whose legacy direct or role-derived permissions include `calendar`, a superadmin can set `can_access_calendar=true` on the corresponding Go account. Set it to `false` when the legacy account has no effective calendar grant. This endpoint maps only calendar access; it does not migrate other role permissions or convert a legacy `admin` account into a Go superadmin.
