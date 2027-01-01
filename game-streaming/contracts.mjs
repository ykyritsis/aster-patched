// SPDX-License-Identifier: GPL-3.0-or-later
// Preparation-only protocol contracts; no process, filesystem, registry or network access.
const MAX_OUTPUT = 4 * 1024 * 1024;
const MAX_RECORDS = 10000;
const knownHostStates = new Set(['on', 'playing', 'away', 'unpaired']);
const providerErrors = new Set(['no_such_host','unpaired','no_identity','away','cannot_wake','not_running','other_game','other_device','no_stream','several_streams','locked','busy','no_channel','no_config','failed']);
const issue = (code, message = code) => Object.assign(new Error(message), { code });
const requireValue = (ok, code = 'invalid_output') => { if (!ok) throw issue(code); };
const text = (v, max = 1024) => typeof v === 'string' && v.length > 0 && v.length <= max && !/[\x00-\x1f\x7f]/.test(v);
const optionalText = v => v == null || v === '' ? null : (text(v) ? v : null);
const validId = v => Number.isSafeInteger(v) && v > 0;
const stableId = v => text(v, 256) && !v.startsWith('-') && v.trim() === v;
const bool = v => typeof v === 'boolean';
const fold = v => v.toLowerCase();
const distinct = (xs, key) => new Set(xs.map(key)).size === xs.length;

function checkedOutput(stdout) {
  requireValue(typeof stdout === 'string' && Buffer.byteLength(stdout) <= MAX_OUTPUT, 'output_limit');
  return stdout.replace(/^\uFEFF/, '');
}

export function nightjarEnvelope(stdout, exitCode) {
  if (exitCode === 64) throw issue('unsupported_interface');
  let row;
  try { row = JSON.parse(checkedOutput(stdout)); } catch (error) {
    if (error.code) throw error;
    throw issue('invalid_output');
  }
  requireValue(row && typeof row === 'object' && !Array.isArray(row) && bool(row.ok));
  requireValue(row.interface === 1, 'unsupported_interface');
  if (!row.ok) {
    // Never persist provider error message; it may contain private LAN/host data.
    if (exitCode !== 1) throw issue('invalid_output');
    throw issue(providerErrors.has(row.error?.code) ? row.error.code : 'provider_error');
  }
  requireValue(exitCode === 0, 'provider_error');
  return row;
}

export function nightjarHosts(stdout, exitCode = 0) {
  const row = nightjarEnvelope(stdout, exitCode);
  requireValue(Array.isArray(row.hosts) && row.hosts.length <= MAX_RECORDS);
  const hosts = row.hosts.map(h => {
    requireValue(h && stableId(h.id) && text(h.name) && text(h.state, 80));
    const state = knownHostStates.has(h.state) ? h.state : 'unknown';
    let running = null;
    if (h.running != null) {
      requireValue(validId(h.running.id));
      running = { id: h.running.id, uuid: optionalText(h.running.uuid), name: optionalText(h.running.name) };
    }
    return { client: 'nightjar', id: h.id, name: h.name, state, canWake: h.can_wake === true, running };
  });
  requireValue(distinct(hosts, h => h.id), 'duplicate_host_id');
  return hosts;
}

export function nightjarGames(stdout, expectedHostId, exitCode = 0) {
  const row = nightjarEnvelope(stdout, exitCode);
  requireValue(stableId(expectedHostId) && row.host === expectedHostId, 'host_mismatch');
  requireValue(bool(row.live) && Array.isArray(row.games) && row.games.length <= MAX_RECORDS);
  const games = row.games.map(g => {
    requireValue(g && validId(g.id) && text(g.name));
    const uuid = g.uuid === '' || g.uuid == null ? null : g.uuid;
    requireValue(uuid === null || stableId(uuid));
    return { client: 'nightjar', hostId: expectedHostId, remoteId: g.id, uuid, name: g.name,
      hidden: g.hidden === true, running: row.live && g.running === true,
      canQuit: row.live && g.running === true && g.can_quit === true,
      coverCandidate: optionalText(g.cover), live: row.live };
  });
  requireValue(distinct(games, gameKey), 'duplicate_game_id');
  return { live: row.live, games };
}

