#!/bin/bash

set -eo pipefail

CONFIG="$( dirname "${BASH_SOURCE[0]}" )"/config
if [ -z "$RUSTFS_VERSION" ]; then
  echo "RUSTFS_VERSION environment variable is mandatory"
  exit 1
fi

if [ -z "$HELM" ]; then
  echo "HELM environment variable is mandatory"
  exit 1
fi

${HELM} repo add rustfs https://charts.rustfs.com/
${HELM} repo update rustfs

SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
CIDR_PREFIX=$(go run $SCRIPT_DIR/get_kind_cidr_prefix/main.go)

${HELM} upgrade --install \
  --version $RUSTFS_VERSION \
  -n rustfs --create-namespace \
  -f $CONFIG/rustfs.yaml \
  --set service.type=LoadBalancer \
  --set service.annotations."metallb\.universe\.tf/loadBalancerIPs"=${CIDR_PREFIX}.0.200 \
  rustfs rustfs/rustfs

${KUBECTL:-kubectl} wait -n rustfs \
  --for=condition=ready pod \
  --selector=app.kubernetes.io/name=rustfs \
  --timeout=300s

# The provisioning Job mounts the CA that cert-rustfs generated in the default
# namespace; copy it next to the RustFS release.
${KUBECTL:-kubectl} create secret generic rustfs-ca -n rustfs \
  --from-file=ca.crt=/tmp/pki/ca/rustfs.crt \
  --dry-run=client -o yaml | ${KUBECTL:-kubectl} apply -f -

${KUBECTL:-kubectl} delete --ignore-not-found job/rustfs-provision -n rustfs
${KUBECTL:-kubectl} apply -f $SCRIPT_DIR/manifests/rustfs/provision.yaml
${KUBECTL:-kubectl} wait --for=condition=complete job/rustfs-provision -n rustfs --timeout=300s

# Keep the test S3 Secret in sync with the provisioned user: 'make install'
# only applies it once, so reinstalling RustFS after a password change would
# otherwise leave backup jobs signing with a stale secret (SignatureDoesNotMatch).
${KUBECTL:-kubectl} apply -f $SCRIPT_DIR/../examples/manifests/config/rustfs-secret.yaml
