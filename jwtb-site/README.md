# jwtb-site

The page templates of the Jam with the Band song site (jwtb.yawfc.com), written in Astro. They build into `../jwtb/web`,
which the Go package `jwtb` embeds: the Astro pages are Go `html/template` files (the `{{…}}` actions come from the
`Go` component), and wwfc fills in the songs per request. The built files are committed, so the Go build needs no Node.

    npm install && npm run build    # after changing anything here; commit jwtb/web too

Pages are in `src/pages/t`, the shared document in `src/layouts/Base.astro`, and `public/` holds the CSS, JS and images.
