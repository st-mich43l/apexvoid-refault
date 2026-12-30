timeout 100 sh /work/release.sh /work > /tmp/release.log 2>&1 && grep -q '^Announced:' /tmp/release.log ||
  { echo "release.sh could not release what is in manifests/:"; tail -n 6 /tmp/release.log; exit 1; }
kubectl rollout status deployment/shop --timeout=40s > /dev/null 2>&1 ||
  { echo "Customers still get version 1: the release has not got through."; exit 1; }
# Old copies go on answering for a few seconds while they are removed.
for _ in $(seq 30); do
  kubectl get pods -l app=shop -o 'jsonpath={range .items[*]}{.spec.containers[0].image}{"\n"}{end}' | grep -qv 'shop:2$' || break
  sleep 1
done
sleep 2
for _ in $(seq 20); do
  page=$(wget -qO- -T 3 http://cluster:30080/ 2> /dev/null) || { echo "A customer got no answer."; exit 1; }
  case $page in *"version 2") ;; *) echo "A customer got: $page"; exit 1 ;; esac
done
