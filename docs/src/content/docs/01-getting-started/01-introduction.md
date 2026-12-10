---
title: Introduction
description: Learn how opsocket handles WebSocket calls and events, then choose a starting point for your Go server or browser client.
order: 1
---

`opsocket` lets a Go server answer named calls and push live events over the same WebSocket. A browser can call a method such as `Hello.Say` and, on that same connection, listen for broadcasts such as `hello.greeted`.

Start a standalone server with `New`, `Register`, and `Listen`, or mount the socket in an existing Fiber v2 app. Both paths use the same controller registry and wire protocol.

## Reading path

| If you want to… | Start here |
| --- | --- |
| See a request, reply, and broadcast in two tabs | [Quick Start](/docs/getting-started/quick-start/) |
| Start a server without setting up an HTTP app | [Run a standalone server](/docs/getting-started/standalone-server/) |
| Add WebSockets to a Fiber app you already run | [Attach to Fiber](/docs/getting-started/attach-to-fiber/) |
| Build a browser client and match replies to calls | [Connect from the browser](/docs/guides/browser-client/) |
| Send to the caller, a client ID, or a room | [Publish events](/docs/guides/publish-events/) |
| Handle a connection dropping mid-request | [Reconnect and resync](/docs/guides/reconnect-and-resync/) |

The repository also includes runnable [Hello, Rooms, and Scoreboard examples](/docs/getting-started/examples/).

## Why opsocket

opsocket matches replies to request IDs and handles JSON decoding, structured errors, and outgoing queues. Your app still owns its state, authentication policy, and permissions. Assign permissions in handlers; joining a room only tells the server which events a connection should receive.

The TypeScript generator reads request and reply types from the registered controllers. Event payloads are listed separately in `TypeScriptSchema.Events`. The output is a set of types, not a WebSocket client or a runtime validator.

### When opsocket fits

Use it when a Go service needs both named calls and server-pushed updates over one connection. For example, an editor can call `Board.Increment` while viewers of the same scoreboard receive a `board.updated` event. If the frontend is written in TypeScript, generate the request, reply, and event types from the server's Go types.

The browser uses the standard `WebSocket` API with [opsocket's JSON wire protocol](/docs/wire-protocol/envelopes-and-opcodes/); it is not a Socket.IO endpoint. If you need durable replay or room fan-out across multiple server processes, supply that behavior in your app or use a system that provides it.

## Architecture at a glance

1. **Connect.** After the HTTP upgrade, the server sends a greeting with the wire version and a client ID for that connection.
2. **Call a Go method.** A request for `Hello.Say` carries a `requestId` and JSON input. opsocket decodes it into the method's Go argument and calls the handler.
3. **Receive a reply and any events.** The reply carries the same `requestId`. A broadcast has its own event name and payload; it can reach other clients and can arrive before the reply that triggered it.

See [Envelopes & Opcodes](/docs/wire-protocol/envelopes-and-opcodes/) for the actual JSON and [Socket & Attach](/docs/api-reference/socket-and-attach/) for Go signatures. opsocket requires Go 1.25+. Rooms and queued frames are local to a server process and are not replayed after disconnect.

## Testing and verification

The repository uses [Task](https://taskfile.dev/) to run Go race tests, `go vet`, fresh TypeScript generation, strict `tsc` compilation, and live Chromium E2E tests:

```bash title="Run the full test suite"
task test
```

Run individual suites with `task test:go` or `task test:e2e`. On Linux distributions missing Chromium system libraries, install them via `PLAYWRIGHT_WITH_DEPS=true task test`.
