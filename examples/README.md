# Examples

Run the commands from the module root. The examples listen on loopback and keep their state in memory.

## Hello

Run `go run ./examples/hello` and follow the [quick start](../README.md#quick-start). One request returns a greeting to its caller and broadcasts an event to every connected client.

## Rooms

Run `go run ./examples/rooms`. Open `http://127.0.0.1:8081` in two tabs. Paste these helpers in each browser console:

```js
function connect() {
  const ws = new WebSocket('ws://' + location.host + '/ws');
  ws.addEventListener('message', ({ data }) => console.log(JSON.parse(data)));
  return ws;
}
let socket = connect();
let requestId = 0;
function call(requestType, requestData) {
  socket.send(JSON.stringify({
    o: 3,
    d: { requestId: String(++requestId), requestType, requestData },
  }));
}
```

Wait for the greeting frame (`o: 0`). In both tabs, call `call('Chat.Join', { room: 'general' })`. After the replies arrive, run these commands from one tab:

```js
call('Chat.Send', { room: 'general', text: 'Hello, room!' });
call('Chat.Send', { room: 'random', text: 'Nobody subscribed here yet' });
call('Chat.Send', { room: 'general', text: ' ' });
```

Both tabs receive a `chat.message` event for `general`. The `random` message does not reach either tab because neither has subscribed to that room. The last request returns `INVALID_MESSAGE`. Try `call('Chat.Leave', { room: 'general' })` in one tab, then send another message from the other tab to see that only the subscribed tab receives it.

These rooms are public: any connected client can publish to either room. Membership controls delivery, not permission to send.

## Scoreboard

Run `go run ./examples/board`. Open `http://127.0.0.1:8082` in a regular and a private browser window so they have separate cookies. In the regular window's console, create an editor session:

```js
await fetch('/demo/session/editor', { method: 'PUT' });
```

In the private window, do the same with `/demo/session/viewer`. Paste the [Rooms console helpers](#rooms) into both windows after creating their sessions. Once each receives a greeting, subscribe in both:

```js
call('Board.Subscribe', {});
```

The reply contains the current total. After both replies arrive, run `call('Board.Increment', { amount: 5 })` as the editor. Both windows receive `board.updated`. A viewer trying the same operation gets `FORBIDDEN`.

To resync, call `socket.close()` in the viewer window. After the editor makes another change, run `socket = connect()` in the viewer and subscribe again after the greeting. The reply contains the new total without replaying any operations. To revoke the viewer's session and close its live socket, run:

```js
await fetch('/demo/session', { method: 'DELETE' });
```

Generate operation and event types from the same registration without starting a server:

```sh
go run ./examples/board -generate > opsocket.gen.ts
```

The generated interfaces include the `Board.Subscribe` and `Board.Increment` request/reply types and the `board.updated` event payload. The cookie endpoint lets callers pick a role for this local demo; replace it with real authentication before using the pattern in an app.
