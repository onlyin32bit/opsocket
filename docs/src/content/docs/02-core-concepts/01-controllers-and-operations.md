---
title: Controllers & Operations
description: How controller registration validates Go methods, decodes payloads strictly, runs middleware, recovers panics, and handles reply encoding failures.
order: 1
---

An `opsocket` controller is any Go struct pointer whose exported methods handle named WebSocket requests under `<Namespace>.<Method>`.

## Registering controllers

Call `RegisterRequestController(namespace, ctrl)` before attaching the socket to Fiber or generating TypeScript:

```go title="Registering a controller"
socket := opsocket.NewSocket()
if err := socket.RegisterRequestController("Board", &scoreboard{socket: socket}); err != nil {
	log.Fatal(err)
}
```

### Method signature rules

Registration inspects every exported method on `ctrl` and **validates all methods atomically**—if any method fails validation or collides with an existing operation name, none of the controller's methods are published.

| Rule | Requirement |
| --- | --- |
| Receiver | Must be a non-nil pointer (`reflect.Pointer` and `!IsNil()`). |
| Parameters | Exactly 2 parameters after the receiver: `(*opsocket.Ctx, Request)`. Use `_ struct{}` when an operation takes no payload. |
| Return values | Either `error` or `(Response, error)`. The final return type must implement `error`. |
| Naming | Operation name is `namespace + "." + m.Name` (for example `"Board.Increment"`). Duplicate names return an error. |

```go title="Both valid controller signatures"
// With response payload
func (b *scoreboard) Increment(ctx *opsocket.Ctx, req incrementRequest) (state, error) {
	// ...
}

// Without response payload (void in generated TypeScript)
func (*chat) Join(ctx *opsocket.Ctx, req roomRequest) error {
	// ...
}
```

## Strict request decoding

When an `OperationRequest` (`o: 3`) arrives:

1. If `req.Type` is not registered, `opsocket` immediately replies with `NOT_FOUND` (`"controller not found"`).
2. A fresh zero value of `Request` is allocated.
3. If `req.Data` is non-empty, it is decoded with `json.NewDecoder` and **`DisallowUnknownFields()`** enabled. Any syntax error, type mismatch, or unexpected JSON field returns a `BAD_REQUEST` error without invoking your handler.
4. If `req.Data` is omitted or empty, your handler receives the zero value of `Request`.

## Middleware

Add cross-cutting behavior (logging, audit hooks, rate limits, per-request session checks) with `socket.Use(...)`:

```go title="Middleware signature and registration"
type OperationHandler func(*opsocket.Ctx, json.RawMessage) (any, error)
type Middleware func(operation string, next OperationHandler) OperationHandler

socket.Use(func(operation string, next opsocket.OperationHandler) opsocket.OperationHandler {
	return func(ctx *opsocket.Ctx, raw json.RawMessage) (any, error) {
		if !ctx.IsAuthenticated() && operation != "Health.Ping" {
			return nil, opsocket.NewError("UNAUTHORIZED", "sign in required")
		}
		return next(ctx, raw)
	}
})
```

Middleware wraps execution in registration order: the first registered middleware runs outermost and invokes the next layer, down to request decoding and controller dispatch.

## Panic recovery & error hygiene

- **Recovered panics:** Every controller invocation is wrapped in `defer recover()`. A panic is logged via `slog.ErrorContext` and converted into a safe client reply with `code: "INTERNAL"` and `message: "operation failed"`.
- **Safe vs. internal errors:** Only errors matching `*opsocket.Error` (via `errors.As`) have their `Code`, `Message`, `Details`, `Retryable`, and `Version` serialized to the client. Any plain Go `error` (such as a SQL or I/O error) is masked as `INTERNAL` / `"operation failed"` so internal implementation details never leak over the wire.
- **Reply encoding failures:** If a handler returns a value that `json.Marshal` cannot serialize (such as `math.NaN()` or a `chan`), `opsocket` logs the error and sends a structured `INTERNAL` error reply instead of dropping the response and leaving the client hanging.

> [!WARNING]
> An `INTERNAL` reply caused by response encoding failure does **not** roll back side effects the handler already committed before returning. Keep response DTOs plain and JSON-safe.
