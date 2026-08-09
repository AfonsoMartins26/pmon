#!/bin/sh
# Assembles the publishable page. Everything is inlined because the page is
# served under a policy that blocks external scripts.
#
#   sh site/build.sh   ->  site/index.html
set -e
cd "$(dirname "$0")"

{
  sed 's|<!--APP-->||' src/page.html
  printf '<script>\n'
  cat vendor/three.bundle.js
  printf '\n</script>\n<script>\n'
  cat src/app.js
  printf '</script>\n'
} > index.html

printf 'index.html %s bytes\n' "$(wc -c < index.html | tr -d ' ')"
