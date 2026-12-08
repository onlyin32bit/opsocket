---
title: Authentication & Sessions
description: Fail-closed HTTP upgrade authentication, Origin checks, public view downgrade, periodic session revalidation, and live disconnect helpers.
order: 3
---

Authentication in `opsocket` happens **during the HTTP upgrade handshake** before Fiber upgrades the request to a WebSocket. The wire opcode `1` (`OperationAuthentication`) is reserved and ignored by the server.

## Fail-closed by default

`AttachToFiberWithOptions` requires an authenticated principal (`Principal.Subject != ""`) unless you explicitly opt in to anonymous connections with `AllowAnonymous: true`:

- If `AllowAnonymous` is `false` and `Authenticate` is `nil`, returns an error, or returns a `Principal` with an empty `Subject`, the upgrade is rejected with **`401 Unauthorized`**.
- The shortcut `AttachToFiber(app, "/ws")` is equivalent to `AttachToFiberWithOptions` with `AllowAnonymous: true` and the default same-origin check.

```go title="Authenticated endpoint with session revalidation"
socket.AttachToFiberWithOptions(app, "/ws", opsocket.AttachOptions{
	Authenticate: func(c *fiber.Ctx) (opsocket.Principal, error) {
		id := strings.Clone(c.Cookies("session_id"))
		session, ok := store.Lookup(id)
		if !ok {
			return opsocket.Principal{}, errors.New("invalid session")
		}
		return opsocket.Principal{
			Subject:   session.UserID,
			Roles:     session.Roles,
			SessionID: id,
			Claims:    map[string]string{"session_id": id},
		}, nil
	},
	ValidateAuthenticated: func(ctx context.Context, p opsocket.Principal) bool {
		return store.IsActive(ctx, p.SessionID)
	},
	AuthCheckInterval: 30 * time.Second,
})
```

> [!TIP]
> Notice `strings.Clone(c.Cookies(...))`: Fiber reuses underlying request buffers after the middleware returns, so always clone strings extracted from `*fiber.Ctx` before storing them in `Principal` or maps.

## Mixed anonymous + authenticated endpoints

If one endpoint serves both signed-in users and anonymous viewers (for example, a public display plus authenticated operators):

- Set `AllowAnonymous: true`.
- Set `RejectAuthenticationErrors: true` so a **missing** session cookie connects anonymously, while a **stale or invalid** session cookie still returns `401 Unauthorized` instead of silently downgrading.

### Public view downgrade (`?view=public`)

Passing `?view=public` (`opsocket.ViewPublic`) on the WebSocket URL intentionally skips `Authenticate` and forces an anonymous principal (`View: "public"`, joined only to the `"public"` room).

- **Downgrade only:** An authenticated browser opening an audience/public screen with `?view=public` will never leak private role rooms or fail due to a stale cookie.
- **Never bypasses auth:** If `AllowAnonymous` is `false`, `?view=public` is still rejected with `401 Unauthorized`.

## Origin checks (CSRF protection)

When a browser sends an `Origin` header on the WebSocket upgrade request, `opsocket` calls `OriginAllowed(c, origin)`. If it returns `false`, the upgrade is rejected with **`403 Forbidden`**.

By default, `OriginAllowed` uses `sameOriginAllowed`, which verifies that the origin scheme is `http` or `https` and that `origin.Host` matches the request's `Host` header (case-insensitively). Override `OriginAllowed` if your frontend is served from a different host or port during development.

## Per-operation authorization

Handshake authentication establishes **who** connected; your operation handlers and middleware enforce **what** they are allowed to do:

```go title="Role check inside a controller"
func (b *scoreboard) Increment(ctx *opsocket.Ctx, req incrementRequest) (state, error) {
	if err := ctx.RequireRole("editor"); err != nil {
		return state{}, err // replies with code "FORBIDDEN"
	}
	// ...
}
```

## Periodic validation and live revocation

Two mechanisms close already-connected sockets when a session expires or is revoked:

1. **Background revalidation:** If `ValidateAuthenticated` is set, `opsocket` runs a per-client ticker every `AuthCheckInterval` (default `30s`) for authenticated connections. Returning `false` closes the socket immediately.
2. **Immediate revocation:** Call `socket.DisconnectSession(sessionID)` (matches `Principal.Claims["session_id"]`) or `socket.DisconnectSubject(subject)` (matches `Principal.Subject`) from your logout or admin HTTP routes.

```go title="Closing live sockets on logout"
app.Delete("/demo/session", func(c *fiber.Ctx) error {
	if id := c.Cookies("session_id"); id != "" {
		store.Delete(id)
		socket.DisconnectSession(id)
	}
	return c.SendStatus(fiber.StatusNoContent)
})
```
