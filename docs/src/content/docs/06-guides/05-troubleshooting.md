---
title: Troubleshoot a Connection or Request
description: Diagnose startup failures, WebSocket upgrade errors, missing events, and stale TypeScript contracts.
order: 5
---

Start where the failure occurs: server startup, the HTTP upgrade, or a frame sent after connecting. In the browser's Network panel, a successful WebSocket upgrade returns `101 Switching Protocols`. The first server frame should be the greeting (`o: 0`).

## The server does not start

- **`Listen` requires `Config.Authenticate` or explicit `Config.AllowAnonymous`.** `DefaultConfig()` sets the default path but does not enable anonymous connections. Set `Authenticate` before calling `New`, or set `AllowAnonymous: true` only if the route is intentionally public. See [Run a Standalone Server](/docs/getting-started/standalone-server/).
- **`New`, `Listen`, or `NewEvent` is undefined.** These APIs were added in v0.2.0. Check which `github.com/onlyin32bit/opsocket` version your Go module resolves, and run `go get github.com/onlyin32bit/opsocket@v0.2.0` to upgrade. If you stay on v0.1.0, use `NewSocket`, register with `RegisterRequestController`, and [attach to Fiber](/docs/getting-started/attach-to-fiber/).

## The upgrade does not return 101

| Symptom | What to check |
| --- | --- |
| `/` returns `404` | The standalone server does not mount a homepage. Connect to `/ws` by default, or to the configured `Config.Path`. |
| The WebSocket URL returns `404` | Check the exact mount path, including any Fiber group prefix or reverse-proxy rewrite. Verify you're connecting to the right host and port. |
| `401 Unauthorized` | Inspect whether the upgrade request carries the expected session cookie and whether the authenticator returns a non-empty subject. A private endpoint rejects `?view=public`. Authentication happens during the HTTP upgrade, not in a WebSocket message. |
| `403 Forbidden` | Compare the browser's `Origin` with the request `Host` seen by the app. The default policy expects an HTTP(S) origin with the same host and port. For a deliberately separate frontend, configure `OriginAllowed` on the Fiber attachment. |
| A plain HTTP response or an upgrade error | Open the route with a WebSocket client, not a browser address bar or `fetch`. Use `wss://` from an HTTPS page and check that any reverse proxy forwards the WebSocket upgrade to the upstream app. |

See [Authentication & Sessions](/docs/core-concepts/authentication-and-sessions/) and the [Browser Client guide](/docs/guides/browser-client/).

## The operation fails or never replies

Check the outgoing frame against [Payloads & Errors](/docs/wire-protocol/payloads-and-errors/). Send `o: 3` with `requestId`, `requestType`, and any `requestData` inside `d`. Match replies (`o: 4`) by `requestId` and check `d.requestStatus.ok`.

- **`NOT_FOUND`:** Match `requestType` to the registered `Namespace.Method`, including case. For example, `Board.Increment` is not `board.increment`. Check for registration errors on startup.
- **`BAD_REQUEST`:** Check `requestData` against the Go request type. Use its JSON field names and value types; unexpected fields in a struct request are rejected. For example, send `{"amount":5}` rather than `{"amount":"5"}` for an integer field.
- **No reply:** Invalid JSON or a request payload the server cannot decode can be ignored before dispatch. Verify the `o` and `d` envelope as well as the payload keys. Also check whether the socket closed while the request was in flight.

## An event is missing, or the client reconnects to stale state

Look for `o: 2` and match `d.eventType` exactly; events are separate from `o: 4` replies. Register the event listener before sending the operation that triggers it: an event to the caller can arrive before the reply. On the server, check for a publish error, confirm the recipient is connected to the same socket, and verify the current room membership or connection ID. A successful publication does not confirm receipt, and queue overflow can disconnect a slow client.

A reconnect creates a new connection ID. Prior manual room memberships do not carry over, and missed events are not replayed. Subscribe again and fetch a fresh snapshot from the server. See [Reconnect and Resync](/docs/guides/reconnect-and-resync/) and [Delivery & Backpressure](/docs/core-concepts/delivery-and-backpressure/).

## TypeScript disagrees with the server

Regenerate the contract from the same controller registry and Go types that the running server uses. Check that `TypeScriptSchema.Events` (or an `EventTypes` entry) contains each exact wire event name and the payload type actually sent. Confirm the browser imports the regenerated file, then type-check the client. Generated types do not validate incoming JSON at runtime; inspect the actual frame if the types and payload still disagree. See [Contract Generation](/docs/typescript/contract-generation/) for limitations with custom JSON encoding.