// v6.2.0 writes a simple quoted line, but does NOT escape literal quote characters.
// Fail closed on any malformed record instead of guessing fields or pruning cached games.
// Do not accept the third-party-provided image path/URL as a trusted file or network URL.
const MOON_HEADER = 'Name, ID, HDR Support, App Collection Game, Hidden, Direct Launch, Boxart URL';
const moonRow = /^"([^"\r\n]*)",([0-9]+),(true|false),(true|false),(true|false),(true|false),"([^"\r\n]*)"$/;
export function moonlightGames(stdout, hostId, exitCode = 0) {
  requireValue(exitCode === 0, 'provider_error');
  requireValue(stableId(hostId), 'invalid_host_id');
  const lines = checkedOutput(stdout).split(/\r?\n/);
  if (lines.at(-1) === '') lines.pop();
  requireValue(lines.shift() === MOON_HEADER && lines.length <= MAX_RECORDS, 'unsupported_csv');
  const games = lines.map(line => {
    const m = moonRow.exec(line);
    requireValue(m && text(m[1]) && validId(Number(m[2])), 'invalid_csv_row');
    return { client: 'moonlight', hostId, remoteId: Number(m[2]), uuid: null, name: m[1],
      hdr: m[3] === 'true', collection: m[4] === 'true', hidden: m[5] === 'true',
      directLaunch: m[6] === 'true', coverCandidate: optionalText(m[7]),
      live: true, running: false, canQuit: false };
  });
  requireValue(distinct(games, gameKey), 'duplicate_game_id');
  return { live: true, games };
}

export function gameKey(g) {
  // Provider and host remain part of key. Never merge by display name/IP.
  return JSON.stringify([g.client, g.hostId, g.uuid ? ['uuid', g.uuid] : ['id', g.remoteId]]);
}

function token(v) { requireValue(stableId(v) || (text(v) && !v.startsWith('-') && v.trim() === v), 'unsafe_cli_argument'); return v; }
export function launchArgs(host, game, peers) {
  requireValue(game && host && game.client === host.client && game.hostId === host.id, 'host_mismatch');
  requireValue(game.live === true && game.hidden !== true && ['on', 'playing', 'reachable'].includes(host.state), 'stale_or_unavailable');
  // Aster never closes another game's session on its own. Moonlight has no reliable
  // active-game query in its CLI, so its native confirmation is left intact.
  if (host.client === 'nightjar') {
    if (host.state === 'playing') {
      requireValue(host.running && (game.uuid && host.running.uuid ? host.running.uuid === game.uuid : host.running.id === game.remoteId), 'other_game_running');
    }
    if (!game.uuid) requireUniqueName(game, peers);
    return ['--host', token(host.id), '--app', token(game.uuid || game.name), '--quit-on-exit', '--no-quit-after'];
  }
  if (host.client === 'moonlight') {
    // v6.2.0 startstream matches by case-insensitive name, NOT numeric ID.
    requireUniqueName(game, peers);
    return ['stream', token(host.id), token(game.name), '--no-quit-after'];
  }
  throw issue('unsupported_client');
}
function requireUniqueName(game, peers) {
  requireValue(Array.isArray(peers), 'needs_live_library');
  const found = peers.filter(g => g.client === game.client && g.hostId === game.hostId && fold(g.name) === fold(game.name));
  requireValue(found.length === 1 && gameKey(found[0]) === gameKey(game), 'ambiguous_game_name');
}

export function updateLibrary(previous, result) {
  // Do not interpret lost connection, protocol error or malformed data as deletion.
  if (!result || result.status !== 'ok' || result.list?.live !== true) {
    const cached = previous.length ? previous : (result?.status === 'ok' && result.list?.live === false ? result.list.games : []);
    return { stale: true, games: cached.map(g => ({ ...g, live: false, running: false, canQuit: false })) };
  }
  return { stale: false, games: result.list.games };
}
