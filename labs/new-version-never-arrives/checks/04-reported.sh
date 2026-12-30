# Releases a version that does not exist, without release.sh, and watches what
# the cluster says and what customers get.
kubectl apply -f /work > /dev/null 2>&1
kubectl rollout status deployment/shop --timeout=40s > /dev/null 2>&1 ||
  { echo "Customers do not get version 2 yet."; exit 1; }
# Old copies go on answering for a few seconds while they are removed.
for _ in $(seq 30); do
  kubectl get pods -l app=shop -o 'jsonpath={range .items[*]}{.spec.containers[0].image}{"\n"}{end}' | grep -qv 'shop:2$' || break
  sleep 1
done
sleep 2
rm -rf /tmp/stuck && mkdir /tmp/stuck && cp /work/*.yaml /tmp/stuck/
sed -i -E 's#(refault\.local/shop):[A-Za-z0-9._-]+#\1:9#' /tmp/stuck/*.yaml
trap 'kubectl apply -f /work > /dev/null 2>&1; kubectl rollout status deployment/shop --timeout=40s > /dev/null 2>&1' EXIT
kubectl apply -f /tmp/stuck > /dev/null 2>&1 || { echo "The cluster refused the manifests."; exit 1; }

started=$(date +%s)
while [ $(($(date +%s) - started)) -lt 60 ]; do
  page=$(wget -qO- -T 3 http://cluster:30080/ 2> /dev/null)
  case $page in
    *"version 2") ;;
    *) echo "While the release was stuck, a customer got: ${page:-no answer}"; exit 1 ;;
  esac
  reason=$(kubectl get deployment shop -o 'jsonpath={.status.conditions[?(@.type=="Progressing")].reason}')
  [ "$reason" = ProgressDeadlineExceeded ] && exit 0
  sleep 1
done
echo "After a minute the cluster still did not report that the release was stuck."
exit 1
