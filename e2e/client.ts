import type { OpsocketEvents, OpsocketOperations } from './contract.js';

type Operation = keyof OpsocketOperations;
type EventName = keyof OpsocketEvents;
type Status = { ok: boolean; code?: string; message?: string; details?: unknown };
type Greeting = { protocol_version: number; client_id: string; authenticated: boolean; view?: string; roles?: string[] };
type Heartbeat = { client_time: number; server_time: number };

interface BoardClient {
  greeting: Greeting;
  closed: Promise<number>;
  raw(operation: string, data: unknown): Promise<unknown>;
  call<K extends Operation>(operation: K, data: OpsocketOperations[K]['request']): Promise<OpsocketOperations[K]['response']>;
  received<K extends EventName>(event: K): OpsocketEvents[K][];
  heartbeat(): Promise<Heartbeat | null>;
}

function openBoard(view?: 'public'): Promise<BoardClient> {
  const url = new URL('/ws', location.href);
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:';
  if (view) url.searchParams.set('view', view);
  const ws = new WebSocket(url);
  const calls = new Map<string, { resolve: (value: unknown) => void; reject: (error: Error) => void }>();
  const beats = new Map<number, (value: Heartbeat | null) => void>();
  const events = new Map<EventName, unknown[]>();
  let nextId = 0;
  let greeted = false;

  const disconnected = Promise.withResolvers<number>();
  const connected = Promise.withResolvers<BoardClient>();
  ws.addEventListener('close', ({ code }) => {
    for (const pending of calls.values()) pending.reject(new Error('socket closed before reply'));
    calls.clear();
    for (const finish of beats.values()) finish(null);
    beats.clear();
    if (!greeted) connected.reject(new Error('socket closed before greeting'));
    disconnected.resolve(code);
  }, { once: true });

  function raw(operation: string, data: unknown) {
    if (ws.readyState !== WebSocket.OPEN) return Promise.reject(new Error('socket not open'));
    const id = String(++nextId);
    const pending = Promise.withResolvers<unknown>();
    calls.set(id, pending);
    ws.send(JSON.stringify({ o: 3, d: { requestId: id, requestType: operation, requestData: data } }));
    return pending.promise;
  }

  function heartbeat() {
    if (ws.readyState !== WebSocket.OPEN) return Promise.resolve(null);
    const id = ++nextId;
    const pending = Promise.withResolvers<Heartbeat | null>();
    beats.set(id, pending.resolve);
    ws.send(JSON.stringify({ o: 5, d: { client_time: id } }));
    return pending.promise;
  }
  ws.addEventListener('message', ({ data }) => {
    const { o, d } = JSON.parse(data);
    switch (o) {
      case 0:
        greeted = true;
        connected.resolve({
          greeting: d,
          closed: disconnected.promise,
          raw,
          call: <K extends Operation>(operation: K, input: OpsocketOperations[K]['request']) =>
            raw(operation, input) as Promise<OpsocketOperations[K]['response']>,
          received: <K extends EventName>(event: K) => (events.get(event) ?? []) as OpsocketEvents[K][],
          heartbeat,
        });
        break;
      case 2: {
        const history = events.get(d.eventType) ?? [];
        history.push(d.eventData);
        events.set(d.eventType, history);
        break;
      }
      case 4: {
        const pending = calls.get(d.requestId);
        if (!pending) break;
        calls.delete(d.requestId);
        const status: Status = d.requestStatus;
        if (status.ok) pending.resolve(d.responseData);
        else pending.reject(Object.assign(new Error(status.message), { code: status.code, details: status.details }));
        break;
      }
      case 5:
        beats.get(d.client_time)?.(d);
        beats.delete(d.client_time);
        break;
    }
  });
  return connected.promise;
}

// Compile-only interactions make the generated contract check useful even
// where a JS test invokes the browser API dynamically.
async function checkGeneratedTypes(client: BoardClient) {
  const state = await client.call('Board.Add', { room: 'typed', amount: 1 });
  const total: number = state.total;
  const data: string | null | undefined = client.received('board.private')[0]?.data;
  // @ts-expect-error numeric arrays are not the JSON representation of []byte
  void client.call('Board.Private', { data: [0, 1, 2] });
  // @ts-expect-error an operation name not registered in Go is not callable
  void client.call('Board.Missing', {});
  // @ts-expect-error an unknown event isn't in the generated contract
  client.received('board.missing');
  return { total, data };
}

Object.assign(window, { openBoard });
