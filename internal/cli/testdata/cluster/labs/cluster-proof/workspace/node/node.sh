#!/bin/sh
# Starts k3s without letting it change the settings of the computer underneath.
set -eu

# Kubernetes sets a few kernel settings that the whole computer shares. Give it
# private files that already hold the values it wants, so it writes nothing.
mkdir -p /run/refault-sysctl
for pair in vm/overcommit_memory=1 vm/panic_on_oom=0 kernel/panic=10 kernel/panic_on_oops=1 \
            kernel/keys/root_maxkeys=1000000 kernel/keys/root_maxbytes=25000000; do
  file=/run/refault-sysctl/$(echo "${pair%=*}" | tr / .)
  echo "${pair#*=}" > "$file"
  mount --bind "$file" "/proc/sys/${pair%=*}"
done

# The lab's network has no way out, and k3s wants a default route to start.
ip route show default | grep -q . || ip route add default dev eth0

# The node manages the memory and CPU limits of its own pods. This changes only
# the part of the cgroup tree that belongs to this container.
echo "DIAG kernel=$(uname -r)"; grep -E "cgroup| /sys " /proc/mounts | sed "s/^/DIAG mount /"; sed "s/^/DIAG self /" /proc/self/cgroup
mount -o remount,rw /sys/fs/cgroup

# Load the images that came with this one.
mkdir -p /var/lib/rancher/k3s/agent
rm -rf /var/lib/rancher/k3s/agent/images
ln -s /opt/refault/images /var/lib/rancher/k3s/agent/images

exec /bin/k3s "$@"
