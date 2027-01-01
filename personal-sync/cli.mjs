// SPDX-License-Identifier: GPL-3.0-or-later
import { readFile } from 'node:fs/promises';
import path from 'node:path';
import { backup, restore, status, importUnlocks, exportUnlocks } from './engine.mjs';
import { readProviderUnlocks } from './adapters.mjs';

const usage = `Aster Personal Sync proof of concept (Node 24)
  node personal-sync/cli.mjs status CLOUD GAME
  node personal-sync/cli.mjs backup CLOUD GAME SAVE_DIR DEVICE [PARENT_ID]
  node personal-sync/cli.mjs restore CLOUD GAME SNAPSHOT_ID NEW_DIR
  node personal-sync/cli.mjs achievements-import CLOUD GAME DEVICE UNLOCKS_JSON
  node personal-sync/cli.mjs achievements-provider CLOUD GAME DEVICE PROVIDER JSON_FILE
  node personal-sync/cli.mjs achievements-export CLOUD GAME
All paths may be relative. Close the game before backups. Restore only to a new directory.
GAME example: steam-1091500. DEVICE example: desktop or rog-ally.
The cloud folder is a locally mounted/synchronised folder, not a provider URL.
`;
const [cmd, folder, game, ...args] = process.argv.slice(2);
if (!cmd || cmd === '--help' || cmd === '-h') {
  console.log(usage);
} else {
  try {
    if (!folder || !game) throw new Error(usage);
    const base = { cloud: path.resolve(folder), game };
    let output;
    switch (cmd) {
      case 'status':
        if (args.length) throw new Error(usage);
        output = await status(base); break;
      case 'backup':
        if (args.length < 2 || args.length > 3) throw new Error(usage);
        output = await backup({ ...base, source: path.resolve(args[0]), device: args[1], parent: args[2] ?? null }); break;
      case 'restore':
        if (args.length !== 2) throw new Error(usage);
        output = await restore({ ...base, id: args[0], destination: path.resolve(args[1]) }); break;
      case 'achievements-import':
        if (args.length !== 2) throw new Error(usage);
        output = await importUnlocks({ ...base, device: args[0], unlocks: JSON.parse(await readFile(args[1], 'utf8')) }); break;
      case 'achievements-provider':
        if (args.length !== 3) throw new Error(usage);
        output = await importUnlocks({ ...base, device: args[0], unlocks: readProviderUnlocks({
          provider: args[1], game, document: JSON.parse(await readFile(args[2], 'utf8')),
        }) }); break;
      case 'achievements-export':
        if (args.length) throw new Error(usage);
        output = await exportUnlocks(base); break;
      default: throw new Error(usage);
    }
    console.log(JSON.stringify(output, null, 2));
  } catch (error) {
    console.error(JSON.stringify({ error: error.message, code: error.code || 'ERROR' }));
    process.exitCode = ['CONFLICT', 'PENDING'].includes(error.code) ? 2 : 1;
  }
}
