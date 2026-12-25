#!/bin/bash

set -eo pipefail

if [ -d "csi-driver-host-path" ]; then
  rm -rf csi-driver-host-path
fi

# Pin the upstream revision so installs are reproducible.
CSI_DRIVER_HOST_PATH_REVISION="bfacf5a315e76cbfe428bb2f1a2be8f3c97095f9"

git clone -q --no-progress --filter=blob:none https://github.com/kubernetes-csi/csi-driver-host-path.git
git -C csi-driver-host-path checkout -q "$CSI_DRIVER_HOST_PATH_REVISION"

# deploy.sh downloads the sidecar RBAC manifests from raw.githubusercontent.com
# with curl (no --fail): a blocked or rate-limited fetch writes an error page
# that then fails as a malformed YAML. Point it at the vendored copies in
# hack/manifests/csi-driver-host-path/ (matching the pinned revision's image
# tags) so no runtime download is needed. Non-URL values are copied locally
# by deploy.sh itself.
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"
export CSI_PROVISIONER_RBAC="$SCRIPT_DIR/manifests/csi-driver-host-path/provisioner.yaml"
export CSI_ATTACHER_RBAC="$SCRIPT_DIR/manifests/csi-driver-host-path/attacher.yaml"
export CSI_SNAPSHOTTER_RBAC="$SCRIPT_DIR/manifests/csi-driver-host-path/snapshotter.yaml"
export CSI_RESIZER_RBAC="$SCRIPT_DIR/manifests/csi-driver-host-path/resizer.yaml"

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
