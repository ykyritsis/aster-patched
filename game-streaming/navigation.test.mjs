// SPDX-License-Identifier: GPL-3.0-or-later
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { stripTypeScriptTypes } from 'node:module';

// Exercise the exact TypeScript shipped by the follow-on patch, without a Windows checkout.
const patch = readFileSync(new URL('../patches/aster-streaming-after-1.4.0.patch', import.meta.url), 'utf8');
const section = patch.split('+++ b/src/streamingNavigation.ts\n')[1].split('\ndiff --git')[0];
const source = section.split('\n').filter(line => line.startsWith('+')).map(line => line.slice(1)).join('\n');
const { nextTile, gameIdentity, selectedIndex } = await import('data:text/javascript;base64,' +
  Buffer.from(stripTypeScriptTypes(source)).toString('base64'));

test('vertical movement follows the actual grid including incomplete rows', () => {
  for (let cols = 1; cols <= 12; cols++) {
    for (let n = 1; n <= 50; n++) {
      for (let i = 0; i < n; i++) {
        const next = nextTile(i,n,cols,'down');
        const last = Math.floor(i / cols) === Math.floor((n-1) / cols);
        assert.equal(next, last ? -1 : Math.min(n-1,i+cols));
        assert.equal(nextTile(i,n,cols,'up'), i < cols ? -1 : i-cols);
      }
    }
  }
});
test('empty grids and outer edges never select a different control', () => {
  for (const direction of ['up','down','left','right']) assert.equal(nextTile(0,0,4,direction),-1);
  assert.equal(nextTile(0,8,4,'left'),-1);
  assert.equal(nextTile(7,8,4,'right'),-1);
});
test('focus follows the same game when sorting changes', () => {
  const a = gameIdentity({uuid:'a',id:1,name:'A'});
  const b = gameIdentity({uuid:null,id:2,name:'B'});
  assert.equal(selectedIndex([a,b],b),1);
  assert.equal(selectedIndex([b,a],b),0);
  assert.equal(selectedIndex([a],b),0);
  assert.notEqual(b,gameIdentity({uuid:null,id:2,name:'Replacement'}));
});
