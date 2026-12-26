#!/bin/bash

set -eo pipefail

if [ -z "$CSI_DRIVER_HOST_PATH_VERSION" ]; then
  echo "CSI_DRIVER_HOST_PATH_VERSION environment variable is mandatory"
  exit 1
fi

# Upstream ships no Helm chart and no kustomization: deploy/kubernetes-latest/
# is raw YAML plus a deploy.sh that curls the sidecar RBAC manifests from
# raw.githubusercontent.com at runtime. Install the same objects with
# kubectl/kustomize instead: the RBAC is vendored in
# hack/manifests/csi-driver-host-path/ (matching the sidecar image tags in
# the pinned release's hostpath manifests) and the driver manifests are
# taken from the pinned release tarball.
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" &> /dev/null && pwd )"

WORK_DIR=$(mktemp -d)
trap 'rm -rf "$WORK_DIR"' EXIT

curl --fail --retry 3 --silent --location \
  -o "$WORK_DIR/csi-driver-host-path.tar.gz" \
  "https://codeload.github.com/kubernetes-csi/csi-driver-host-path/tar.gz/refs/tags/$CSI_DRIVER_HOST_PATH_VERSION"
tar -xzf "$WORK_DIR/csi-driver-host-path.tar.gz" -C "$WORK_DIR" --strip-components=1

${KUBECTL:-kubectl} apply --kustomize "$SCRIPT_DIR/manifests/csi-driver-host-path"

# csi-hostpath-testing.yaml (the socat test driver) is intentionally not
# applied: it is marked "only for testing purposes" upstream and nothing
# here uses it.
${KUBECTL:-kubectl} apply -f "$WORK_DIR/deploy/kubernetes-latest/hostpath/csi-hostpath-driverinfo.yaml"
${KUBECTL:-kubectl} apply -f "$WORK_DIR/deploy/kubernetes-latest/hostpath/csi-hostpath-plugin.yaml"
${KUBECTL:-kubectl} apply -f "$WORK_DIR/deploy/kubernetes-latest/hostpath/csi-hostpath-snapshotclass.yaml"
${KUBECTL:-kubectl} apply -f "$WORK_DIR/examples/csi-storageclass.yaml"

${KUBECTL:-kubectl} wait -n default \
  --for=condition=ready pod \
  --selector=app.kubernetes.io/name=csi-hostpathplugin \
  --timeout=300s
