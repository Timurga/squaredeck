import { defineConfig } from 'vitest/config';
import { svelte } from '@sveltejs/vite-plugin-svelte';

export default defineConfig(({ mode }) => ({
  plugins: [svelte()],
  build: { outDir: 'dist', emptyOutDir: true },
  // Tests run Svelte's client runtime, so $state and $derived behave as in the app.
  resolve: mode === 'test' ? { conditions: ['browser'] } : undefined,
  test: { include: ['src/**/*.test.ts'] },
}));
