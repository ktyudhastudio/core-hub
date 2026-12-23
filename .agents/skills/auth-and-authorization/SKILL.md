---
name: auth-and-authorization
description: Implements authentication, login flows, session/request guards, policies, and permission checks in Laravel for Go. Use when working on login, registration, logout, protected routes, policies, email verification, password resets, or social login.
---

# Authentication & Authorization

Consult the installed framework docs (locate via `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`) for complete details: `authentication.md`, `authorization.md`, `passwords.md`, `verification.md`, and `social-login.md`.

## Authentication

- Your user model in `models/user.go` implements `auth.Authenticatable` with value-receiver methods over its `ID`, `Password`, and `RememberToken` fields (add `auth.MustVerifyEmail` methods when enabling email verification). Always keep `json:"-"` on `Password` and `RememberToken` (and any other secret fields) so they never leak into Inertia props or JSON responses.
- `auth.Session[models.User]{}` is appended to `m.Web` in `bootstrap/app.go`. Register one session middleware for one `User` type, and represent roles (like admin) on `User` and check them in policies rather than adding extra guards.
- Retrieve the signed-in user with `models.CurrentUser(r)` (which returns `nil` for guests). Protect route groups with auth middleware—don't hand-roll session checks inside handlers.
- Name core auth routes (such as `.Name("login")`) so guest redirects, password resets, and email verification links resolve to the right URLs.
- Apply rate limiting to login, password reset, and verification endpoints.

## Authorization & Policies

- Authentication is not authorization, and validation is not authorization—always check permissions explicitly on protected actions. Prefer `404` over `403` when cross-tenant isolation should not reveal whether a record exists.
- Define policies as functions returning `auth.Ability[models.User]` right below the model in `models/<model>.go` (or in `policies/<model>.go` if the project already uses a `policies/` package).
- Return `auth.Allow(condition)` for boolean checks or `auth.Deny("...")` when you need a custom denial message.
- Check abilities in handlers with `if err := auth.Authorize(r, ...); err != nil { return web.Fail(err) }`, or authorize directly on a form struct via its `Authorize` method.

```go
// models/post.go (below the Post struct)
func UpdatePost(post *Post) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}

func DeletePost(post *Post) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == post.UserID)
	}
}
```

## Roles & permissions (this project)

- Tables: `roles`, `permissions`, `role_has_permissions`, `user_has_roles` (migration `create_access_tables`). `User.Roles` and `Role.Permissions` are `belongs_to_many`; change them with `model.Sync` / `model.Attach`, and check IDs exist first (`repositories/access.Missing`) so a bad ID is a 422, not a foreign-key 500.
- Permission names are `"<object> <action>"`, lowercase (`roles manage`, `users assign-roles`). Role names match `^[a-z0-9_-]+$`.
- `models.HasPermission(name)` in `models/role.go` is the ability to use in handlers. `models.SuperAdminRole` (`super-admin`) is allowed everything, so it needs no permissions of its own.
- Role and permission endpoints are guarded by `roles manage`, `permissions manage`, and `users assign-roles`. A fresh database has no one holding them: run the `access` then `users` seeders, or attach `super-admin` to a user by hand.
- A new guarded feature: add its permission names to `database/seeders/access.go`, authorize in the handler, and test both the 403 and the granted case (see `tests/feature/access_test.go`).
