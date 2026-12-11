---
title: Socket & Attach
description: Go API reference for standalone startup, controller registration, middleware, Fiber v2 attachment, and socket helpers.
order: 1
---

All symbols live in package `opsocket` (`github.com/onlyin32bit/opsocket`).

## Standalone server

```go
type Config struct {
	Path           string
	AllowAnonymous bool
	Authenticate   Authenticator
}

func DefaultConfig() Config
func New(config Config) *Socket
func (s *Socket) Register(namespace string, controller any) error
func (s *Socket) Listen(addr string) error
```

`DefaultConfig()` returns a fresh configuration with `/ws` and anonymous connections disabled. `Config{}` uses the same defaults. Change `Path` to mount at a different route; it must start with `/`.

`New` allocates the socket without opening a port. `Register` validates and registers the controller using the same registry as `RegisterRequestController`. Configure and register controllers before `Listen`. You can call `WriteTypeScript` without starting the server.

`Listen` owns the HTTP server at the supplied address, blocks while serving, and returns startup or listen errors. Set `Authenticate` or explicitly enable `AllowAnonymous` before calling it. To mount opsocket in an existing Fiber app, use the attachment methods below instead.

## Constructor & registration

```go
func NewSocket() *Socket
func (s *Socket) RegisterRequestController(namespace string, ctrl any) error
func (s *Socket) Use(middleware ...Middleware)
func (s *Socket) SetDebug(enabled bool)
```

| Symbol | Description |
| --- | --- |
| `NewSocket()` | Allocates a new `*Socket` with empty client and controller maps. |
| `RegisterRequestController(namespace, ctrl)` | Validates every exported method on non-nil pointer `ctrl` before publishing `<namespace>.<Method>`. Rejects invalid signatures and duplicate operation names. |
| `Use(middleware...)` | Appends operation middleware wrapping every matched request in registration order. |
| `SetDebug(enabled)` | Sets the `debug` flag included in `GreetingPayload`. Structured debug logs emit through `slog.Default()` when `slog.LevelDebug` is enabled. |

### Middleware & handler function types

```go
type OperationHandler func(*Ctx, json.RawMessage) (any, error)
type Middleware func(string, OperationHandler) OperationHandler
type Authenticator func(*fiber.Ctx) (Principal, error)
```

## Attaching to Fiber v2

```go
const ViewPublic = "public"

func (s *Socket) AttachToFiber(r fiber.Router, path string)
func (s *Socket) AttachToFiberWithOptions(r fiber.Router, path string, options AttachOptions)
```

`AttachToFiber` is a shortcut that calls `AttachToFiberWithOptions` with `AllowAnonymous: true` and the default same-origin check.

### `AttachOptions`

```go
type AttachOptions struct {
	Authenticate               Authenticator
	AllowAnonymous             bool
	RejectAuthenticationErrors bool
	OriginAllowed              func(*fiber.Ctx, string) bool
	ValidateAuthenticated      func(context.Context, Principal) bool
	AuthCheckInterval          time.Duration
	ReadLimit                  int64
}
```

| Field | Default | Description |
| --- | --- | --- |
| `Authenticate` | `nil` | Resolves a `Principal` during the HTTP upgrade handshake. Required when `AllowAnonymous` is `false`. |
| `AllowAnonymous` | `false` | When `false` (default), upgrades without a non-empty `Principal.Subject` fail with `401 Unauthorized`. |
| `RejectAuthenticationErrors` | `false` | When `true` alongside `AllowAnonymous: true`, non-nil errors from `Authenticate` still reject with `401` (useful for rejecting stale cookies while allowing missing cookies). |
| `OriginAllowed` | Same-origin (`http`/`https` host match) | Validates the HTTP `Origin` header when present; returning `false` responds `403 Forbidden`. |
| `ValidateAuthenticated` | `nil` | Optional periodic callback for authenticated connections. Returning `false` closes the client. |
| `AuthCheckInterval` | `30s` | Interval for `ValidateAuthenticated` checks. |
| `ReadLimit` | `1 MiB` (`1 << 20`) | Maximum incoming WebSocket message size in bytes. |

## Events, rooms & disconnects

```go
func (s *Socket) EmitEvent(event string, data interface{})
func (s *Socket) EmitEventToRoom(room, event string, data interface{})
func (s *Socket) EmitEventToRooms(rooms []string, event string, data interface{})
func (s *Socket) RoomSize(room string) int
func (s *Socket) DisconnectSubject(subject string)
func (s *Socket) DisconnectSession(sessionID string)
```

| Method | Behavior |
| --- | --- |
| `EmitEvent(event, data)` | Broadcasts `event` to all connected clients. Passing `nil` omits `eventData`. |
| `EmitEventToRoom(room, event, data)` | Broadcasts `event` to every client currently in `room`. |
| `EmitEventToRooms(rooms, event, data)` | Broadcasts **one** copy per client belonging to any room in `rooms`. |
| `RoomSize(room)` | Returns the count of connected clients currently in `room`. |
| `DisconnectSubject(subject)` | Closes all live connections whose `Principal.Subject == subject`. |
| `DisconnectSession(sessionID)` | Closes all live connections whose `Principal.Claims["session_id"] == sessionID`. |

## Request dispatch & TypeScript codegen

```go
func (s *Socket) HandleRequest(ctx *Ctx, req protocol.RequestPayload)
func (s *Socket) WriteTypeScript(w io.Writer, schema TypeScriptSchema) error

type TypeScriptSchema struct {
	Events     map[string]any
	EventTypes []EventDeclaration // since v0.3.0
	Aliases    map[string]any
	Enums      map[string][]string
}

type EventDeclaration interface{ Name() string } // since v0.3.0
```

`Events` maps an event name to a sample payload. `EventTypes` takes values whose type has `Name()` and a `Json()` method with a concrete return type, so the name and payload are declared once. A name may appear in only one of the two fields.

`HandleRequest` is exported so unit tests can exercise registered controllers and middleware directly without opening a network listener.
