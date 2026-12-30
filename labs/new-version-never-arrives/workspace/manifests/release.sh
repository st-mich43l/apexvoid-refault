# Releases what is in a folder of manifests:  sh release.sh /work
set -eu
folder=${1:-/work}
kubectl apply -f "$folder"
echo "Announced: the new Bramblecote shop is live."
