# jwtb-site

The Jam with the Band song site (jwtb.yawfc.com) in Astro, with the same pages and layout as the Go version in `jwtb/`.
It renders on the server per request from wwfc's JSON API (`GET /api/songs`), cached for 30 seconds.

    npm install && npm run build
    API_URL=http://127.0.0.1:80 JWTB_ADMIN_USER=… JWTB_ADMIN_PASSWORD=… JWTB_API_SECRET=… HOST=127.0.0.1 PORT=4321 npm start

- `API_URL`: where wwfc serves `/api` (default `http://127.0.0.1:80`).
- `JWTB_ADMIN_USER` / `JWTB_ADMIN_PASSWORD`: sign-in for `/admin/` (blank turns it off, as in `config.xml`).
- `JWTB_API_SECRET`: wwfc's `apiSecret`, used by `/admin/remove` to call `/api/song/remove`.

To switch over, point Caddy's `/api/*` at wwfc and everything else at this server; `jwtb/` and its hook in `nas/main.go` can go once that is live.
