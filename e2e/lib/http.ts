import https from "node:https";
import { lbAddr } from "./env";

/** the status code of a GET request to the URL, sent to the k3d loadbalancer (E2E_LB_ADDR, 127.0.0.1 by default) */
export function statusOf(url: string): Promise<number> {
  const u = new URL(url);
  return new Promise((resolve, reject) => {
    const req = https.request(
      {
        host: lbAddr,
        port: u.port || 443,
        path: u.pathname + u.search,
        servername: u.hostname,
        headers: { Host: u.host },
        // Traefik of the test cluster serves its self-signed default certificate (no TLS is set up
        // for the ingress). Requests go only to the loadbalancer of the test cluster. CodeQL alert #18
        // (js/disabling-certificate-validation) was dismissed as "used in tests" for this line.
        rejectUnauthorized: false,
      },
      (res) => {
        res.resume();
        resolve(res.statusCode ?? 0);
      }
    );
    req.on("error", reject);
    req.setTimeout(10 * 1000, () => req.destroy(new Error(`timed out: GET ${url}`)));
    req.end();
  });
}

/**
 * wait until Traefik has the route of the URL.
 * Traefik responds 404 until it loads the IngressRoute of a new network rule.
 */
export async function waitRouted(url: string, timeoutMs = 60 * 1000) {
  const deadline = Date.now() + timeoutMs;
  let status = 0;
  while (Date.now() < deadline) {
    status = await statusOf(url).catch(() => 0);
    if (status !== 0 && status !== 404) return;
    await new Promise((r) => setTimeout(r, 1000));
  }
  throw new Error(`timed out waiting for the route of ${url} (status ${status})`);
}
