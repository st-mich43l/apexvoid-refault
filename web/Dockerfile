# Build from the repository root: docker build -f web/Dockerfile .
FROM node:22-alpine AS build
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY labs /src/labs
COPY interviews /src/interviews
COPY drills /src/drills
COPY internal/drill/model/rules.json /src/internal/drill/model/rules.json
COPY web ./
RUN npm run build

FROM nginxinc/nginx-unprivileged:stable-alpine
# The base image can lag behind security fixes. It also pins nginx, so a plain
# upgrade keeps the old release: drop the unused modules, then move nginx to a
# patched release from nginx.org, whose signing key the base image already trusts.
USER root
RUN apk upgrade --no-cache \
  && apk del --no-cache nginx-module-geoip nginx-module-image-filter nginx-module-njs nginx-module-xslt \
  && apk add --no-cache --repositories-file /dev/null \
       --repository "https://nginx.org/packages/alpine/v$(cut -d. -f1,2 /etc/alpine-release)/main" \
       'nginx>=1.30.9' \
  && rm -f /etc/nginx/nginx.conf.apk-new /etc/nginx/conf.d/default.conf.apk-new \
  && nginx -v
USER 101
ARG VERSION
ARG REVISION
ARG CREATED
LABEL org.opencontainers.image.title="Refault" \
  org.opencontainers.image.source="https://github.com/st-mich43l/apexvoid-refault" \
  org.opencontainers.image.version="$VERSION" \
  org.opencontainers.image.revision="$REVISION" \
  org.opencontainers.image.created="$CREATED"
COPY web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/web/dist /usr/share/nginx/html
