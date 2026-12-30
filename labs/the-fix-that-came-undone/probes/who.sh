for _ in $(seq 30); do
  by=$(kubectl -n argocd get application shop -o 'jsonpath={.status.operationState.operation.initiatedBy.automated}')
  [ "$by" = true ] && { echo "argo cd"; exit 0; }
  sleep 2
done
echo "no sync has been started by Argo CD yet" >&2
exit 1
