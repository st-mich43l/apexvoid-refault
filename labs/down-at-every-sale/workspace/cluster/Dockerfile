# A Kubernetes node that carries every image it will ever run. Only this build
# needs the internet.
FROM golang:1.27.5-alpine3.25 AS images
RUN go install github.com/google/go-containerregistry/cmd/crane@v0.22.1
WORKDIR /src
COPY app/main.go .
RUN go mod init shop && CGO_ENABLED=0 go build -p 2 -o /out/shop . \
 && tar -C /out -cf /tmp/shop.tar shop \
 && mkdir /images \
 && platform="linux/$(go env GOARCH)" \
 && for image in rancher/mirrored-pause:3.10.2 rancher/mirrored-coredns-coredns:1.15.0; do \
      name=${image%:*}; \
      crane pull --platform "$platform" "docker.io/$image" "/images/${name##*/}.tar" || exit 1; \
    done \
 # The app sits on the tiny pause image, which already says what it runs on.
 && crane append --platform "$platform" --base docker.io/rancher/mirrored-pause:3.10.2 \
      -f /tmp/shop.tar -t refault.local/shop:1 -o /images/shop.tar

FROM rancher/k3s:v1.37.4-k3s1
COPY --from=images /images /opt/refault/images
# The visitors and the checks use the same program from outside the cluster.
COPY --from=images /out/shop /usr/local/bin/shop
COPY warehouse.yaml /opt/refault/warehouse.yaml
COPY --chmod=755 node.sh /opt/refault/node.sh
ENTRYPOINT ["/opt/refault/node.sh"]
