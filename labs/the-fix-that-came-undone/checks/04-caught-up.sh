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
sells || { echo "The shop cannot take payments yet."; exit 1; }
policy=$(app '{.spec.syncPolicy}')
restore() {
  [ -n "$policy" ] && kubectl -n argocd patch application shop --type json -p "[{\"op\":\"add\",\"path\":\"/spec/syncPolicy\",\"value\":$policy}]" > /dev/null 2>&1
  FOLDER=/work/gitops sh /work/publish.sh "Checked" > /dev/null 2>&1
  kubectl -n argocd annotate application shop argocd.argoproj.io/refresh=hard --overwrite > /dev/null 2>&1
}
trap restore EXIT
sh /work/emergency.sh start > /tmp/start.log 2>&1 || { echo "emergency.sh start failed:"; tail -n 4 /tmp/start.log; exit 1; }
kubectl scale deployment shop --replicas=3 > /dev/null
if sh /work/emergency.sh end > /tmp/end.log 2>&1; then
  echo "emergency.sh end succeeded while the cluster held a change that the repository does not."
  exit 1
fi
[ "$(kubectl get deployment shop -o 'jsonpath={.spec.replicas}')" = 3 ] || { echo "emergency.sh end refused, but threw the change away."; exit 1; }
rm -rf /tmp/later && cp -R /work/gitops /tmp/later
sed -i -E 's/^( *replicas:) *[0-9]+/\1 3/' /tmp/later/*.yaml
FOLDER=/tmp/later sh /work/publish.sh "Three copies" > /dev/null || { echo "The change could not be committed."; exit 1; }
sh /work/emergency.sh end > /tmp/end.log 2>&1 || { echo "emergency.sh end still failed after the repository had the change:"; tail -n 6 /tmp/end.log; exit 1; }
