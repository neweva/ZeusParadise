#!/bin/sh
set -e

mkdir -p /usr/share/nginx/html/data
if [ ! -f /usr/share/nginx/html/data/items.json ]; then
  cp /opt/zeus-defaults/items.json /usr/share/nginx/html/data/items.json
fi

exec nginx -g "daemon off;"
