# Makes what is in gitops/ the new state of the Git repository that Argo CD
# watches, as merging a pull request would:  sh publish.sh "what changed"
# Prints the commit.
set -eu
folder=${FOLDER:-/work/gitops}
tar -C "$folder" -cf - . | kubectl -n git exec -i deployment/git -- /publish "${1:-Change the shop}"
