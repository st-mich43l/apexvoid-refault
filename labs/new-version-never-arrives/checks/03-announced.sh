# Releases a version that does not exist.
rm -rf /tmp/bad && mkdir /tmp/bad && cp /work/*.yaml /tmp/bad/
sed -i -E 's#(refault\.local/shop):[A-Za-z0-9._-]+#\1:9#' /tmp/bad/*.yaml
grep -q 'refault.local/shop:9' /tmp/bad/*.yaml || { echo "No shop image was found in your manifests."; exit 1; }
restore() {
  kubectl apply -f /work > /dev/null 2>&1
  kubectl rollout status deployment/shop --timeout=40s > /dev/null 2>&1
}
timeout 100 sh /work/release.sh /tmp/bad > /tmp/bad.log 2>&1
code=$?
restore
if grep -q '^Announced:' /tmp/bad.log; then
  echo "release.sh announced a release that customers could not get."
  exit 1
fi
[ "$code" -ne 0 ] || { echo "release.sh did not report that the release failed."; exit 1; }
[ "$code" -ne 124 ] && [ "$code" -ne 143 ] || { echo "release.sh was still waiting after 100 seconds."; exit 1; }
