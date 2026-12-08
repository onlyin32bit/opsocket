---
title: Examples
description: Walkthrough of the three runnable examples in the repository—Hello, Rooms, and Scoreboard.
order: 3
---

All examples live under `examples/`, listen on loopback (`127.0.0.1`), and store state in memory. Run them from the repository root.

| Example | Command | Port | What it demonstrates |
| --- | --- | --- | --- |
| **Hello** | `go run ./examples/hello` | `8080` | Single controller operation, reply, broadcast event, `-generate` TypeScript output. |
| **Rooms** | `go run ./examples/rooms` | `8081` | Joining and leaving rooms (`ctx.Join` / `ctx.Leave`), room-targeted broadcasts, structured validation errors. |
| **Scoreboard** | `go run ./examples/board` | `8082` | Fail-closed cookie auth, `viewer` and `editor` roles, reconnect snapshot pattern, live `DisconnectSession`, TypeScript codegen. |

## Browser console helpers

Paste these helpers into the browser console on any example page to connect and call operations interactively:

```js title="Console helpers"
function connect() {
	const ws = new WebSocket('ws://' + location.host + '/ws');
	ws.addEventListener('message', ({ data }) => console.log(JSON.parse(data)));
	return ws;
}

let socket = connect();
let requestId = 0;

function call(requestType, requestData) {
	socket.send(JSON.stringify({
		o: 3,
		d: { requestId: String(++requestId), requestType, requestData }
	}));
}
```

## Rooms (`examples/rooms`)

Start the server:

```bash
go run ./examples/rooms
```

Open `http://127.0.0.1:8081` in two tabs, paste the console helpers, and wait for the greeting frame (`o: 0`). In both tabs, subscribe to `general`:

```js
call('Chat.Join', { room: 'general' });
```

After the replies arrive, send three test messages from one tab:

```js
call('Chat.Send', { room: 'general', text: 'Hello, room!' });
call('Chat.Send', { room: 'random', text: 'Nobody subscribed here yet' });
call('Chat.Send', { room: 'general', text: ' ' });
```

- Both tabs receive `chat.message` for `general`.
- Neither tab receives the `random` message because neither joined `chat:random`.
- The blank message fails validation with structured error code `INVALID_MESSAGE`.
- Calling `call('Chat.Leave', { room: 'general' })` in one tab immediately stops delivery to that tab.

> [!NOTE]
> In `examples/rooms`, room membership controls **delivery**, not permission to send. Any connected client can publish to either room unless your handler checks authorization.

## Scoreboard (`examples/board`)

The scoreboard example shows a full authenticated workflow using `AttachToFiberWithOptions` (which fails closed by default because `AllowAnonymous` is `false`).

```bash
go run ./examples/board
```

Open `http://127.0.0.1:8082` in a **regular** window and a **private/incognito** window so each has its own cookie jar.

### 1. Create demo sessions

In the regular window (editor):

```js
await fetch('/demo/session/editor', { method: 'PUT' });
```

In the private window (viewer):

```js
await fetch('/demo/session/viewer', { method: 'PUT' });
```

> [!WARNING]
> `/demo/session/:role` lets callers choose a role purely for local demonstration. In a real application, resolve roles from a verified login and set `Secure` cookies over HTTPS.

### 2. Subscribe with a snapshot and mutate with RBAC

Paste the console helpers into both windows after creating their sessions. Once each receives its greeting frame, subscribe:

```js
call('Board.Subscribe', {});
```

`Board.Subscribe` joins the `"scoreboard"` room **while holding the board mutex** and returns the current `total` in its reply. That gives newly connected and reconnecting clients a consistent starting snapshot without replaying historical events.

From the **editor** window:

```js
call('Board.Increment', { amount: 5 });
```

Both windows receive `board.updated` (`o: 2`). If the **viewer** window tries the same operation, `ctx.RequireRole("editor")` returns `FORBIDDEN`.

### 3. Reconnect resync and live session revocation

Close the viewer socket with `socket.close()`, increment the total again from the editor, then run `socket = connect()` and `call('Board.Subscribe', {})` in the viewer. The viewer catches up immediately from the subscribe snapshot.

To revoke the viewer's session and forcibly close its active WebSocket connection via `socket.DisconnectSession(id)`:

```js
await fetch('/demo/session', { method: 'DELETE' });
```

### 4. Generate types for Scoreboard

```bash
go run ./examples/board -generate > opsocket.gen.ts
```

This emits `BoardSubscribeRequest`, `BoardSubscribeResponse`, `BoardIncrementRequest`, `BoardIncrementResponse`, `BoardUpdatedEvent`, plus `OpsocketOperations` and `OpsocketEvents`.
