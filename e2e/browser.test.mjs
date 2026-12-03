import assert from 'node:assert/strict';
import { execFile, spawn } from 'node:child_process';
import { once } from 'node:events';
import { copyFile, mkdtemp, rm } from 'node:fs/promises';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { createInterface } from 'node:readline';
import { after, before, test } from 'node:test';
import { fileURLToPath } from 'node:url';
import { promisify } from 'node:util';
import { chromium } from 'playwright';

const cwd = fileURLToPath(new URL('.', import.meta.url));
const run = promisify(execFile);
let workdir, server, browser, origin;

async function serverURL(child) {
  const lines = createInterface({ input: child.stdout });
  const endpoint = Promise.withResolvers();
  const exited = (code, signal) => endpoint.reject(new Error(`fixture exited before listening: ${code ?? signal}`));
  const timer = setTimeout(() => endpoint.reject(new Error('fixture did not start')), 10_000);
  lines.once('line', endpoint.resolve);
  child.once('exit', exited);
  child.once('error', endpoint.reject);
  try {
    return new URL(await endpoint.promise).origin;
  } finally {
    clearTimeout(timer);
    lines.close();
    child.off('exit', exited);
    child.off('error', endpoint.reject);
  }
}

before(async () => {
  workdir = await mkdtemp(join(tmpdir(), 'opsocket-e2e-'));
  const fixture = join(workdir, process.platform === 'win32' ? 'fixture.exe' : 'fixture');
  const contract = join(workdir, 'contract.ts');
  const client = join(workdir, 'client.ts');
  await run('go', ['build', '-mod=readonly', '-buildvcs=false', '-o', fixture, './fixture'], { cwd, timeout: 60_000 });
  await run(fixture, ['generate', contract], { timeout: 10_000 });
  await copyFile(join(cwd, 'client.ts'), client);
  const tsc = join(cwd, 'node_modules', 'typescript', 'bin', 'tsc');
  try {
    await run(process.execPath, [tsc, '--strict', '--exactOptionalPropertyTypes', '--noEmitOnError',
      '--target', 'ES2024', '--module', 'ES2022', '--outDir', workdir, client], { timeout: 30_000 });
  } catch (error) {
    throw new Error(`Generated contract failed TypeScript compilation:\n${error.stdout ?? ''}${error.stderr ?? ''}`, { cause: error });
  }
  server = spawn(fixture, ['serve', workdir], { stdio: ['ignore', 'pipe', 'inherit'] });
  origin = await serverURL(server);
  browser = await chromium.launch();
});

after(async () => {
  try {
    await browser?.close();
  } finally {
    if (server?.pid && server.exitCode === null && server.signalCode === null) {
      const exited = once(server, 'exit');
      server.kill();
      await exited;
    }
    if (workdir) await rm(workdir, { recursive: true, force: true });
  }
});

async function newContext(t, session) {
  const context = await browser.newContext();
  t.after(() => context.close());
  if (session) await context.addCookies([{ name: 'fixture_session', value: session, url: origin, httpOnly: true }]);
  return context;
}

async function fixturePage(context) {
  const page = await context.newPage();
  await page.goto(origin);
  await page.waitForFunction(() => typeof window.openBoard === 'function');
  return page;
}

async function connect(page, view) {
  return page.evaluate(async (mode) => {
    window.board = await window.openBoard(mode);
    return window.board.greeting;
  }, view);
}

async function eventsAfterHeartbeat(page, event) {
  return page.evaluate(async (name) => {
    const beat = await window.board.heartbeat();
    return { beat, events: window.board.received(name) };
  }, event);
}

