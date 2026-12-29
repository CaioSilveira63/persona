import { svelte } from '@sveltejs/vite-plugin-svelte';
import { readdirSync, readFileSync, unlinkSync, writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { gzipSync } from 'node:zlib';
import { defineConfig } from 'vite';

const outDir = '../internal/webui/dist';

// The server embeds text files already compressed and sends them as they are.
const compress = {
  name: 'compress',
  apply: 'build',
  closeBundle() {
    for (const name of readdirSync(outDir, { recursive: true })) {
      if (!/\.(html|js|css|svg|webmanifest)$/.test(name)) continue;
      const file = join(outDir, name);
      writeFileSync(file + '.gz', gzipSync(readFileSync(file), { level: 9 }));
      unlinkSync(file);
    }
  },
};

export default defineConfig({
  plugins: [svelte(), compress],
  build: {
    outDir,
    emptyOutDir: true,
    assetsInlineLimit: 0,
  },
  server: { proxy: { '/api': 'http://localhost:8080' } },
});
