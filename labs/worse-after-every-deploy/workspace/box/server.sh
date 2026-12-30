# A server as it was this morning: its settings, the service running if it
# can, and SSH for deployments.
cp "/box/today/$(hostname).conf" /etc/timetable/timetable.conf
timetablectl start || true
mkdir -p /run/sshd
touch /tmp/ready
exec /usr/sbin/sshd -D -e
