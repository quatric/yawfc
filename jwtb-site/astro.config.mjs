import { defineConfig } from 'astro/config';

// The pages are Go html/template files. They build into ../jwtb/web, which wwfc embeds; the Go side fills in the songs.
export default defineConfig({
  outDir: '../jwtb/web',
  build: { format: 'file', assetsPrefix: undefined },
  compressHTML: false,
});
