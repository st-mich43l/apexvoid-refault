kubectl apply -f /work > /tmp/apply.log 2>&1 || { echo "Kubernetes refused your files:"; tail -n 5 /tmp/apply.log; exit 1; }
kubectl rollout status deployment/shop --timeout=40s > /dev/null 2>&1 ||
  { echo "The shop did not come up:"; kubectl get pods -l app=shop; exit 1; }
wget -qO- -T 5 http://cluster:30080/ | grep -qx open || { echo "The shop does not answer through its service."; exit 1; }
