app() { kubectl -n argocd get application shop -o "jsonpath=$1" 2> /dev/null; }
sells() {
  for _ in $(seq 5); do
    wget -qO- -T 5 --post-data=ticket http://cluster:30080/buy 2> /dev/null | grep -q sold || return 1
  done
}
# merged FOLDER: what is in the folder becomes the state of the repository, and
# Argo CD is given two minutes to bring the cluster to it.
merged() {
  kubectl apply -f /work/app.yaml > /tmp/apply.log 2>&1 || { echo "Kubernetes refused app.yaml:"; tail -n 3 /tmp/apply.log; exit 1; }
  commit=$(FOLDER=$1 sh /work/publish.sh "Checked") || { echo "gitops/ could not be committed."; exit 1; }
  for try in $(seq 60); do
    [ $((try % 10)) -eq 1 ] && kubectl -n argocd annotate application shop argocd.argoproj.io/refresh=hard --overwrite > /dev/null
    [ "$(app '{.status.sync.status} {.status.health.status} {.status.sync.revision}')" = "Synced Healthy $commit" ] && return 0
    sleep 2
  done
  echo "The cluster did not come to what the repository says."
  exit 1
}
replicas() { kubectl get deployment shop -o 'jsonpath={.spec.replicas}' 2> /dev/null; }
# A change by hand: one copy more than now.
add_copy() { kubectl scale deployment shop --replicas=$(($1 + 1)) > /dev/null; }
# put_back N: true once there are N copies again.
put_back() {
  for _ in $(seq 45); do
    [ "$(replicas)" = "$1" ] && return 0
    sleep 1
  done
  return 1
}
merged /work/gitops
# Take the shop away. Only what the repository holds can bring it back.
kubectl delete deployment shop --wait=true > /dev/null
for _ in $(seq 60); do kubectl get deployment shop > /dev/null 2>&1 && break; sleep 2; done
kubectl rollout status deployment/shop --timeout=60s > /dev/null 2>&1 || { echo "The shop did not come back from the repository."; exit 1; }
sleep 3
sells || { echo "Rebuilt from the repository alone, the shop cannot take payments."; exit 1; }
