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
# ready webhook endpoint, before applying anything.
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
  cat $f | envsubst | kubectl apply -f -; 
done;