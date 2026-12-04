# yawfc.com

The YAWFC website, built with Astro. The compatibility table comes from `src/data/games.js`: games YAWFC serves
itself (the table in the repository README) and games routed to other revivals (`<gameRoutes>` in the live `config.xml`).

    npm install
    npm run build      # writes dist/
    npm run preview

Fonts are not committed (FOT-Rodin NTLG Pro is licensed). Make the subsets from your own copy:

    for w in B DB; do pyftsubset ~/Library/Fonts.old/FOT-RodinNTLGPro-$w.otf \
      --unicodes="U+0020-007E,U+00A0-00FF,U+2013,U+2014,U+2018,U+2019,U+201C,U+201D,U+2026,U+2022" \
      --flavor=woff2 --layout-features='kern,liga,palt,pwid' --output-file=public/fonts/rodin-$w.woff2; done
    pyftsubset ~/Library/Fonts.old/FOT-RodinNTLGPro-EB.otf --text=YAWFC --flavor=woff2 \
      --layout-features='kern,palt' --output-file=public/fonts/rodin-EB.woff2

Deploy: copy `dist/` to `/var/www/yawfc` on the web server; Caddy serves it at yawfc.com behind basic auth.
