#!/bin/sh
# Sets up the cluster as it was last night: Argo CD keeps the shop as Git says,
# and then somebody fixes the shop by hand.
set -eu
wait_for() { kubectl -n "$1" rollout status "$2" --timeout=240s > /dev/null; }
kubectl create namespace argocd --dry-run=client -o yaml | kubectl apply -f - > /dev/null
# Argo CD's own install holds the same ConfigMap without these settings. Applied
# first, under their own name, they stay.
kubectl apply --server-side --field-manager=refault --force-conflicts -f /opt/refault/argocd-settings.yaml > /dev/null
kubectl apply --server-side --force-conflicts -n argocd -f /opt/refault/argocd.yaml > /dev/null
kept=$(kubectl -n argocd get configmap argocd-cmd-params-cm -o 'jsonpath={.data.controller\.self\.heal\.backoff\.factor}')
[ "$kept" = 1 ] || { echo "Argo CD has not kept the lab's settings." >&2; exit 1; }
# One application needs no generator of applications.
kubectl -n argocd scale deployment argocd-applicationset-controller --replicas=0 > /dev/null
kubectl apply -f /opt/refault/support.yaml > /dev/null
wait_for git deployment/git
wait_for provider deployment/payments
wait_for argocd deployment/argocd-redis
wait_for argocd deployment/argocd-repo-server
wait_for argocd statefulset/argocd-application-controller

sh /work/publish.sh "The shop as it is" > /dev/null
kubectl apply -f /work/app.yaml > /dev/null
tries=0
until kubectl get deployment shop > /dev/null 2>&1; do
  tries=$((tries + 1))
  [ "$tries" -lt 90 ] || { echo "Argo CD has not made the shop." >&2; exit 1; }
  # If its first look failed, ask again now: its own next look is minutes away.
  if [ $((tries % 10)) -eq 0 ]; then
    kubectl -n argocd annotate application shop argocd.argoproj.io/refresh=hard --overwrite > /dev/null
  fi
  sleep 2
done
wait_for default deployment/shop

address() { kubectl get deployment shop -o 'jsonpath={.spec.template.spec.containers[0].env[?(@.name=="PAYMENT_URL")].value}'; }
in_git=$(address)
# Last night. Argo CD may already have put it back by the next line.
kubectl set env deployment/shop PAYMENT_URL=http://payments.provider:8080/v2/charge > /dev/null
for _ in $(seq 60); do [ "$(address)" = "$in_git" ] && break; sleep 2; done
