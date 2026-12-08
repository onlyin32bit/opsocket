---
title: Protect an Endpoint
description: Authenticate WebSocket upgrades, authorize operations, and close connections when their sessions are revoked.
order: 4
---

Mount the WebSocket route on your Fiber v2 app with `AttachToFiberWithOptions`. Authenticate the HTTP upgrade using your existing session system, then check permissions inside each protected operation. The `AttachToFiber` shortcut allows anonymous connections and is not the right default for a private route.

## Authenticate the upgrade

The following example assumes `store.Lookup` checks whether a session exists and is still valid, and `store.IsActive` rechecks that session later. Both are application code: use your own session store and sign-in flow, not the example project's demo endpoints.

```go
socket.AttachToFiberWithOptions(app, "/ws", opsocket.AttachOptions{
	Authenticate: func(c *fiber.Ctx) (opsocket.Principal, error) {
		id := strings.Clone(c.Cookies("session_id"))
		if id == "" {
			return opsocket.Principal{}, errors.New("missing session")
		}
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
})
```

This snippet uses `context`, `errors`, and `strings` from the Go standard library. Clone strings from Fiber's request buffer before retaining them. Get the subject and roles from the verified session, not from client-provided role or user fields.

With `AllowAnonymous` left `false`, a missing authenticator, an authentication error, or an empty subject results in `401 Unauthorized`. The default Origin check also rejects a browser origin whose host and port do not match the request's `Host`. If a different frontend origin is intentional, configure a narrow `OriginAllowed` allowlist. Origin checks do not replace authentication. See [Authentication & Sessions](/docs/core-concepts/authentication-and-sessions/) for anonymous access and `?view=public`.

## Authorize the operation

Make the permission check before writing state or publishing events. For example, check for the `editor` role and then check access to the specific document:

```go
func (a *documents) Save(ctx *opsocket.Ctx, req saveRequest) error {
	if err := ctx.RequireRole("editor"); err != nil {
		return err
	}
	return a.saveIfAllowed(ctx.Principal().Subject, req)
}
```

`RequireRole` returns a `FORBIDDEN` response when the role is missing. `saveIfAllowed` stands for your application's resource-level check and write. Room membership controls who receives events; it does not authorize operations. See [Context, Principal & Errors](/docs/api-reference/context-principal-and-errors/).

## Revoke a live session

In your authenticated logout or authorized admin handler, invalidate the session in your store first so it cannot be reused for a new upgrade. Then call `socket.DisconnectSession(id)` with the non-empty, verified session ID. This closes current connections on that socket whose `Principal.Claims["session_id"]` matches `id`. Setting `Principal.SessionID` alone does **not** make `DisconnectSession` match. To close a subject's connections across all sessions on that socket, use `DisconnectSubject(subject)`.

The configured `ValidateAuthenticated` callback is a fallback for expiry or revocation outside that handler. Opsocket checks authenticated connections every `AuthCheckInterval` (30 seconds by default) and closes a connection when the callback returns `false`. A disconnect does not itself revoke a session in the store. In a multi-process deployment, closing connections immediately requires notifying each process that owns those connections. See [Socket & Attach](/docs/api-reference/socket-and-attach/) for the full option list.
