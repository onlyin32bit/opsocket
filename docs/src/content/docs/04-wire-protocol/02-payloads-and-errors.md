---
title: Payloads & Errors
description: Complete JSON payload schemas for Greeting, Event, Request, Response, Heartbeat, and structured ResponseStatus error codes.
order: 2
---

All wire payload types are defined in package `github.com/onlyin32bit/opsocket/protocol` (`protocol/base.go`) and verified by round-trip tests in `protocol/wire_test.go`.

## Greeting (`o: 0`)

Sent immediately by the server as the first frame on every connection:

```json title="Greeting frame"
{
  "o": 0,
  "d": {
    "protocol_version": 1,
    "client_id": "c1",
    "server_time": 1700000000000,
    "authenticated": true,
    "subject": "usr_42",
    "roles": ["editor"],
    "debug": false,
    "view": ""
  }
}
```

| Field | Type | Presence | Description |
| --- | --- | --- | --- |
| `protocol_version` | `int` | always | Wire format version (`1`). |
| `client_id` | `string` | always | Server-assigned UUID for this connection. |
| `server_time` | `int64` | always | Server Unix timestamp in milliseconds. |
| `authenticated` | `bool` | always | `true` when `Principal.Subject != ""`. |
| `subject` | `string` | `omitempty` | Authenticated principal subject. |
| `roles` | `string[]` | `omitempty` | Authenticated principal roles. |
| `debug` | `bool` | `omitempty` | Set when `socket.SetDebug(true)` is enabled. |
| `view` | `string` | `omitempty` | `"public"` when connected with `?view=public`. |

## Event (`o: 2`)

```json title="Event frame"
{
  "o": 2,
  "d": {
    "eventType": "board.updated",
    "eventData": {
      "total": 5
    }
  }
}
```

`eventData` is omitted when the server emits an event with `nil` data.

## Request (`o: 3`)

```json title="Request frame"
{
  "o": 3,
  "d": {
    "requestId": "r1",
    "requestType": "Board.Increment",
    "requestData": {
      "amount": 5
    }
  }
}
```

- Use a distinct `requestId` for every in-flight request on a connection so replies can be matched unambiguously.
- `requestData` may be omitted for operations whose Go request type is `struct{}` or accepts a zero value.

## Response (`o: 4`)

### Success reply

```json title="Success response frame"
{
  "o": 4,
  "d": {
    "requestId": "r1",
    "requestType": "Board.Increment",
    "requestStatus": {
      "ok": true
    },
    "responseData": {
      "total": 5
    }
  }
}
```

`responseData` is omitted for operations that return only `error` (or `nil` data).

### Error reply

```json title="Structured error response frame"
{
  "o": 4,
  "d": {
    "requestId": "r2",
    "requestType": "App.Update",
    "requestStatus": {
      "ok": false,
      "code": "CONFLICT",
      "message": "version changed",
      "details": {
        "resource": "document"
      },
      "retryable": true,
      "version": 7
    }
  }
}
```

### `ResponseStatus` fields

| Field | Type | Description |
| --- | --- | --- |
| `ok` | `bool` | `true` on success, `false` on error. |
| `code` | `string` | Machine-readable error code (omitted when empty). |
| `message` | `string` | Human-readable safe message (omitted when empty). |
| `details` | `Record<string, any>` | Optional structured metadata from `opsocket.Error.Details`. |
| `retryable` | `bool` | Optional hint indicating whether the client can retry. |
| `version` | `int64` | Optional optimistic-concurrency version number. |

### Built-in error codes

| Code | When emitted |
| --- | --- |
| `NOT_FOUND` | `requestType` does not match any registered `Namespace.Method`. |
| `BAD_REQUEST` | `requestData` failed JSON decoding or contained an unknown field. |
| `FORBIDDEN` | Handler called `ctx.RequireRole(role)` and the principal lacked that role. |
| `INTERNAL` | Handler returned a non-`*opsocket.Error`, panicked, or returned a value that failed JSON marshaling. |
| `SLOW_CLIENT` | Internal transport error (`Retryable: true`) returned by `enqueue` when a client's 256-frame send queue overflows and the server disconnects it. |

## Heartbeat (`o: 5`)

Client probe (Client → Server):

```json title="Client heartbeat probe"
{
  "o": 5,
  "d": {
    "client_time": 1700000000010
  }
}
```

Server echo (Server → Client):

```json title="Server heartbeat reply"
{
  "o": 5,
  "d": {
    "server_time": 1700000000024,
    "client_time": 1700000000010
  }
}
```

Unsolicited server heartbeats sent every `25s` carry only `server_time` (`client_time` is omitted because its value is `0`).
