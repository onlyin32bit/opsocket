# opsocket

`opsocket` is an Apache-2.0 Go library for typed WebSocket RPC and live events. Call named Go operations and broadcast updates over the same connection. Generate TypeScript request, reply, and event types from the server's Go types.

opsocket requires Go 1.25 or newer. Start a standalone server with `New`, `Register`, and `Listen`, or attach to an existing Fiber v2 app. Room membership lives in one server process. The TypeScript generator emits types, not a client runtime; the browser code in [`e2e/`](e2e/) is a test fixture.

Install the tagged module with `go get github.com/onlyin32bit/opsocket@latest`. See the [Go package reference](https://pkg.go.dev/github.com/onlyin32bit/opsocket) and [runnable examples](examples/README.md).

## Quick start

From a checkout, start the [hello example](examples/hello/main.go):

```sh
go run ./examples/hello
```

Open `http://127.0.0.1:8080` in two browser tabs to get the right origin for the WebSocket. The example only serves `/ws`, so the root page returns 404. Paste this into the console in both tabs:

```js
const socket = new WebSocket('ws://127.0.0.1:8080/ws');
socket.addEventListener('message', ({ data }) => console.log(JSON.parse(data)));
```

Once the greeting frame arrives, send a request from one tab:

```js
socket.send(JSON.stringify({
  o: 3,
  d: { requestId: '1', requestType: 'Hello.Say', requestData: { name: 'Ada' } },
}));
```

Both tabs receive the `hello.greeted` event (`o: 2`). The calling tab also receives a response (`o: 4`) with `requestId: '1'` and the message `Hello, Ada!`.

Inside a handler, select recipients and publish from its context:

```go
err := ctx.Event(opsocket.NewEvent("notice", opsocket.Map{"text": "saved"})).
	ToSelf().ToRoom("editors").Publish()
```

Targets combine without duplicate deliveries. `ToID` takes a connection ID; use `ToAll` to broadcast, including to the caller. You can pass a struct instead of a map, or use `opsocket.TypedEvent(e)` if your event's `Json` method returns a concrete payload type.

## Examples

Start each example from the module root:

| Example | Run | What it shows |
| --- | --- | --- |
| [Hello](examples/hello/main.go) | `go run ./examples/hello` | One Go operation, a reply, and a broadcast. |
| [Rooms](examples/README.md#rooms) | `go run ./examples/rooms` | Join and leave public chat rooms, broadcast to one room, and return structured errors. |
| [Scoreboard](examples/README.md#scoreboard) | `go run ./examples/board` | Cookie authentication, viewer and editor roles, reconnect snapshots, session revocation, and TypeScript generation. |

## Generate TypeScript

The same example registers the same Go handlers in generation mode. No server needs to be running:

```sh
go run ./examples/hello -generate > opsocket.gen.ts
```

```ts
import type { OpsocketEvents, OpsocketOperations } from './opsocket.gen';

type SayRequest = OpsocketOperations['Hello.Say']['request'];
type SayResponse = OpsocketOperations['Hello.Say']['response'];
type Greeted = OpsocketEvents['hello.greeted'];
```

In your own app, register a pointer to a controller with methods of the form `Method(*opsocket.Ctx, Request) (Response, error)` or `Method(*opsocket.Ctx, Request) error`. The namespace and method form the operation name. Pass the event payload types to `WriteTypeScript` via `TypeScriptSchema.Events`. Since v0.3.0, `TypeScriptSchema.EventTypes` can take event types that declare their own name.

The standalone hello example opts into anonymous connections. For a restricted standalone endpoint, set `Config.Authenticate` and leave `AllowAnonymous` false. `Listen` refuses to start unless you choose one of those two options. Check operation permissions in the handlers. See the [wire protocol](PROTOCOL.md) for frame shapes, delivery and reconnect behavior, and what the TypeScript generator supports.

## Test locally

Install [Task](https://taskfile.dev/), Go 1.25+, and Node.js 22+ with npm. Run:

```sh
task test
```

This installs the pinned browser test dependencies and Chromium, runs the Go race tests and vet, then regenerates the TypeScript contract, compiles it in strict mode, and runs the Chromium tests. Use `task test:go` or `task test:e2e` to run just one suite. On a supported Linux distribution without Chromium's system libraries, run `PLAYWRIGHT_WITH_DEPS=true task test` to install them as part of setup.

## Release status

The latest release is `v0.3.0`. Standalone startup and fluent event publishing arrived in `v0.2.0`, and `v0.1.0` has neither. See the [tags](https://github.com/onlyin32bit/opsocket/tags) for published module versions, the [changelog](CHANGELOG.md) for changes, and the [security policy](SECURITY.md) for private reporting.

## License

[Apache License 2.0](LICENSE), matching the original standalone `opsocket` project.
