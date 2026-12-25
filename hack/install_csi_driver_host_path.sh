#!/bin/bash

set -eo pipefail

if [ -d "csi-driver-host-path" ]; then
  rm -rf csi-driver-host-path
fi

# Pin the upstream revision: deploy.sh downloads sidecar RBAC manifests from
# raw.githubusercontent.com at runtime with curl (no --fail), so an unpinned
# master clone can break whenever upstream moves, and a transient bad
# download surfaces as a malformed-YAML error instead of a retryable failure.
CSI_DRIVER_HOST_PATH_REVISION="bfacf5a315e76cbfe428bb2f1a2be8f3c97095f9"

git clone -q --no-progress --filter=blob:none https://github.com/kubernetes-csi/csi-driver-host-path.git
git -C csi-driver-host-path checkout -q "$CSI_DRIVER_HOST_PATH_REVISION"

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
