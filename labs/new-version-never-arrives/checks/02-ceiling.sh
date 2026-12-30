# Asks one copy of version 2 for its whole calendar, which it builds before it
# answers. That is far more than one copy may hold on this cluster.
kubectl rollout status deployment/shop --timeout=40s > /dev/null 2>&1 ||
  { echo "No copy of version 2 is serving yet."; exit 1; }
# A copy that is ready and not on its way out.
for _ in $(seq 20); do
  pod=$(kubectl get pods -l app=shop -o 'jsonpath={range .items[*]}{.metadata.name} {.spec.containers[0].image} {.status.containerStatuses[0].ready} {.metadata.deletionTimestamp}{"\n"}{end}' |
    awk '$2 ~ /shop:2$/ && $3 == "true" && $4 == "" { print $1; exit }')
  [ -n "$pod" ] && break
  sleep 1
done
[ -n "$pod" ] || { echo "No copy of version 2 is serving yet."; exit 1; }

limits=$(kubectl get pod "$pod" -o 'jsonpath={range .spec.containers[*]}{.resources.limits.memory}{"\n"}{end}')
for limit in ${limits:-none}; do
  case $limit in
    *Gi) mib=$((${limit%Gi} * 1024)) ;;
    *Mi) mib=${limit%Mi} ;;
    *M) mib=$((${limit%M} * 1000000 / 1048576)) ;;
    *) echo "A container of version 2 has no limit that the platform team's rule accepts."; exit 1 ;;
  esac
  [ "$mib" -le 256 ] || { echo "A container of version 2 may take more than the platform team allows."; exit 1; }
done

stops() { kubectl get pod "$pod" -o 'jsonpath={.status.containerStatuses[0].restartCount}'; }
before=$(stops)
kubectl get --request-timeout=40s --raw "/api/v1/namespaces/default/pods/$pod:8080/proxy/calendar.csv?limit=1" > /dev/null 2>&1
for _ in $(seq 20); do
  [ "$(stops)" -gt "$before" ] && break
  sleep 1
done
[ "$(stops)" -gt "$before" ] || { echo "One copy took far more than its share, and nothing stopped it."; exit 1; }
# Leave the shop as it was found.
kubectl rollout status deployment/shop --timeout=60s > /dev/null 2>&1 ||
  { echo "The copy that was stopped did not come back."; exit 1; }
