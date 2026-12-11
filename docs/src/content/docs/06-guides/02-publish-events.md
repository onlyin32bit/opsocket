---
title: Publish Events
description: Send events from a Go operation to the caller, a connection, a room, or everyone on the socket.
order: 2
---

Use `ctx.Event(...).Publish()` inside an operation when the server needs to push an update separately from the operation reply. The fluent API shown here was added in v0.2.0. If you're on v0.1.0, see the direct emitters in [Events & Rooms](/docs/core-concepts/events-and-rooms/).

## Publish a map payload

After a save succeeds, notify the caller and anyone currently subscribed to the `editors` room. The following is a helper called from an operation handler after the save:

```go
func notifySaved(ctx *opsocket.Ctx, documentID string) error {
	return ctx.Event(opsocket.NewEvent("document.saved", opsocket.Map{
		"documentId": documentID,
	})).ToSelf().ToRoom("editors").Publish()
}
```

The browser receives an event frame (`o: 2`) with `d.eventType` set to `document.saved` and `d.eventData` containing the map. A caller who is also in `editors` gets at most one copy. If the handler publishes to the caller before returning, the event is queued before the reply to that request. See [Payloads & Errors](/docs/wire-protocol/payloads-and-errors/) for both frame shapes.

## Choose recipients explicitly

| Target | Who can receive the event |
| --- | --- |
| `ToSelf()` | The connection that invoked the operation. |
| `ToID(id)` | The connection with that client ID. Use the greeting's `client_id` or the ID obtained from `ctx.ClientID()` on the target connection. |
| `ToRoom(room)` | Connections in the named room when you publish. |
| `ToAll()` | All connected clients on this socket, including the caller. |

For example, `ctx.Event(event).ToSelf().ToID(peerConnectionID).Publish()` selects the caller and one other connection without broadcasting. A connection ID is not a user ID or a session ID, and it changes on reconnect. If your application lets callers choose a destination, check that they can send to it before publishing. Rooms route events; joining a room does not authorize a client to publish to it. Check permissions when admitting clients to private rooms, too. See [Protect an Endpoint](/docs/guides/protect-an-endpoint/).

`Publish` requires at least one explicit target. It returns validation or encoding errors before queuing frames. A `nil` error means publication was attempted, not that anyone received the event: no matching clients is a successful no-op, closed connections are skipped, and a full send queue disconnects the slow client. See [Delivery & Backpressure](/docs/core-concepts/delivery-and-backpressure/).

## Use a typed payload

`NewEvent` can also take a struct directly. If you prefer a type that defines both the event name and its payload, give it a concrete `Json()` return type and adapt it with `TypedEvent`:

```go
type scorePayload struct {
	Total int `json:"total"`
}

type scoreChanged struct{ Payload scorePayload }

func (e scoreChanged) Name() string       { return "score.changed" }
func (e scoreChanged) Json() scorePayload { return e.Payload }

func publishScore(ctx *opsocket.Ctx, total int) error {
	event := opsocket.TypedEvent(scoreChanged{Payload: scorePayload{Total: total}})
	return ctx.Event(event).ToRoom("scoreboard").Publish()
}
```

The adapter makes `Json() scorePayload` usable where `opsocket.Event` requires `Json() any`.

The same type can also feed the [generated TypeScript contract](/docs/typescript/contract-generation/), so the event name and payload are written once. This was added in v0.3.0:

```go
opsocket.TypeScriptSchema{
	EventTypes: []opsocket.EventDeclaration{scoreChanged{}},
}
```

`WriteTypeScript` calls `Name()` on the zero value you pass and reads the payload type from the return type of `Json()`. So `Name()` must return a constant that does not depend on the struct's fields, and `Json()` must return a concrete type, not `any`. Generation fails with an error otherwise. If you use the same name in `TypeScriptSchema.Events`, generation fails instead of picking one.
