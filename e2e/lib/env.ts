export const domain = process.env.E2E_DOMAIN ?? "cosmo-e2e.test";
export const dashboardURL = process.env.E2E_DASHBOARD_URL ?? `https://dashboard.${domain}`;

/** user names of the tests start with this prefix, to clean up the users left by aborted runs */
export const userPrefix = "e2e-";
