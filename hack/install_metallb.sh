#!/usr/bin/env bash

set -eo pipefail

CURDIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
if [ -z "$METALLB_VERSION" ]; then
  echo "METALLB_VERSION environment variable is mandatory"
  exit 1
fi

if [ -z "$HELM" ]; then
  echo "HELM environment variable is mandatory"
  exit 1
fi

${HELM} repo add metallb https://metallb.github.io/metallb
${HELM} repo update metallb

${HELM} upgrade --install \
  --version $METALLB_VERSION \
  -n metallb --create-namespace \
  metallb metallb/metallb
kubectl wait -n metallb \
  --for=condition=ready pod \
  --selector=app.kubernetes.io/name=metallb \
  --timeout=120s
# Pod readiness does not guarantee the validating webhook is accepting
# connections yet (e.g. while the controller rolls on upgrade). Applying
# IPAddressPool/L2Advertisement before the webhook endpoint is registered
# fails intermittently with "connection refused" on
# metallb-webhook-service. Wait for an endpoint, and retry applies below.
kubectl wait -n metallb \
  --for=jsonpath='{.subsets[0].addresses[0].ip}' endpoints/metallb-webhook-service \
  --timeout=120s

export CIDR_PREFIX=$(go run $CURDIR/get_kind_cidr_prefix/main.go)

for f in $CURDIR/manifests/metallb/*;
do
  for attempt in $(seq 1 12); do
    if cat $f | envsubst | kubectl apply -f -; then
      break
    fi
    if [ "$attempt" -eq 12 ]; then
      echo "Failed to apply $f after 12 attempts" >&2
      exit 1
    fi
    echo "Retrying $f (attempt $attempt)..."
    sleep 5
  done
done