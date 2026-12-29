FROM nginx:1.27-alpine

COPY nginx.conf /etc/nginx/conf.d/default.conf
COPY public/index.html /usr/share/nginx/html/index.html
COPY data/items.json /opt/zeus-defaults/items.json
COPY data/items.json /usr/share/nginx/html/data/items.json
COPY docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

EXPOSE 3001

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD pgrep -x nginx >/dev/null || exit 1

ENTRYPOINT ["/docker-entrypoint.sh"]
