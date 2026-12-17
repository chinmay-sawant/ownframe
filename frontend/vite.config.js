import { defineConfig } from 'vite';
import { examplesDir } from './scripts/examples-dir.mjs';

const examples = examplesDir();

export default defineConfig({
  base: '/ownframe/',
  // The example sources and readmes live in the ownframe-examples repository.
  resolve: { alias: { '@examples': examples } },
  // The docs and starters read files outside the frontend folder.
  server: { fs: { allow: ['..', examples] } },
});
