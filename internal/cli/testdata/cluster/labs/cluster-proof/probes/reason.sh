for _ in $(seq 30); do
  reason=$(kubectl get pods -l app=shop -o 'jsonpath={.items[0].status.containerStatuses[0].lastState.terminated.reason}' 2>/dev/null)
  [ -n "$reason" ] && { echo "$reason"; exit 0; }
  sleep 2
done
echo "no container has stopped yet" >&2
exit 1
