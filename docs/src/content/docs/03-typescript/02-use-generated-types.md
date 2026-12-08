---
title: Use Generated Types
description: Check WebSocket request payloads and narrow incoming data with the TypeScript contract generated from your Go server.
order: 2
---

Generate types from the server you intend to run. Use them to check the shape of the messages you send and handle. A browser still needs a WebSocket connection and runtime checks for incoming JSON.

## Generate the hello contract

From the opsocket checkout, run:

```sh title="Generate the hello contract"
go run ./examples/hello -generate > opsocket.gen.ts
```

Copy the file into your frontend source directory or change the output path to point there. Regenerate it after changing a controller request or reply type, or after changing an event payload in `TypeScriptSchema.Events`.

## Check a request before sending it

Put this in a TypeScript file next to `opsocket.gen.ts`:

```ts title="Use the generated operation map"
import type { OpsocketOperations } from './opsocket.gen';

type Operation = keyof OpsocketOperations;

function requestFrame<K extends Operation>(
  requestId: string,
  requestType: K,
  requestData: OpsocketOperations[K]['request'],
) {
  return { o: 3, d: { requestId, requestType, requestData } } as const;
}

const frame = requestFrame('hello-1', 'Hello.Say', { name: 'Ada' });
```

Passing `{ name: 42 }` for `Hello.Say` is a TypeScript error. The helper builds a frame but does not send it. Use a fresh `requestId` for each pending call, send `JSON.stringify(frame)` on an open socket, and match the reply by `requestId`. The [browser client guide](/docs/guides/browser-client/) shows how to manage those pending calls.

## Check data you receive

A type import does not validate a response. First check that a frame is a reply with the expected ID, and check `requestStatus.ok`. Check the response data before treating it as the declared type:

```ts title="Narrow the reply payload"
type SayReply = OpsocketOperations['Hello.Say']['response'];

function isSayReply(value: unknown): value is SayReply {
  return typeof value === 'object' && value !== null &&
    'message' in value && typeof value.message === 'string';
}
```

For events, select the payload type by name, for example `OpsocketEvents['hello.greeted']`. On the wire, check `eventType` before interpreting `eventData`. Events are independent of replies and can arrive first.

## Keep the contract in sync

Run generation before your frontend type check and treat type errors as contract changes to resolve. Verify the actual wire payload when using custom JSON encoding, `[]byte`, nullable collections, or optional fields. See [Contract Generation](/docs/typescript/contract-generation/) for the generator's type mappings and limits.
