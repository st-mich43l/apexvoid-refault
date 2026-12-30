# A record drop: the warehouse slows down and visitors keep coming.
visit=/usr/local/bin/shop
rehearse() { kubectl get --raw "/api/v1/namespaces/default/services/warehouse:8080/proxy/rehearse?ms=$1" > /dev/null 2>&1; }
restarts() { kubectl get pods -l app=shop -o 'jsonpath={range .items[*]}{.metadata.name} {.status.containerStatuses[0].restartCount}{"\n"}{end}'; }
total() { restarts | awk '{ n += $2 } END { print n + 0 }'; }
trap 'rehearse 0' EXIT
# Start from new copies, so that nothing is left over from before.
rehearse 0
kubectl apply -f /work > /tmp/apply.log 2>&1 || { echo "Kubernetes refused your files:"; tail -n 5 /tmp/apply.log; exit 1; }
kubectl rollout restart deployment/shop > /dev/null
kubectl rollout status deployment/shop --timeout=60s > /dev/null 2>&1 || { echo "The shop did not come up."; exit 1; }
copies=$(kubectl get deployment shop -o 'jsonpath={.spec.replicas}')
for _ in $(seq 30); do [ "$(restarts | grep -c .)" -eq "$copies" ] && break; sleep 1; done
before=$(total)
rehearse 3000
records=$($visit visit -people 12 -for 30s) || { echo "Record pages during a drop: $records"; exit 1; }
front=$($visit visit -pages front -people 4 -for 5s -patience 3s) || { echo "The front page during a drop: $front"; exit 1; }
[ "$(total)" -eq "$before" ] || { echo "Copies of the shop were stopped while they were working."; exit 1; }
