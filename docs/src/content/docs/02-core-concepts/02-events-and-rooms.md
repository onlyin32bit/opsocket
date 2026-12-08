---
title: Events & Rooms
description: Broadcast events to all clients, a single room, or multiple rooms with single-marshal fan-out, automatic deduplication, and default role rooms.
order: 2
---

Alongside correlated RPC replies, `opsocket` pushes real-time events (`o: 2`) to connected clients. Every broadcast marshals the `EventMessage` **once** and enqueues the shared byte slice onto each recipient's send queue.

## Emitting events

Inside a handler, create an event on `ctx`, select recipients, and call `Publish`:

```go title="Send a notice to the caller and the editors"
return ctx.Event(opsocket.NewEvent("notice", opsocket.Map{"text": "saved"})).
	ToSelf().ToRoom("editors").Publish()
```

| Target | Recipients |
| --- | --- |
| `ToAll()` | Every connected client on this socket, including the caller. |
| `ToSelf()` | The calling connection only. |
| `ToID(id)` | A connection by its client ID, not by user or session ID. |
| `ToRoom(room)` | Clients in the room when you publish. |

Targets combine. A caller who is also an editor gets one copy in the example above. Select at least one target explicitly. `Publish` returns invalid-event or JSON encoding errors before queueing any frames. Zero matching clients is a successful no-op. A `nil` error does not confirm delivery.

`NewEvent` accepts a Go struct or a map. `TypedEvent` adapts an event whose `Json` method returns a concrete payload type. See [Publish Events](/docs/guides/publish-events/) for both forms and guidance on deciding who may send to a room.

### Direct emitters

The existing socket and context helpers are unchanged:

| Method | Recipients | Notes |
| --- | --- | --- |
| `socket.EmitEvent(event, data)` | All connected clients | Pass `nil` for `data` to omit `eventData`. |
| `socket.EmitEventToRoom(room, event, data)` | Clients currently in `room` | Convenience wrapper around `EmitEventToRooms`. |
| `socket.EmitEventToRooms(rooms, event, data)` | Clients in **any** of `rooms` | Deduplicated: a client belonging to multiple listed rooms receives **one** copy. |
| `ctx.EmitToThisConn(event, data)` | Calling client only | Returns an error if `json.Marshal` fails or the client is closed/full. |

```go title="Broadcasting from a controller"
// Broadcast to one room
b.socket.EmitEventToRoom("scoreboard", "board.updated", updated)

// Broadcast to several rooms without duplicates
socket.EmitEventToRooms([]string{"role:admin", "role:editor"}, "audit.entry", entry)

// Send directly to the requesting connection
if err := ctx.EmitToThisConn("notice", map[string]string{"text": "saved"}); err != nil {
	return err
}
```

## Managing rooms

Rooms are in-process sets attached to each `*Client`, guarded by a per-client `sync.RWMutex`.

- Call `ctx.Join(room)` from a handler to subscribe the caller to `room` (empty names are ignored).
- Call `ctx.Leave(room)` to unsubscribe.
- Call `socket.RoomSize(room)` to count currently connected clients in a room.

```go title="Room join and leave handlers"
func (*chat) Join(ctx *opsocket.Ctx, req roomRequest) error {
	room, err := chatRoom(req.Room)
	if err != nil {
		return err
	}
	ctx.Join(room)
	return nil
}

func (*chat) Leave(ctx *opsocket.Ctx, req roomRequest) error {
	room, err := chatRoom(req.Room)
	if err != nil {
		return err
	}
	ctx.Leave(room)
	return nil
}
```

## Automatic rooms on connect

When `registerClient` registers a newly upgraded connection, it automatically joins two kinds of rooms before exposing the client to broadcasts:

1. **`"public"`** — joined automatically whenever `!principal.Authenticated()` (including connections that used `?view=public`).
2. **`"role:<role>"`** — joined automatically for every role present in `principal.Roles` (for example `"role:editor"` or `"role:viewer"`).

This lets you push operator-only or audience-only events without requiring clients to manually subscribe to their own role room:

```go
socket.EmitEventToRoom("role:editor", "board.draft_saved", draft)
socket.EmitEventToRoom("public", "board.published", snapshot)
```

## Ordering and reconnect behavior

- **Event vs. reply ordering:** If a handler publishes to the caller before returning, that event is queued before the reply for the same request.
- **No replay on disconnect:** Room membership exists only for the lifetime of a connection. When a client disconnects and reconnects, it must re-join its rooms and request a fresh state snapshot (as shown in `examples/board`'s `Board.Subscribe`).
- **Single-process scope:** Rooms live in memory inside one Go process. Multi-node deployments should bridge cross-process events through an external pub/sub broker that calls `EmitEvent*` on each node.
