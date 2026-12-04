import { SITE_URL } from '../lib/songs.js';
export const GET = () => new Response(`User-agent: *\nAllow: /\nDisallow: /act/\nDisallow: /admin/\n\nSitemap: ${SITE_URL}/sitemap.xml\n`, { headers: { 'Content-Type': 'text/plain; charset=utf-8' } });
