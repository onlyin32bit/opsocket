---
title: Context, Principal & Errors
description: Go API reference for opsocket.Ctx, Principal, Client, and structured client-safe opsocket.Error values.
order: 2
---

## `Ctx`

Every controller method receives `*opsocket.Ctx` as its first argument. `Ctx` binds directly to the calling `*Client` so retained references never leak into a recycled Fiber connection wrapper.

```go
func (c *Ctx) Context() context.Context
func (c *Ctx) ClientID() string
func (c *Ctx) Principal() Principal
func (c *Ctx) IsAuthenticated() bool
func (c *Ctx) RequireRole(role string) error
func (c *Ctx) Join(room string)
func (c *Ctx) Leave(room string)
func (c *Ctx) Event(event Event) EventPublication
func (c *Ctx) EmitToThisConn(event string, data interface{}) error
func (c *Ctx) Unmarshal(v any) error
func (c *Ctx) ReplyOK(requestID, requestType string, data interface{}) error
func (c *Ctx) ReplyError(requestID, requestType, code, message string) error
func (c *Ctx) ReplyOperationError(requestID, requestType string, err error) error
func (c *Ctx) Reply(requestID, requestType string, statusPayload *protocol.ResponseStatus, data interface{}) error
```

| Method | Description |
| --- | --- |
| `Context()` | Returns the connection's `context.Context` (canceled automatically when the client disconnects). Contains `ConnCtxKey` pointing to the underlying `*websocket.Conn`. |
| `ClientID()` | Returns the server-assigned UUID of the calling connection. |
| `Principal()` | Returns the authenticated `Principal` (or zero-value `Principal{}` if anonymous). |
| `IsAuthenticated()` | Shorthand for `c.Principal().Authenticated()`. |
| `RequireRole(role)` | Returns `nil` if `Principal.HasRole(role)` is true; otherwise returns `&opsocket.Error{Code: "FORBIDDEN", Message: "insufficient permissions"}`. |
| `Join(room)` / `Leave(room)` | Adds or removes the calling client from `room`. Empty room names are ignored. |
| `Event(event)` | Starts a fluent publication. Select recipients with `ToAll`, `ToSelf`, `ToID`, or `ToRoom`, then call `Publish`. See [Events & Rooms](/docs/core-concepts/events-and-rooms/) for examples. |
| `EmitToThisConn(event, data)` | Enqueues an `OperationEvent` frame targeted solely to the calling client. |
| `ReplyOK` / `ReplyError` / `ReplyOperationError` / `Reply` | Low-level reply helpers used by `HandleRequest` and available for custom dispatch or tests. |

## `Principal`

```go
type Principal struct {
	Subject   string            `json:"subject"`
	Roles     []string          `json:"roles,omitempty"`
	Claims    map[string]string `json:"claims,omitempty"`
	SessionID string            `json:"-"`
}

func (p Principal) Authenticated() bool
func (p Principal) HasRole(role string) bool
```

- `Authenticated()` returns `p.Subject != ""`.
- `SessionID` is tagged `json:"-"` so raw session tokens are never serialized to clients.
- Set `Claims["session_id"]` to an opaque session identifier if you plan to call `socket.DisconnectSession(sessionID)`.
- Every role in `Roles` automatically joins the client to `"role:" + role` on connect.

## `Client` & context key

```go
type ConnCtxKeyType string
const ConnCtxKey ConnCtxKeyType = "opsocket.connection"

type Client struct {
	ID        string
	IsAlive   bool
	Ctx       context.Context
	Cancel    context.CancelFunc
	Principal Principal
	View      string
}
```

## Structured `Error`

Only `*opsocket.Error` (matched via `errors.As`) is sent to the client with its code and message intact. All other Go errors are masked as `INTERNAL` / `"operation failed"`.

```go
var (
	ErrControllerNotFound = errors.New("controller not found")
	ErrBadRequest         = errors.New("bad request")
)

type Error struct {
	Code      string         `json:"code"`
	Message   string         `json:"message"`
	Details   map[string]any `json:"details,omitempty"`
	Retryable bool           `json:"retryable,omitempty"`
	Version   int64          `json:"version,omitempty"`
}

func (e *Error) Error() string
func NewError(code, message string) *Error
func WrapError(code, message string, err error) *Error
```

### Constructing client-safe errors

```go title="Returning structured errors from a handler"
// Simple code + message
if req.Amount < 1 || req.Amount > 100 {
	return state{}, opsocket.NewError("INVALID_AMOUNT", "amount must be between 1 and 100")
}

// Optimistic concurrency conflict with details and retryable hint
return state{}, &opsocket.Error{
	Code:      "CONFLICT",
	Message:   "version changed",
	Details:   map[string]any{"resource": "document"},
	Retryable: true,
	Version:   currentVersion,
}
```
