---
title: Build a Browser Client
description: Connect to the Hello example with the browser WebSocket API, match replies to calls, and handle events separately.
order: 1
---

Use the browser's built-in `WebSocket` to call `Hello.Say` and listen for `hello.greeted`. There are no JavaScript dependencies. This walkthrough runs the Hello example from the current checkout, which uses the standalone Go API added after `v0.1.0`.

## Start the example

From the repository root, run:

```sh
go run ./examples/hello
```

Open `http://127.0.0.1:8080` in two tabs. The root page returns 404 because this example only serves `/ws`. Open DevTools on that page anyway so the console runs on the same origin as the server.

## Add a small WebSocket client

Paste this helper into both consoles. `connectOpsocket` resolves after the protocol greeting (`o: 0`), not just the WebSocket `open` event. Replies (`o: 4`) settle only the call with the matching `requestId`; events (`o: 2`) go to a separate callback.

```js
function connectOpsocket(url, onEvent) {
  const socket = new WebSocket(url);
  const pending = new Map();
  let nextId = 0;
  let greeting;

  function call(requestType, requestData) {
    if (socket.readyState !== WebSocket.OPEN) {
      return Promise.reject(new Error('Socket is not open'));
    }
    const requestId = String(++nextId);
    return new Promise((resolve, reject) => {
      const timer = setTimeout(() => {
        pending.delete(requestId);
        reject(new Error(`${requestType} timed out`));
      }, 5000);
      pending.set(requestId, { resolve, reject, timer });
      try {
        socket.send(JSON.stringify({
          o: 3,
          d: { requestId, requestType, requestData },
        }));
      } catch (error) {
        clearTimeout(timer);
        pending.delete(requestId);
        reject(error);
      }
    });
  }

  return new Promise((resolve, reject) => {
    const greetingTimer = setTimeout(() => {
      reject(new Error('No opsocket greeting received'));
      socket.close();
    }, 5000);

    socket.addEventListener('close', ({ code }) => {
      clearTimeout(greetingTimer);
      const error = new Error(`Socket closed (${code})`);
      reject(error); // Has an effect only if still waiting for the greeting.
      for (const request of pending.values()) {
        clearTimeout(request.timer);
        request.reject(error);
      }
      pending.clear();
    });

    socket.addEventListener('message', ({ data }) => {
      const { o, d } = JSON.parse(data);
      if (o === 0 && !greeting) {
        clearTimeout(greetingTimer);
        if (d.protocol_version !== 1) {
          reject(new Error(`Unsupported protocol: ${d.protocol_version}`));
          socket.close();
          return;
        }
        greeting = d;
        resolve({ socket, greeting, call });
      } else if (o === 2) {
        onEvent(d.eventType, d.eventData);
      } else if (o === 4) {
        const request = pending.get(d.requestId);
        if (!request) return; // For example, the reply arrived after timeout.
        pending.delete(d.requestId);
        clearTimeout(request.timer);
        if (d.requestStatus.ok) {
          request.resolve(d.responseData);
        } else {
          const error = new Error(d.requestStatus.message);
          error.code = d.requestStatus.code;
          request.reject(error);
        }
      }
    });
  });
}
```

## Call an operation and watch the event

In both tabs, wait for the following command to print the greeting. Each tab has its own `client_id`. Hello allows anonymous connections, so `authenticated` is `false`.

```js
const client = await connectOpsocket(
  'ws://127.0.0.1:8080/ws',
  (type, data) => console.log('event', type, data),
);
console.log('connected', client.greeting);
```

From just one tab, run:

```js
console.log('reply', await client.call('Hello.Say', { name: 'Ada' }));
```

Both tabs log `hello.greeted` with `{ message: 'Hello, Ada!' }`. Only the caller logs the reply with that same payload. Hello publishes the event before returning from the handler, so the caller can see the event before its reply. Never use an event to settle a call.

Try `await client.call('Hello.Say', { name: '' })` to see an error with code `NAME_REQUIRED` and no `hello.greeted` event. Close either connection with `client.socket.close()`.

This helper assumes valid protocol JSON from the demo. It ignores application heartbeat messages (`o: 5`), and does not reconnect or retry. A timeout or close rejects the local promise; it does not cancel work on the server. See [Reconnect and Resync](/docs/guides/reconnect-and-resync/) for recovering after a disconnect, and [Envelopes & Opcodes](/docs/wire-protocol/envelopes-and-opcodes/) for the frame format.

[Generated TypeScript types](/docs/typescript/use-generated-types/) describe payload shapes at compile time. They do not open a socket, match replies, or validate incoming JSON at runtime.
