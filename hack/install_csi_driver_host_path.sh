#!/bin/bash

set -eo pipefail

if [ -z "$CSI_DRIVER_HOST_PATH_VERSION" ]; then
  echo "CSI_DRIVER_HOST_PATH_VERSION environment variable is mandatory"
  exit 1
fi

if [ -d "csi-driver-host-path" ]; then
  rm -rf csi-driver-host-path
fi

# Fetch the pinned release as a tarball (no clone, no vendored manifests).
# The RBAC manifests for the sidecars are still fetched by deploy.sh at
# runtime, so patch its curl to fail loudly on HTTP errors instead of
# writing an error page that surfaces as a malformed-YAML error.
TARBALL=$(mktemp)
trap 'rm -f "$TARBALL"' EXIT
curl --fail --retry 3 --silent --location \
  -o "$TARBALL" \
  "https://codeload.github.com/kubernetes-csi/csi-driver-host-path/tar.gz/refs/tags/$CSI_DRIVER_HOST_PATH_VERSION"
mkdir csi-driver-host-path
tar -xzf "$TARBALL" -C csi-driver-host-path --strip-components=1
DEPLOY_SCRIPT=$(readlink -f csi-driver-host-path/deploy/kubernetes-latest/deploy.sh)
sed -i 's/run curl "/run curl --fail --retry 5 --retry-delay 2 "/' "$DEPLOY_SCRIPT"

# deploy.sh is idempotent (kubectl apply throughout), so retry it on
# transient download/apply failures.
for attempt in $(seq 1 3); do
  if ./csi-driver-host-path/deploy/kubernetes-latest/deploy.sh; then
    break
  fi
  if [ "$attempt" -eq 3 ]; then
    echo "csi-driver-host-path deploy failed after 3 attempts" >&2
    exit 1
  fi
  echo "Retrying csi-driver-host-path deploy (attempt $attempt)..."
  sleep 10
done

kubectl apply -f ./csi-driver-host-path/examples/csi-storageclass.yaml
