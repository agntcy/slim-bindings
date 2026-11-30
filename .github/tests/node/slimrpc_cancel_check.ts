// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

/**
 * Cancellation checks for the generated slimrpc TypeScript stubs.
 *
 * slimrpc_e2e.sh copies this file into the slimrpc example directory (so the
 * relative imports below resolve) and runs it against the example server.
 *
 * Each case must finish within CASE_TIMEOUT_MS. Before the stubs cancelled the
 * calls a caller abandons, the bidi cases hung: the stub kept waiting for its
 * send task, or for a server that was still waiting for requests.
 */

import * as slimBindings from '../../../generated/index.js';
import { createAndConnectApp, splitId, DEFAULT_SERVER_ENDPOINT, DEFAULT_SHARED_SECRET } from './common.js';
import { create } from '@bufbuild/protobuf';
import { ExampleRequestSchema, type ExampleRequest } from './types/example_pb.js';
import { TestClient } from './types/example_slimrpc.js';

const CASE_TIMEOUT_MS = 10_000;
// Longer than CASE_TIMEOUT_MS, so a hung call is caught here rather than
// ended by its own deadline.
const RPC_TIMEOUT_MS = 30_000;
const SOURCE_ERROR = 'request source failed';

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

function request(i: number): ExampleRequest {
  return create(ExampleRequestSchema, { exampleString: `Request ${i}`, exampleInteger: BigInt(i) });
}

async function* endlessRequests(): AsyncGenerator<ExampleRequest> {
  for (let i = 0; ; i++) {
    yield request(i);
    await sleep(20);
  }
}

async function* oneRequestThenFail(): AsyncGenerator<ExampleRequest> {
  yield request(0);
  await sleep(200);
  throw new Error(SOURCE_ERROR);
}

const failures: string[] = [];

async function check(name: string, body: () => Promise<void>): Promise<void> {
  let timer: NodeJS.Timeout | undefined;
  const timeout = new Promise<never>((_, reject) => {
    timer = setTimeout(() => reject(new Error(`no result after ${CASE_TIMEOUT_MS} ms: the call hung`)), CASE_TIMEOUT_MS);
  });
  try {
    await Promise.race([body(), timeout]);
    console.log(`✅ ${name}`);
  } catch (e) {
    console.log(`❌ ${name}: ${(e as Error).message}`);
    failures.push(name);
  } finally {
    clearTimeout(timer);
  }
}

async function expectSourceError(call: () => Promise<unknown>): Promise<void> {
  try {
    await call();
  } catch (e) {
    if ((e as Error).message === SOURCE_ERROR) return;
    throw new Error(`expected "${SOURCE_ERROR}", got: ${String(e)}`);
  }
  throw new Error(`expected "${SOURCE_ERROR}", got no error`);
}

async function main(): Promise<void> {
  const args = process.argv.slice(2);
  const serverFlag = args.indexOf('--server');
  const server = serverFlag >= 0 ? args[serverFlag + 1] : DEFAULT_SERVER_ENDPOINT;

  const { app, connId } = await createAndConnectApp('agntcy/grpc/cancel-check', server, DEFAULT_SHARED_SECRET);
  const channel = slimBindings.Channel.newWithConnection(app, splitId('agntcy/grpc/server'), connId);
  const client = new TestClient(channel);

  await check('unary-stream: leaving the loop early returns', async () => {
    for await (const _ of client.ExampleUnaryStream(request(0), RPC_TIMEOUT_MS)) break;
  });

  await check('stream-stream: leaving the loop early with an endless request source returns', async () => {
    let received = 0;
    for await (const _ of client.ExampleStreamStream(endlessRequests(), RPC_TIMEOUT_MS)) {
      if (++received === 2) break;
    }
  });

  await check('stream-stream: a failing request source raises its error', () =>
    expectSourceError(async () => {
      for await (const _ of client.ExampleStreamStream(oneRequestThenFail(), RPC_TIMEOUT_MS)) {
        // Drain until the call fails.
      }
    }),
  );

  await check('stream-unary: a failing request source raises its error', () =>
    expectSourceError(() => client.ExampleStreamUnary(oneRequestThenFail(), RPC_TIMEOUT_MS)),
  );

  await check('unary-unary: still works after the cancelled calls', async () => {
    const reply = await client.ExampleUnaryUnary(request(0), RPC_TIMEOUT_MS);
    if (reply.exampleString !== 'Hello, World!') throw new Error(`unexpected reply: "${reply.exampleString}"`);
  });

  if (failures.length > 0) {
    console.log(`${failures.length} cancellation check(s) failed`);
    process.exit(1);
  }
  console.log('SLIM_RPC_CANCEL_CHECK_DONE');
  process.exit(0);
}

main().catch((e) => {
  console.error('Fatal error:', e);
  process.exit(1);
});
