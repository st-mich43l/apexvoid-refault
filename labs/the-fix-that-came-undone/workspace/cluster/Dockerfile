# A Kubernetes node that carries every image it will ever run, Argo CD included.
# Only this build needs the internet.
FROM golang:1.27.5-alpine3.25 AS images
RUN go install github.com/google/go-containerregistry/cmd/crane@v0.22.1
RUN apk add --no-cache --root /rootfs --initdb --repositories-file /etc/apk/repositories \
      --keys-dir /etc/apk/keys alpine-baselayout busybox musl git git-daemon
COPY publish-in-git.sh /rootfs/publish
RUN chmod 755 /rootfs/publish
WORKDIR /src
COPY app/main.go .
ADD --checksum=sha256:4ef58c3726ada9932de025ac6891cf473e2aefacfbf4d70b63a44f287947094f https://raw.githubusercontent.com/argoproj/argo-cd/v3.6.7/manifests/core-install.yaml /src/core-install.yaml
RUN go mod init shop && CGO_ENABLED=0 go build -p 2 -o /out/shop . \
 && tar -C /out -cf /tmp/shop.tar shop \
 && tar -C /rootfs -cf /tmp/git.tar . \
 && mkdir /images \
 && platform="linux/$(go env GOARCH)" \
 && for image in docker.io/rancher/mirrored-pause:3.10.2 docker.io/rancher/mirrored-coredns-coredns:1.15.0 \
      quay.io/argoproj/argocd:v3.6.7 docker.io/library/redis:8.10.1-alpine; do \
      name=${image##*/}; \
      crane pull --platform "$platform" "$image" "/images/${name%:*}.tar" || exit 1; \
    done \
 # The shop and the Git server sit on the tiny pause image, which already says
 # what it runs on.
 && for name in shop git; do \
      crane append --platform "$platform" --base docker.io/rancher/mirrored-pause:3.10.2 \
        -f "/tmp/$name.tar" -t "refault.local/$name:1" -o "/images/$name.tar" || exit 1; \
    done \
 # Argo CD asks for its images to be fetched every time. There is nowhere to
 # fetch them from here. Redis comes from Docker Hub above, because the
 # registry Argo CD names limits how much an unknown visitor may fetch.
 && sed -e 's/imagePullPolicy: Always/imagePullPolicy: Never/' \
      -e 's#public.ecr.aws/docker/library/redis#docker.io/library/redis#' core-install.yaml > argocd.yaml \
 && grep -q 'docker.io/library/redis:8.10.1-alpine' argocd.yaml

FROM rancher/k3s:v1.37.4-k3s1
COPY --from=images /images /opt/refault/images
COPY --from=images /src/argocd.yaml /opt/refault/argocd.yaml
# The visitors use the same program from outside the cluster.
COPY --from=images /out/shop /usr/local/bin/shop
COPY argocd-settings.yaml support.yaml /opt/refault/
COPY --chmod=755 start-shop.sh /opt/refault/start-shop.sh
COPY --chmod=755 node.sh /opt/refault/node.sh
ENTRYPOINT ["/opt/refault/node.sh"]
