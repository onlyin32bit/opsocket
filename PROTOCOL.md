# Wire protocol v1

Every application frame is JSON with an operation code `o` and a payload `d`. The [Go definitions](protocol/base.go) are the source of truth for fields not shown below. The greeting's `protocol_version` describes the wire format, not the Go module version.

| `o` | Direction | Example `d` |
| --- | --- | --- |
| `0` Greeting | Server → client, first frame | `{"protocol_version":1,"client_id":"c1","server_time":1700000000000,"authenticated":false}` |
| `1` Authentication | Reserved; ignored by this server | Authentication happens at the HTTP upgrade. |
| `2` Event | Server → client | `{"eventType":"board.updated","eventData":{"total":5}}` |
| `3` Request | Client → server | `{"requestId":"r1","requestType":"Board.Increment","requestData":{"amount":5}}` |
| `4` Response | Server → client | `{"requestId":"r1","requestType":"Board.Increment","requestStatus":{"ok":true},"responseData":{"total":5}}` |
| `5` Heartbeat | Both directions | A probe sends `{"client_time":42}`; the reply echoes `client_time` and adds `server_time`. The server also sends unsolicited heartbeats with `server_time`. |

Match replies by `requestId`; use a distinct ID for each pending request. `requestData`, `responseData`, and `eventData` may be omitted. An error reply has `requestStatus.ok: false` and a `code` and `message`. For example, an operation reply that cannot be encoded returns `{"ok":false,"code":"INTERNAL","message":"operation failed"}` without the original payload. That error does not mean the handler's side effects were rolled back.

## Handshake and delivery

- `AttachToFiberWithOptions` requires an authenticated principal (a non-empty `Subject`) by default. `AllowAnonymous: true` opts into anonymous upgrades, as does the `AttachToFiber` shortcut. `view=public` is always anonymous and cannot connect to an authenticated-only endpoint. Check operation permissions separately from handshake authentication.
- Requests are handled one at a time per connection. Frames queued for a connection are sent in queue order, but an event can arrive before the reply to the request that triggered it. There is no global ordering guarantee for concurrent publishers.
- Rooms, events, and pending replies are not replayed after disconnect. A slow client can be disconnected when its queue fills. On reconnect, rejoin rooms and fetch a fresh snapshot. Do not blindly retry a mutation just because its reply was lost.

## TypeScript generation

`WriteTypeScript` reads the registered Go request/response types and the supplied event types. Prefer plain JSON data structs: exported fields with ordinary `json` names and `omitempty`, strings, booleans, numbers, pointers, slices, arrays, and maps with JSON-compatible keys. Under Go's `encoding/json` defaults, nil slices and maps can encode as `null`; `[]byte` encodes as a base64 string or `null`. An optional property can be absent; generated types may also allow `null` for an optional Go type that can itself be nil.

The generator does not validate JSON in the browser. Interfaces, raw JSON, and arbitrary `MarshalJSON` output may appear as `unknown`. Custom JSON encoders, embedded-field conflicts, tag options like `,string` or `omitzero`, and integer precision beyond JavaScript's safe range are not fully modeled. Use explicit wire DTOs and type-check representative payloads if you rely on those features.
