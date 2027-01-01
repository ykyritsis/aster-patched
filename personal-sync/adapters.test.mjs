// SPDX-License-Identifier: GPL-3.0-or-later
import test from 'node:test';
import assert from 'node:assert/strict';
import { readProviderUnlocks } from './adapters.mjs';
const game = 'steam-1234';
test('Ascendara imports only earned API IDs and converts seconds', () => {
  const doc = { appid: 1234, achievements: [
    { achID: 'ACH_A', achieved: true, unlockTime: '1700000000' },
    { achID: 'ACH_B', achieved: false, unlockTime: '1700000000' },
    { message: 'Localised title', achieved: true },
  ] };
  assert.deepEqual(readProviderUnlocks({ provider: 'ascendara', game, document: doc }), [{ id: 'ach_a', unlockedAt: 1700000000000 }]);
});
test('Kryoto selects only the correct game key', () => {
  const doc = { '1234': { unlocks: [{ name: 'ACH_A', unlockedAt: 1700000000 }] }, '9999': { unlocks: [{ name: 'OTHER' }] } };
  assert.deepEqual(readProviderUnlocks({ provider: 'kryoto', game, document: doc }), [{ id: 'ach_a', unlockedAt: 1700000000000 }]);
});
test('Hydra exported records require a matching AppID and unlocked states', () => {
  const document = { appid: 1234, record: { unlockedAchievements: [{ name: 'A', unlockTime: 1700000000000 }], achievements: [{ name: 'B', unlocked: false }] } };
  assert.deepEqual(readProviderUnlocks({ provider: 'hydra-export', game, document }), [{ id: 'a', unlockedAt: 1700000000000 }]);
  assert.throws(() => readProviderUnlocks({ provider: 'hydra-export', game: 'steam-9999', document }), /does not match/);
});
test('Aster export rejects titles/provider-only IDs; uses explicit canonical IDs', () => {
  const document = { appid: 1234, achievements: [
    { providerId: '1234', name: 'Display', unlocked: true },
    { steamApiId: 'ACH_B', unlocked: true, unlockedAt: null },
    { steamApiId: 'ACH_C', unlocked: false },
  ] };
  assert.deepEqual(readProviderUnlocks({ provider: 'aster-export', game, document }), [{ id: 'ach_b', unlockedAt: null }]);
});
test('reject non-Steam and Spacewar identifiers; no title-based guessing', () => {
  for (const game of ['custom-game', 'steam-480']) {
    assert.throws(() => readProviderUnlocks({ provider: 'ascendara', game, document: {} }), /verified real Steam AppID/);
  }
});
