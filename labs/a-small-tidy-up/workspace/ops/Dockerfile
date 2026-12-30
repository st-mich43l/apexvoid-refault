# OpenTofu, PostgreSQL's tools and the provider. Only this build needs the
# internet.
FROM ghcr.io/opentofu/opentofu:1.13.14-minimal AS tofu

FROM postgres:17-alpine
RUN apk add --no-cache jq
COPY --from=tofu /usr/local/bin/tofu /usr/local/bin/tofu
COPY ops/today/main.tf /opt/today/main.tf
RUN tofu -chdir=/opt/today providers mirror /opt/mirror \
 && printf 'provider_installation {\n  filesystem_mirror {\n    path = "/opt/mirror"\n  }\n}\n' > /etc/tofurc
ENV TF_CLI_CONFIG_FILE=/etc/tofurc TF_IN_AUTOMATION=1
COPY ops/start.sh ops/rehearse.sh ops/records.sql /opt/
