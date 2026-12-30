# The emergency route, for the next time something cannot wait for Git.
#   sh emergency.sh start   before changing the cluster by hand
#   sh emergency.sh end     when Git has caught up
set -eu
field() { kubectl -n argocd get application shop -o "jsonpath=$1"; }
automated() { kubectl -n argocd patch application shop --type merge -p "{\"spec\":{\"syncPolicy\":{\"automated\":{\"enabled\":$1}}}}" > /dev/null; }

case ${1:-} in
  start)
    automated false
    echo "Automated sync is paused. Change the cluster, commit the same change, then: sh emergency.sh end"
    ;;
  end)
    # Ask Argo CD to compare the repository and the cluster again, and wait.
    kubectl -n argocd annotate application shop argocd.argoproj.io/refresh=hard --overwrite > /dev/null
    for _ in $(seq 30); do
      [ -z "$(field '{.metadata.annotations.argocd\.argoproj\.io/refresh}')" ] && break
      sleep 1
    done
    if [ "$(field '{.status.sync.status}')" != Synced ]; then
      echo "Not ended. These differ from the repository, and ending now would undo them:" >&2
      field '{range .status.resources[?(@.status=="OutOfSync")]}{.kind}/{.name}{"\n"}{end}' >&2
      exit 1
    fi
    automated true
    echo "Automated sync is on again."
    ;;
  *)
    echo "usage: sh emergency.sh start|end" >&2
    exit 2
    ;;
esac
