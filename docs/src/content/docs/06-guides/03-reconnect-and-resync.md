---
title: Reconnect and Resync
description: Restore a scoreboard subscription after a disconnect, fetch current state, and handle mutations whose replies were lost.
order: 3
---

After a disconnect, open a new WebSocket, wait for its greeting, and subscribe again. The new connection has a new `client_id` even if it uses the same login session. opsocket does not restore room membership or replay missed events or replies.

## Watch a viewer catch up

From the repository root, run `go run ./examples/board`. Open `http://127.0.0.1:8082` in a regular window and a private window so the editor and viewer use separate cookies. In their respective consoles, create the demo sessions:

```js
// Regular window
await fetch('/demo/session/editor', { method: 'PUT' });
```

```js
// Private window
await fetch('/demo/session/viewer', { method: 'PUT' });
```

Both requests should return HTTP 204. The demo lets callers pick their role; use a verified login in an actual app.

Paste the `connectOpsocket` helper from [Build a Browser Client](/docs/guides/browser-client/) into both consoles, then run these commands in each window:

```js
const openBoard = () => connectOpsocket(
  'ws://127.0.0.1:8082/ws',
  (type, data) => console.log('event', type, data),
);
let board = await openBoard();
console.log('client', board.greeting.client_id);
console.log('snapshot', await board.call('Board.Subscribe', {}));
```

`Board.Subscribe` joins the `scoreboard` room and replies with the current `{ total }`. Try the following in order:

1. In the editor, run `await board.call('Board.Increment', { amount: 5 })`. Both windows receive `board.updated` with the new total. Only the editor gets the reply. The viewer can subscribe but gets `FORBIDDEN` if it calls `Board.Increment`.
2. In the viewer, run `board.socket.close()` and wait for that socket to close. In the editor, run `await board.call('Board.Increment', { amount: 5 })` again. The disconnected viewer misses this event.
3. In the viewer, run `board = await openBoard()` and check `board.greeting.client_id` against the first ID. Run `await board.call('Board.Subscribe', {})` again. The reply includes both increments (`{ total: 10 }` on a fresh server with no other writers), without replaying the missed `board.updated`.
4. Increment once more from the editor. The viewer should receive `board.updated` again because the new connection joined the room.

## Reconcile the snapshot with live events

The demo holds the same mutex when subscribing and incrementing, so no increment can slip between joining the room and reading the total. But the subscription reply is sent after the handler returns and releases the lock. An editor's update can still reach the viewer before the viewer receives its subscription reply. Rendering every update immediately, then overwriting it with the reply, can put an older total back on screen.

For an app that needs to handle concurrent changes, add an application-level revision to both snapshots and events. For example, increment a per-board revision with each committed change and include it with the total. Register the event handler before subscribing, buffer updates while waiting for the snapshot, then install the snapshot and apply buffered full-state updates only when their revisions are newer than the displayed revision. Use the same comparison for subsequent events. If events carry deltas instead of full state, apply them in revision order and request a fresh snapshot when you detect a gap. opsocket does not provide revisions, a replay cursor, or this merge policy.

## Choose what to retry

- **Reconnect with backoff.** On an unexpected close, mark the view stale and schedule one connection attempt at a time. For example, start with a 500 ms delay, double it after each failure up to 30 seconds, and add jitter. Reset the delay after you have a working subscription, not just an open socket. Stop retrying when the user signs out or closes the view.
- **Check the session when reconnects fail.** The demo authenticates each upgrade from its session cookie. Run `await fetch('/demo/session', { method: 'DELETE' })` in the viewer to revoke that session and close its live socket; a new upgrade will fail until you recreate the session. In a real app, check the session through your app's HTTP authentication flow rather than treating a browser WebSocket error as proof that the user signed out. An authenticated greeting also does not prove the user still has the role needed for a specific operation. See [Protect an Endpoint](/docs/guides/protect-an-endpoint/).
- **Resubscribe, but don't resend pending mutations.** If the socket closes or a request times out after sending `Board.Increment`, the server might already have changed the total. Start with a fresh `Board.Subscribe`; the snapshot shows current state but cannot prove which client made a change. If you need safe mutation retries, design server-side deduplication around a stable application idempotency key. The wire `requestId` only correlates a reply with a pending call.

For delivery limits, see [Delivery & Backpressure](/docs/core-concepts/delivery-and-backpressure/).
