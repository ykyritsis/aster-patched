// SPDX-License-Identifier: GPL-3.0-or-later
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { stripTypeScriptTypes } from 'node:module';
import { runInNewContext } from 'node:vm';

const patch = readFileSync(new URL('../patches/aster-streaming-after-1.4.0.patch', import.meta.url), 'utf8');
function additions(path) {
  return patch.split('+++ b/' + path + '\n')[1].split('\ndiff --git')[0]
    .split('\n').filter(line => line.startsWith('+')).map(line => line.slice(1)).join('\n');
}
const menu = additions('src/components/QuickMenu.tsx');
const code = menu.slice(menu.indexOf('  const disconnect ='), menu.indexOf('    ...(!endId && resumeGame'));
const api = additions('src/gameStreamingApi.ts').split('\n').find(line => line.startsWith('export const endStream'));
function fixture(request) {
  const log = [];
  const context = {
    invoke: (cmd, args) => { log.push([cmd, args.token]); return request(); },
    panelActive: { current: true }, pendingEnd: { current: false }, stream: { ending: false },
    setEndingStream: v => log.push(['ending', v]), setStream: () => {},
    leave: (action, restore, main) => { log.push(['leave',restore,main]); action(); },
    useStore: { setState: s => log.push(['view',s.view]) },
    toast: (e, kind) => log.push([kind,e]), errorText: String,
  };
  const disconnect = runInNewContext(stripTypeScriptTypes(api.replace('export ', '') + '\n' + code + '\ndisconnect'),context);
  return { log, context, disconnect };
}
test('End stream waits for confirmation from native code and suppresses repeated requests', async () => {
  let finish;
  const {log,disconnect} = fixture(() => new Promise(resolve => {finish=resolve;}));
  const pending = disconnect('42');
  await disconnect('42');
  assert.deepEqual(log,[['ending',true],['game_streaming_end','42']]);
  finish();
  await pending;
  assert.deepEqual(log.slice(2),[['leave',false,true],['view','gameStreaming'],['ending',false]]);
});
test('unconfirmed disconnect leaves the panel available and shows a warning', async () => {
  const {log,disconnect} = fixture(async () => {throw 'Client still open';});
  await disconnect('7');
  assert.deepEqual(log.slice(2),[['warn','Client still open'],['ending',false]]);
});
test('an already dismissed panel cannot take focus after a late reply', async () => {
  const {log,context,disconnect} = fixture(async () => {});
  const pending = disconnect('8');
  context.panelActive.current = false;
  await pending;
  assert.equal(log.some(([kind]) => kind === 'leave'),false);
});
test('a client already ending cannot be sent another request', async () => {
  const {log,context,disconnect} = fixture(async () => {});
  context.stream.ending = true;
  await disconnect('9');
  assert.deepEqual(log,[]);
});
