for _ in $(seq 30); do
  reason=$(kubectl get pods -l app=shop -o 'jsonpath={range .items[*]}{.spec.containers[0].image} {.status.containerStatuses[0].lastState.terminated.reason}{"\n"}{end}' |
    awk '$1 ~ /shop:2$/ && $2 != "" { print $2; exit }')
  [ -n "$reason" ] && { echo "$reason"; exit 0; }
  sleep 2
done
echo "no container of version 2 has stopped yet" >&2
exit 1
