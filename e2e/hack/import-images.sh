#!/usr/bin/env bash
# Import the images to the node of the k3d cluster, and check that the node has them.
# k3d image import can fail in the node ("unexpected EOF") and still report success, which
# leaves no images or the old ones, and COSMO fails to start later with no clear error.
# usage: import-images.sh CLUSTER IMAGE...
set -euo pipefail

cluster=$1
shift
node=k3d-$cluster-server-0

# whether the node has the image built here, not only an image of the same name
imported() {
  local want got
  want=$(docker image inspect -f '{{.Id}}' "$1")
  # The ID in Docker is the digest of the manifest with the containerd image store,
  # and the digest of the config with the classic store. The node has both.
  got=$(
    docker exec "$node" ctr -n k8s.io images ls "name==docker.io/library/$1" | awk 'NR > 1 {print $3}'
    docker exec "$node" crictl inspecti -o go-template --template '{{.status.id}}{{"\n"}}' "docker.io/library/$1" 2>/dev/null || true
  )
  grep -qxF "$want" <<<"$got"
}

for i in 1 2 3; do
  k3d image import -c "$cluster" "$@"
  missing=()
  for image in "$@"; do
    imported "$image" || missing+=("$image")
  done
  if [ ${#missing[@]} -eq 0 ]; then
    exit 0
  fi
  echo "the node $node does not have the images: ${missing[*]} ($i/3)" >&2
  sleep 5
done
echo "failed to import the images to $node" >&2
exit 1