test('typed requests, room broadcasts, private byte payloads, and leave', { timeout: 20_000 }, async (t) => {
  const editor = await fixturePage(await newContext(t, 'editor-a'));
  const viewers = await newContext(t);
  const viewer = await fixturePage(viewers);
  const outsider = await fixturePage(viewers);
  const [greeting, viewerGreeting] = await Promise.all([connect(editor), connect(viewer), connect(outsider)]);
  assert.equal(greeting.protocol_version, 1);
  assert.equal(greeting.authenticated, true);
  assert.deepEqual(greeting.roles, ['editor']);
  assert.equal(viewerGreeting.authenticated, false);

  for (const page of [editor, viewer]) {
    assert.deepEqual(await page.evaluate(() => window.board.call('Board.Join', { room: 'main' })), { room: 'main', total: 0 });
  }
  assert.deepEqual(await outsider.evaluate(() => window.board.call('Board.Join', { room: 'other' })), { room: 'other', total: 0 });
  const first = { room: 'main', total: 3 };
  assert.deepEqual(await editor.evaluate(() => window.board.call('Board.Add', { room: 'main', amount: 3 })), first);
  for (const page of [editor, viewer]) {
    const { beat, events } = await eventsAfterHeartbeat(page, 'board.changed');
    assert.ok(beat?.client_time > 0 && beat.server_time > 0);
    assert.deepEqual(events, [first]);
  }
  assert.deepEqual((await eventsAfterHeartbeat(outsider, 'board.changed')).events, []);

  assert.equal(await editor.evaluate(() => window.board.call('Board.Private', { data: 'AAEC' })), undefined);
  assert.equal(await editor.evaluate(() => window.board.call('Board.Private', { data: null })), undefined);
  assert.deepEqual((await eventsAfterHeartbeat(editor, 'board.private')).events, [{ data: 'AAEC' }, { data: null }]);
  assert.deepEqual((await eventsAfterHeartbeat(viewer, 'board.private')).events, []);

  await viewer.evaluate(() => window.board.call('Board.Leave', { room: 'main' }));
  const second = await editor.evaluate(() => window.board.call('Board.Add', { room: 'main', amount: 2 }));
  assert.deepEqual(second, { room: 'main', total: 5 });
  assert.deepEqual((await eventsAfterHeartbeat(viewer, 'board.changed')).events, [first]);
  assert.deepEqual((await eventsAfterHeartbeat(editor, 'board.changed')).events, [first, second]);
});

test('handshake auth, public downgrade, and structured operation errors', { timeout: 20_000 }, async (t) => {
  const editor = await fixturePage(await newContext(t, 'editor-a'));
  const signedIn = await connect(editor);
  assert.equal(signedIn.authenticated, true);
  const failures = await editor.evaluate(async () => {
    async function capture(operation, data) {
      try {
        await window.board.raw(operation, data);
        return null;
      } catch (error) {
        return { code: error.code, message: error.message, details: error.details };
      }
    }
    return Promise.all([
      capture('Board.Add', { room: 'errors', amount: 0 }),
      capture('Board.Add', { room: 'errors', amount: 'invalid' }),
      capture('Board.Missing', {}),
    ]);
  });
  assert.deepEqual(failures[0], { code: 'INVALID_AMOUNT', message: 'amount must be positive', details: { field: 'amount' } });
  assert.equal(failures[1]?.code, 'BAD_REQUEST');
  assert.equal(failures[2]?.code, 'NOT_FOUND');
  assert.deepEqual(await editor.evaluate(() => window.board.call('Board.Join', { room: 'errors' })), { room: 'errors', total: 0 });

  const publicGreeting = await connect(editor, 'public');
  assert.equal(publicGreeting.authenticated, false);
  assert.equal(publicGreeting.view, 'public');
  assert.equal(publicGreeting.roles, undefined);
  assert.equal(await editor.evaluate(() => window.board.call('Board.Add', { room: 'errors', amount: 1 })
    .then(() => 'unexpected success', (error) => error.code)), 'FORBIDDEN');

  const invalidSession = await fixturePage(await newContext(t, 'invalid'));
  await assert.rejects(connect(invalidSession), /closed before greeting/);
  assert.equal((await connect(invalidSession, 'public')).authenticated, false);
});

test('disconnect before acknowledgement, reconnect, and resync without replay', { timeout: 20_000 }, async (t) => {
  const editor = await fixturePage(await newContext(t, 'editor-a'));
  const peer = await fixturePage(await newContext(t, 'editor-b'));
  const initial = await connect(editor);
  const peerGreeting = await connect(peer);
  assert.equal(initial.authenticated, true);
  assert.equal(peerGreeting.authenticated, true);
  await editor.evaluate(() => window.board.call('Board.Join', { room: 'reconnect' }));
  await peer.evaluate(() => window.board.call('Board.Join', { room: 'reconnect' }));

  const interrupted = await editor.evaluate(() => window.board.call('Board.AddThenDrop', { room: 'reconnect', amount: 4 })
    .then(() => 'unexpected success', (error) => error.message));
  assert.equal(interrupted, 'socket closed before reply');
  assert.ok(await editor.evaluate(() => window.board.closed));
  const afterDrop = { room: 'reconnect', total: 4 };
  assert.deepEqual((await eventsAfterHeartbeat(peer, 'board.changed')).events, [afterDrop]);

  const reconnected = await connect(editor);
  assert.notEqual(reconnected.client_id, initial.client_id);
  assert.deepEqual(await editor.evaluate(() => window.board.call('Board.Join', { room: 'reconnect' })), afterDrop);
  const updated = await editor.evaluate(() => window.board.call('Board.Add', { room: 'reconnect', amount: 1 }));
  assert.deepEqual(updated, { room: 'reconnect', total: 5 });
  assert.deepEqual((await eventsAfterHeartbeat(peer, 'board.changed')).events, [afterDrop, updated]);
  assert.deepEqual((await eventsAfterHeartbeat(editor, 'board.changed')).events, [updated]);
});
