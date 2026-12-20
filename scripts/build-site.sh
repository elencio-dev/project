#!/usr/bin/env sh
# Gera dist/site com a landing estática (GitHub Pages).
# Uso: APP_URL=https://app.exemplo.pt scripts/build-site.sh   (APP_URL vazio = app ainda não publicada)
set -eu
url="${APP_URL:-}"
case "$url" in
  ""|https://*) ;;
  *) echo "APP_URL deve ser vazio ou começar por https://" >&2; exit 1 ;;
esac
case "$url" in
  *'"'*|*'\'*|*' '*|*'<'*|*'>'*) echo "APP_URL contém caracteres inválidos" >&2; exit 1 ;;
esac
out=dist/site
rm -rf "$out"
mkdir -p "$out"
cp site/index.html site/site.js "$out"/
cp internal/web/static/app.css internal/web/static/calc.js internal/web/static/favicon.svg internal/web/static/icons.svg "$out"/
cp -r internal/web/static/fonts "$out"/fonts
printf 'window.DEVIDO = { appUrl: "%s" };\n' "$url" > "$out/config.js"
touch "$out/.nojekyll"
echo "site gerado em $out (APP_URL='$url')"
