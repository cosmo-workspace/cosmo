#!/usr/bin/env bash
# Wait until a running (not terminating) controller-manager pod holds the leader lease, for at most $1 seconds
# (120 by default). The stopping pod releases the lease (LeaderElectionReleaseOnCancel), so after a rollout this
# takes a few seconds. A release without it, e.g. the old release of the upgrade tests, keeps the lease until it
# expires, and resources created in the meantime are not reconciled.
set -euo pipefail

ns=cosmo-system
# LeaderElectionID in cmd/controller-manager/main.go
lease=04c57811.cosmo-workspace
deadline=$((SECONDS + ${1:-120}))

while ((SECONDS < deadline)); do
  holder=$(kubectl get lease -n "$ns" "$lease" -o jsonpath='{.spec.holderIdentity}' 2>/dev/null || true)
  pods=$(kubectl get pod -n "$ns" -l cosmo-workspace.github.io=controller-manager \
    -o jsonpath='{range .items[?(@.status.phase=="Running")]}{.metadata.name}{" "}{.metadata.deletionTimestamp}{"\n"}{end}')
  while read -r name deleting; do
    if [[ -n "$name" && -z "$deleting" && "$holder" == "${name}_"* ]]; then
      echo "leader: $name"
      exit 0
    fi
  done <<< "$pods"
  sleep 1
done

echo "timed out waiting for the controller-manager to become the leader" >&2
exit 1
