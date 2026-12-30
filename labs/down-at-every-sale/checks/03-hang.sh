# One copy hangs, on a day when the warehouse is slow.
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
rehearse 3000
pod=$(restarts | awk 'NR == 1 { print $1 }')
kubectl get --request-timeout=5s --raw "/api/v1/namespaces/default/pods/$pod:8080/proxy/debug/hang" > /dev/null 2>&1 ||
  { echo "The copy to test could not be reached."; exit 1; }
started=$(date +%s)
sleep 10
front=$($visit visit -pages front -people 4 -for 6s -patience 3s) || { echo "Ten seconds after a copy hung, the front page: $front"; exit 1; }
while :; do
  count=$(restarts | awk -v p="$pod" '$1 == p { print $2 }')
  ready=$(kubectl get pod "$pod" -o 'jsonpath={.status.containerStatuses[0].ready}')
  [ "${count:-0}" -ge 1 ] && [ "$ready" = true ] && break
  [ $(($(date +%s) - started)) -lt 60 ] || { echo "After a minute the copy that hung was not back."; exit 1; }
  sleep 1
done
others=$(restarts | awk -v p="$pod" '$1 != p { n += $2 } END { print n + 0 }')
[ "$others" -eq 0 ] || { echo "Copies that were working were stopped too."; exit 1; }
