import { defineConfig } from 'astro/config';
import node from '@astrojs/node';

// Rendered per request so the song lists are always current. Caddy sends /api/* to wwfc and everything else here.
export default defineConfig({
  site: 'https://jwtb.yawfc.com',
  output: 'server',
  adapter: node({ mode: 'standalone' }),
  trailingSlash: 'ignore',
  security: { checkOrigin: false }, // the admin form carries its own HMAC token
});
