#!/usr/bin/env bash
# Wait until a running (not terminating) controller-manager pod holds the leader lease.
# After a restart, the new pod waits for the lease of the old pod to expire, and
# resources created in the meantime are not reconciled.
set -euo pipefail

ns=cosmo-system
# LeaderElectionID in cmd/controller-manager/main.go
lease=04c57811.cosmo-workspace

for _ in $(seq 1 60); do
  holder=$(kubectl get lease -n "$ns" "$lease" -o jsonpath='{.spec.holderIdentity}' 2>/dev/null || true)
  pods=$(kubectl get pod -n "$ns" -l cosmo-workspace.github.io=controller-manager \
    -o jsonpath='{range .items[?(@.status.phase=="Running")]}{.metadata.name}{" "}{.metadata.deletionTimestamp}{"\n"}{end}')
  while read -r name deleting; do
    if [[ -n "$name" && -z "$deleting" && "$holder" == "${name}_"* ]]; then
      echo "leader: $name"
      exit 0
    fi
  done <<< "$pods"
  sleep 2
done

echo "timed out waiting for the controller-manager to become the leader" >&2
exit 1
