import { execFileSync } from "node:child_process";
import path from "node:path";

export const binDir = path.join(__dirname, "..", "bin");
const toolsBinDir = path.join(__dirname, "..", "..", "hack", "local-run-test", "bin");

const env = {
  ...process.env,
  KUBECONFIG: path.join(binDir, "kubeconfig"),
  // for the scripts in hack/, which run kubectl
  PATH: `${toolsBinDir}:${process.env.PATH}`,
};

/** run a command against the E2E cluster */
export function run(command: string, args: string[], input?: string): string {
  return execFileSync(command, args, {
    env,
    input,
    encoding: "utf-8",
    stdio: ["pipe", "pipe", "pipe"],
  });
}

export function kubectl(args: string[], input?: string): string {
  return run(path.join(toolsBinDir, "kubectl"), args, input);
}

/** run cosmoctl with the kubernetes API client */
export function cosmoctl(args: string[], input?: string): string {
  return run(path.join(binDir, "cosmoctl"), ["--kube", ...args], input);
}

/** poll fn until it returns a value other than undefined */
export async function waitFor<T>(
  description: string,
  fn: () => T | undefined,
  timeoutMs = 3 * 60 * 1000
): Promise<T> {
  const deadline = Date.now() + timeoutMs;
  let lastError: unknown;
  while (Date.now() < deadline) {
    try {
      const v = fn();
      if (v !== undefined) return v;
    } catch (e) {
      lastError = e;
    }
    await new Promise((r) => setTimeout(r, 1000));
  }
  throw new Error(`timed out waiting for ${description}: ${lastError ?? ""}`);
}

/**
 * restart a deployment of COSMO, and wait until it is rolled out and its old pods are gone. The rollout is complete
 * when the new pods are ready, while the old pods may still be stopping: they may still get requests, or hold the
 * leader lease.
 */
export function restartDeployment(name: string) {
  const labels: Record<string, string> = JSON.parse(
    kubectl(["get", "deploy", "-n", "cosmo-system", name, "-o", "jsonpath={.spec.selector.matchLabels}"])
  );
  const selector = Object.entries(labels).map(([k, v]) => `${k}=${v}`).join(",");
  // a failed or completed pod (e.g. evicted) is not deleted with its ReplicaSet
  const oldPods = kubectl([
    "get", "pod", "-n", "cosmo-system", "-l", selector,
    "--field-selector=status.phase!=Failed,status.phase!=Succeeded", "-o", "name",
  ]).split("\n").filter(Boolean);
  kubectl(["rollout", "restart", "deploy", "-n", "cosmo-system", name]);
  kubectl(["rollout", "status", "deploy", "-n", "cosmo-system", name, "--timeout=180s"]);
  if (oldPods.length) kubectl(["wait", "--for=delete", "-n", "cosmo-system", ...oldPods, "--timeout=120s"]);
}

/** wait until a running controller-manager holds the leader lease, for at most timeoutSec (hack/wait-leader.sh) */
export function waitLeader(timeoutSec = 120) {
  run("bash", [path.join(__dirname, "..", "hack", "wait-leader.sh"), String(timeoutSec)]);
}
