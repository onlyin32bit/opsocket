---
title: Envelopes & Opcodes
description: Wire Protocol v1 frame structure and all six operation codes (0 through 5) defined in protocol/base.go.
order: 1
---

Every application frame sent over an `opsocket` WebSocket is a UTF-8 JSON text frame wrapped in a compact two-field envelope:

```json title="protocol.Envelope"
{
  "o": 3,
  "d": {}
}
```

| Field | Go field | Type | Description |
| --- | --- | --- | --- |
| `o` | `Envelope.Operation` | `uint8` | Operation code (`0` through `5`). |
| `d` | `Envelope.Data` | `json.RawMessage` | Operation-specific JSON payload. |

The greeting's `protocol_version` field (`1`) identifies this wire format independently of the Go module version.

## Operation codes

Defined in `protocol/base.go`:

| `o` | Constant | Direction | Payload struct | Behavior |
| --- | --- | --- | --- | --- |
| `0` | `OperationGreeting` | Server → Client | `GreetingPayload` | Always the **first** frame queued on a new connection. Carries `protocol_version`, `client_id`, `server_time`, auth state, roles, `debug`, and `view`. |
| `1` | `OperationAuthentication` | Reserved | `AuthenticatePayload` | Ignored by the server. Authentication is established during the HTTP upgrade handshake. |
| `2` | `OperationEvent` | Server → Client | `EventMessage` | Server-pushed event broadcast globally, to one or more rooms, or to a single connection. |
| `3` | `OperationRequest` | Client → Server | `RequestPayload` | Named RPC call targeting `Namespace.Method`, correlated by a client-supplied `requestId`. |
| `4` | `OperationResponse` | Server → Client | `ResponsePayload` | Correlated reply matching `requestId` and `requestType`, with structured `requestStatus` and optional `responseData`. |
| `5` | `OperationHeartbeat` | Bidirectional | `HeartbeatPayload` | Unsolicited server heartbeat every 25s (`server_time`), plus client-initiated probe echo (`client_time` + `server_time`). |

## Frame flow example

A typical browser session exchanges frames in this order:

```text
Client                                   Server (opsocket)
  │                                              │
  │──── HTTP GET /ws (Upgrade + Cookie/Origin) ─►│  1. OriginAllowed + Authenticate
  │◄─── 101 Switching Protocols ─────────────────│
  │◄─── o:0 Greeting {protocol_version:1,...} ───│  2. Guaranteed first frame
  │                                              │
  │──── o:3 Request {requestId:"r1", ...} ──────►│  3. Strict JSON decode + handler
  │◄─── o:2 Event {eventType:"board.updated"} ───│  4. Event emitted during handler
  │◄─── o:4 Response {requestId:"r1", ok:true} ──│  5. Correlated reply
  │                                              │
  │◄─── o:5 Heartbeat {server_time:...} ─────────│  6. Unsolicited every 25s
  │──── o:5 Heartbeat {client_time:42} ─────────►│  7. Client RTT/clock probe
  │◄─── o:5 Heartbeat {client_time:42, ...} ─────│  8. Echo with server_time
```

## Malformed frames

- Incoming frames whose outer `Envelope` JSON is invalid are ignored without closing the connection.
- Incoming `OperationRequest` frames whose `d` payload cannot unmarshal into `RequestPayload` are ignored (since no `requestId` is available to reply to).
- Incoming `OperationRequest` frames with a valid `RequestPayload` envelope but invalid or unknown fields inside `requestData` return an `OperationResponse` (`o: 4`) with `code: "BAD_REQUEST"`.
- Frames exceeding `AttachOptions.ReadLimit` (default `1 MiB`) terminate the connection at the WebSocket layer.

See [Payloads & Errors](/docs/wire-protocol/payloads-and-errors/) for the full JSON schema of each opcode and `ResponseStatus`.
