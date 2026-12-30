# This morning's deployment, and then a shell to work from.
echo "== Deploying, as every morning"
sh /work/deploy.sh || echo "== The deployment failed"
touch /tmp/ready
exec sleep infinity
