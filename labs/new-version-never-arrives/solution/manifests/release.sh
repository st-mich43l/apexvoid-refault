# Releases what is in a folder of manifests:  sh release.sh /work
set -eu
folder=${1:-/work}
kubectl apply -f "$folder"
# Accepted is not released. Wait until every copy runs the new one and is ready.
if ! kubectl rollout status deployment/shop --timeout=90s; then
  echo "The release did not get through. Nothing was announced." >&2
  kubectl get pods -l app=shop
  exit 1
fi
echo "Announced: the new Bramblecote shop is live."
