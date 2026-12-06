export const domain = process.env.E2E_DOMAIN ?? "cosmo-e2e.test";
export const dashboardURL = process.env.E2E_DASHBOARD_URL ?? `https://dashboard.${domain}`;

/** user names of the tests start with this prefix, to clean up the users left by aborted runs */
export const userPrefix = "e2e-";
/** the address of the loadbalancer of the cluster, where the dashboard and the workspaces are served */
export const lbAddr = process.env.E2E_LB_ADDR || "127.0.0.1";
