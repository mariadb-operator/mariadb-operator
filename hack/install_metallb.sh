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
# Wait for each component explicitly, like install_rustfs.sh waits for its
# Pod before provisioning: the manifests applied below (IPAddressPool /
# L2Advertisement) are validated by the webhook served by the controller
# Pod. A Ready controller Pod can still race the webhook Service having a
# ready endpoint (the API server then dials metallb-webhook-service and
# gets "connection refused"), so wait for both components, then for a
# ready webhook endpoint, before applying anything. The waits alone are
# not enough: the controller readiness probe hits the health server on
# port 17472, not the webhook listener on 9443 (which only starts once
# the webhook TLS cert is generated), so a Ready Pod with a ready
# endpoint can still refuse webhook connections. Retry the
# webhook-gated apply on "connection refused" below.
kubectl wait -n metallb \
  --for=condition=ready pod \
  --selector=app.kubernetes.io/name=metallb,app.kubernetes.io/component=controller \
  --timeout=120s
kubectl wait -n metallb \
  --for=condition=ready pod \
  --selector=app.kubernetes.io/name=metallb,app.kubernetes.io/component=speaker \
  --timeout=120s
kubectl wait -n metallb \
  --for=jsonpath='{.subsets[0].addresses[0].ip}' endpoints/metallb-webhook-service \
  --timeout=120s

export CIDR_PREFIX=$(go run $CURDIR/get_kind_cidr_prefix/main.go)

for f in $CURDIR/manifests/metallb/*;
do
  case "$f" in
    */ipaddresspool.yaml)
      # Only this file carries CRs (IPAddressPool/L2Advertisement) that
      # go through the validating webhook; retry it while the webhook
      # listener is not accepting connections yet. Other failures (e.g.
      # validation errors) are permanent, so fail fast on those.
      for attempt in $(seq 1 12); do
        err_file=$(mktemp)
        if cat "$f" | envsubst | kubectl apply -f - 2> "$err_file"; then
          rm -f "$err_file"
          break
        fi
        if ! grep -q 'connection refused' "$err_file" || [ "$attempt" -eq 12 ]; then
          cat "$err_file" >&2
          rm -f "$err_file"
          exit 1
        fi
        echo "Retrying $f (attempt $attempt): webhook not accepting connections yet" >&2
        rm -f "$err_file"
        sleep 5
      done
      ;;
    *)
      cat "$f" | envsubst | kubectl apply -f -
      ;;
  esac
done;