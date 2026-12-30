# Runs in the lab's shell. Proves what the Kubernetes labs will rely on.
set -u
kubectl apply -f - > /dev/null <<'Y'
apiVersion: apps/v1
kind: Deployment
metadata: { name: probe }
spec:
  replicas: 1
  strategy: { rollingUpdate: { maxUnavailable: 0, maxSurge: 1 } }
  selector: { matchLabels: { app: probe } }
  template:
    metadata: { labels: { app: probe } }
    spec:
      terminationGracePeriodSeconds: 1
      containers:
        - name: probe
          image: refault.local/shop:1
          imagePullPolicy: Never
          command: ["/shop"]
          env: [{ name: HOLD_MB, value: "8" }]
          readinessProbe: { httpGet: { path: /, port: 8080 }, periodSeconds: 1 }
          livenessProbe: { httpGet: { path: /, port: 9999 }, periodSeconds: 1 }
          resources: { limits: { memory: 64Mi, cpu: 100m } }
---
apiVersion: v1
kind: Service
metadata: { name: probe }
spec: { selector: { app: probe }, ports: [{ port: 8080 }] }
Y

restarts() { kubectl get pods -l app=probe -o 'jsonpath={.items[0].status.containerStatuses[0].restartCount}' 2>/dev/null; }
for _ in $(seq 60); do [ "$(restarts || echo 0)" -ge 1 ] 2>/dev/null && break; sleep 1; done
echo "liveness: restarts=$(restarts)"

kubectl patch deploy probe --type=json -p '[{"op":"remove","path":"/spec/template/spec/containers/0/livenessProbe"}]' > /dev/null
kubectl rollout status deploy/probe --timeout=60s > /dev/null && echo "rollout: the fixed version is running"

kubectl set env deploy/probe HOLD_MB=200 > /dev/null
kubectl rollout status deploy/probe --timeout=20s > /dev/null 2>&1 || echo "rollout: a version over its limit does not finish"
kubectl get pods -l app=probe --no-headers | awk '{print "  " $2, $3}' | sort
# The status column says CrashLoopBackOff or OOMKilled, depending on the moment.
# Why the last container ended does not change.
kubectl get pods -l app=probe -o 'jsonpath={range .items[*]}{.status.containerStatuses[0].lastState.terminated.reason}{"\n"}{.status.containerStatuses[0].state.terminated.reason}{"\n"}{end}' \
  | grep . | sort -u | sed 's/^/  ended: /'

name=$(kubectl get service probe -o 'jsonpath={.spec.clusterIP}')
kubectl run lookup --image=refault.local/shop:1 --image-pull-policy=Never --restart=Never --command -- /shop > /dev/null
kubectl wait --for=condition=Ready pod/lookup --timeout=30s > /dev/null && echo "a second pod started from the preloaded image"
echo "old version still behind the service: $(kubectl get endpointslices -l kubernetes.io/service-name=probe -o 'jsonpath={.items[0].endpoints[?(@.conditions.ready==true)].addresses[0]}' | grep -c .) ready address"
echo "logs: $(kubectl logs deploy/shop --tail=1 > /dev/null 2>&1 && echo readable)"

wget -q -T 3 -O /dev/null http://1.1.1.1/ 2> /dev/null && echo "internet: REACHABLE" || echo "internet: not reachable"
kubectl delete deploy,service probe > /dev/null; kubectl delete pod lookup --now > /dev/null
