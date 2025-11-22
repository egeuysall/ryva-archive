import { defineConfig } from 'vitest/config';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],
  test: {
    environment: 'jsdom',
    setupFiles: ['./__tests__/setup.ts'],
    globals: true,
    css: true,
    include: [
      '__tests__/unit/**/*.{test,spec}.{ts,tsx}',
      '__tests__/integration/**/*.{test,spec}.{ts,tsx}',
    ],
    exclude: ['__tests__/e2e/**/*', 'node_modules/**', '.next/**'],
    coverage: {
      provider: 'v8',
      reporter: ['text', 'json', 'json-summary', 'html'],
      exclude: [
        'node_modules/',
        '__tests__/',
        '**/*.config.*',
        '**/*.d.ts',
        '.next/',
        'coverage/',
        'src/sanity/**',
        'src/app/**',
        'src/instrumentation*.ts',
        'src/components/**',
        'src/lib/animations.ts',
        'src/lib/config.ts',
        'src/lib/fonts.ts',
        'src/lib/providers.tsx',
        'src/lib/query-client.ts',
        'src/modules/blog/**',
        'src/modules/waitlist/types/**',
        'src/modules/waitlist/components/**',
        'src/modules/waitlist/index.ts',
      ],
      reportOnFailure: true,
      include: ['src/lib/utils.ts', 'src/modules/waitlist/hooks/**', 'src/stores/**'],
    },
  },
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
});
