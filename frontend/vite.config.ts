import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import { fileURLToPath, URL } from 'node:url';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: [
      {
        find: /^@douyinfe\/semi-icons$/,
        replacement: fileURLToPath(new URL('./src/semiIconsShim.ts', import.meta.url)),
      },
      {
        find: /^date-fns\/locale$/,
        replacement: fileURLToPath(new URL('./src/dateFnsLocaleShim.ts', import.meta.url)),
      },
    ],
  },
  server: {
    port: 5173,
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
});
