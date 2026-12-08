---
title: Delivery & Backpressure
description: Per-client bounded write queues, single writer goroutines, heartbeat/pong liveness, Fiber connection lifecycle safety, and reconnect patterns.
order: 4
---

`opsocket` decouples event publishers from network I/O so one slow or wedged client cannot stall broadcasts or block application locks.

## One writer, bounded queue per client

Fan-out never calls `conn.WriteMessage` directly on the caller's goroutine. Instead:

1. Every registered client owns a buffered channel `send` with capacity **`256` frames** (`sendQueueSize`).
2. `registerClient` enqueues the initial `OperationGreeting` frame **before** adding the client to the socket map, guaranteeing the greeting is always the very first frame sent.
3. A single dedicated `writeLoop` goroutine drains `client.send` and is the **only** goroutine writing data frames to that WebSocket connection.
4. `enqueue` performs a non-blocking send (`select { case client.send <- frame: ... default: }`). If the queue is full, `opsocket` logs a warning, disconnects **only** that slow client, and returns `SLOW_CLIENT` (`Retryable: true`).

```text
Publisher / Handler
   │
   ├─► encodeEvent() once
   │
   ├─► client A: non-blocking enqueue ──► send[256] ──► writeLoop A ──► TCP
   ├─► client B: non-blocking enqueue ──► send[256] ──► writeLoop B ──► TCP
   └─► client C: queue full ──► closeClient(C) (A & B unaffected)
```

## Timing defaults and heartbeats

| Constant | Default | Purpose |
| --- | --- | --- |
| `sendQueueSize` | `256` frames | Bounded outbound buffer per client before slow-client disconnect. |
| `writeWait` | `10s` | Per-frame write deadline set before every data write and ping control frame. |
| `pingEvery` | `25s` | Interval for server WebSocket `Ping` frames and unsolicited `OperationHeartbeat` frames. |
| `pongWait` | `60s` | Read deadline refreshed on every WebSocket `Pong` frame. |
| `ReadLimit` | `1 MiB` (`1 << 20`) | Maximum incoming WebSocket frame size (configurable via `AttachOptions.ReadLimit`). |

Every `25s`, `writeLoop` sends **both**:

1. A WebSocket protocol **Ping** frame — browsers answer with a Pong automatically, refreshing the server's `60s` `pongWait` read deadline.
2. An application-level **`OperationHeartbeat` (`o: 5`)** text frame containing `{"server_time": <unix_ms>}` — because browser JavaScript cannot observe WebSocket protocol pings, this lets client code detect dead links and track server time.

Clients can also send `{"o": 5, "d": {"client_time": <ms>}}` at any time; the server immediately queues an echo containing both `client_time` and `server_time` so the client can estimate RTT and clock offset.

## Ordering guarantees

- **Per-connection request execution:** Incoming `OperationRequest` frames on a single connection are dispatched sequentially on that connection's read loop.
- **Per-client outbound order:** Frames queued for a client are written in strict FIFO queue order.
- **No cross-publisher global order:** Concurrent goroutines calling `EmitEvent` have no global serialization guarantee across different clients.
- **Events vs. responses:** An event emitted inside a handler before returning is enqueued ahead of that handler's response frame.

## Safe Fiber connection lifecycle

Fiber pools and recycles `*websocket.Conn` wrappers as soon as the WebSocket handler returns. `opsocket` prevents stale references from touching recycled wrappers:

- `closeClient` acquires `client.lifecycle`, marks `client.closed = true`, cancels `client.Ctx`, sets `SetReadDeadline(time.Now())` to wake a blocked reader immediately, closes the connection, and removes it from `s.clients` only if the map still points to that exact `*Client`.
- The handler's `defer` calls `s.closeClient(client)` and then blocks on `<-client.writerDone`, ensuring `writeLoop` has exited before Fiber can recycle the wrapper.
- Every `Ctx` captures its `*Client` pointer directly, so retained contexts from a retired session return `net.ErrClosed` instead of writing into a replacement session.

## Reconnect and snapshot pattern

`opsocket` intentionally does **not** buffer or replay rooms, events, or in-flight replies across disconnects:

- On reconnect, wait for the new greeting (`o: 0`), rejoin rooms, and fetch a fresh state snapshot.
- Combine room subscription and snapshot fetch inside one operation while holding your state lock (as in `examples/board`'s `Board.Subscribe`) so no updates are missed between reading the snapshot and joining the room.
- Do not blindly retry non-idempotent mutations when a disconnect loses a reply—the server may have already applied the change before the reply was written.
