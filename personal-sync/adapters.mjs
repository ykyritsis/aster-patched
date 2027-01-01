// SPDX-License-Identifier: GPL-3.0-or-later
// Read-only format adapters. Callers supply a verified Steam AppID and selected document.
function requireValue(condition, message) { if (!condition) throw new Error(message); }
function appId(game) {
  const m = /^steam-([1-9][0-9]{0,9})$/.exec(game);
  requireValue(m && m[1] !== '480', 'Provider adapter requires a verified real Steam AppID (not Spacewar)');
  return m[1];
}
function time(value) {
  if (value === null || value === undefined || value === '') return null;
  const t = typeof value === 'string' && /^\d+$/.test(value) ? Number(value) : value;
  if (!Number.isSafeInteger(t) || t <= 0) return null;
  // Local formats include Unix seconds, while the ledger uses milliseconds.
  const ms = t < 100000000000 ? t * 1000 : t;
  return ms <= 4102444800000 ? ms : null;
}
function exactId(value) { return typeof value === 'string' && value.trim() ? value.trim().toLowerCase() : null; }
const yes = v => v === true || v === 1 || v === '1' || v === 'true';
function rows(list, id, at, unlocked) {
  requireValue(Array.isArray(list), 'Expected a provider achievement array');
  return list.filter(x => x && unlocked(x)).flatMap(x => {
    const key = exactId(id(x));
    return key ? [{ id: key, unlockedAt: time(at(x)) }] : [];
  });
}

export function readProviderUnlocks({ provider, game, document }) {
  const id = appId(game);
  requireValue(document && typeof document === 'object', 'Expected a provider document');
  if (provider === 'ascendara') {
    const watcher = document.achievementWatcher ?? document;
    requireValue(String(watcher.appid) === id, 'Ascendara document AppID does not match');
    return rows(watcher.achievements, x => x.achID, x => x.unlockTime, x => yes(x.achieved));
  }
  if (provider === 'kryoto') {
    const entry = document[id];
    requireValue(entry && Array.isArray(entry.unlocks), 'No matching AppID in Kryoto local achievements.json');
    return rows(entry.unlocks, x => x.name, x => x.unlockedAt, () => true);
  }
  if (provider === 'hydra-export') {
    // Export envelope is a contract for Aster's existing LevelDB reader, not a Hydra file.
    requireValue(String(document.appid) === id, 'Hydra exported record AppID does not match');
    const r = document.record;
    requireValue(r && (Array.isArray(r.unlockedAchievements) || Array.isArray(r.achievements)), 'Invalid exported Hydra record');
    return [
      ...rows(r.unlockedAchievements ?? [], x => x.name, x => x.unlockTime, () => true),
      ...rows(r.achievements ?? [], x => x.name, x => x.unlockTime, x => yes(x.unlocked)),
    ];
  }
  if (provider === 'aster-export') {
    requireValue(String(document.appid) === id, 'Aster exported record AppID does not match');
    // Explicitly only canonical Steam API IDs, not arbitrary provider IDs or localised names.
    return rows(document.achievements, x => x.steamApiId, x => x.unlockedAt, x => x.unlocked === true);
  }
  throw new Error('Unknown provider: ' + provider);
}
