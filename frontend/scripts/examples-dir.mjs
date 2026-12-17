import { execFileSync } from 'node:child_process';
import { existsSync, readFileSync } from 'node:fs';
import { join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const frontend = fileURLToPath(new URL('../', import.meta.url));
const repository = 'https://github.com/chinmay-sawant/ownframe-examples';

// The examples live in their own repository. The website reads their
// readmes and starter sources at build time and compiles the WebAssembly
// demos from them.
//
// Resolution order:
//   1. OWNFRAME_EXAMPLES_DIR, an existing checkout (CI sets this).
//   2. ../../ownframe-examples next to this repository, if present.
//   3. frontend/.examples, cloned from GitHub at the ref in examples-ref.txt.
export function examplesDir() {
  const fromEnv = process.env.OWNFRAME_EXAMPLES_DIR;
  if (fromEnv) {
    if (!existsSync(join(fromEnv, 'maintenance.json'))) {
      throw new Error(`OWNFRAME_EXAMPLES_DIR ${fromEnv} is not an ownframe-examples checkout`);
    }
    return resolve(fromEnv);
  }
  const sibling = resolve(frontend, '../../ownframe-examples');
  if (existsSync(join(sibling, 'maintenance.json'))) return sibling;
  const cache = join(frontend, '.examples');
  if (!existsSync(join(cache, 'maintenance.json'))) {
    const ref = readFileSync(join(frontend, 'examples-ref.txt'), 'utf8').trim();
    execFileSync('git', ['clone', '--depth', '1', '--branch', ref, repository, cache], { stdio: 'inherit' });
  }
  return cache;
}
