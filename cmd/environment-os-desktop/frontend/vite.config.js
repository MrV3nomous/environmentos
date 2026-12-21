import { defineConfig } from 'vite';
import { fileURLToPath } from 'node:url';
import { resolve } from 'node:path';

const frontendDirectory = fileURLToPath(new URL('.', import.meta.url));

export default defineConfig({
  root: resolve(frontendDirectory, 'src'),
  server: {
    host: '127.0.0.1',
    port: 34115,
    strictPort: true,
  },
  build: {
    outDir: resolve(frontendDirectory, 'dist'),
    emptyOutDir: true,
    sourcemap: false,
  },
});