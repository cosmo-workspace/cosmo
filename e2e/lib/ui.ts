import { Page, expect } from "@playwright/test";
import { Account } from "./cosmoctl";

/** fill and submit the sign in form, without checking the result */
export async function submitSignIn(page: Page, name: string, password: string) {
  await page.getByLabel("User ID").fill(name);
  await page.getByLabel("Password").fill(password);
  await page.getByRole("button", { name: "Sign In" }).click();
}

/** sign in from the sign in page of the dashboard */
export async function signIn(page: Page, account: Account) {
  await page.goto("/#/signin");
  await submitSignIn(page, account.name, account.password);
  await expectWorkspacePage(page);
}

export async function signOut(page: Page) {
  await page.getByTestId("AccountCircleIcon").click();
  await page.getByRole("menuitem", { name: "Sign out" }).click();
  await expectSignInPage(page);
}

export async function expectWorkspacePage(page: Page) {
  await expect(page.getByRole("button", { name: "Create Workspace" })).toBeVisible();
}

export async function expectSignInPage(page: Page) {
  await expect(page).toHaveURL(/#\/signin/);
  // the button is "Sign In", or a fingerprint icon when a WebAuthn credential is registered
  await expect(page.getByLabel("User ID")).toBeVisible();
}

/**
 * expect a notification (notistack) with the text.
 * Notifications stay for a while, so another one may be shown at the same time.
 */
export async function expectNotification(page: Page, text: string) {
  await expect(page.locator("#notistack-snackbar").filter({ hasText: text }).first()).toBeVisible();
}

/** the error of signing in, for any of a wrong password, an unknown user and an LDAP failure */
export const signInError = "incorrect user or password";

export const workspaceCard = (page: Page, wsName: string) =>
  page.locator(".MuiCard-root", { has: page.getByText(wsName, { exact: true }) });

export async function openWorkspaceMenu(page: Page, wsName: string) {
  await workspaceCard(page, wsName).getByTestId("MoreVertTwoToneIcon").click();
}

export async function clickWorkspaceMenu(page: Page, wsName: string, item: string) {
  await openWorkspaceMenu(page, wsName);
  await page.getByRole("menuitem", { name: item }).click();
}

export async function expectStatus(page: Page, wsName: string, status: string) {
  await expect(workspaceCard(page, wsName).getByText(status, { exact: true })).toBeVisible({
    timeout: 3 * 60 * 1000,
  });
}

/** expand the network rules of the workspace card */
export async function expandNetworkRules(page: Page, wsName: string) {
  const card = workspaceCard(page, wsName);
  const toggle = card.getByText("Network Rules").locator("..").getByRole("button");
  await expect(toggle).toBeVisible();
  // the arrow points down while the rules are collapsed
  if (await toggle.getByTestId("KeyboardArrowDownTwoToneIcon").isVisible()) {
    await toggle.click();
  }
  const table = card.getByRole("table");
  await expect(table).toBeVisible();
  return table;
}

/**
 * The response of traefik/whoami (manifests/whoami-template.yaml) has the
 * request headers, and "Name: main" or "Name: sub" for the port.
 */
export const whoami = {
  /** a line that is always in the response of whoami */
  marker: "Hostname: ",
  name: (name: "main" | "sub") => `Name: ${name}`,
  user: (user: string) => `X-Cosmo-Username: ${user}`,
};

/** open the URL in the page, and expect the response of whoami */
export async function expectWhoami(
  page: Page,
  url: string,
  opts: { name?: "main" | "sub"; user?: string; text?: string } = {}
) {
  // the route of a new or changed network rule may take a while to be ready
  await expect(async () => {
    const res = await page.goto(url);
    expect(res?.status()).toBe(200);
    const body = page.locator("body");
    await expect(body).toContainText(whoami.marker, { timeout: 1000 });
    if (opts.name) await expect(body).toContainText(whoami.name(opts.name), { timeout: 1000 });
    if (opts.user) await expect(body).toContainText(whoami.user(opts.user), { timeout: 1000 });
    if (opts.text) await expect(body).toContainText(opts.text, { timeout: 1000 });
  }).toPass({ timeout: 60 * 1000 });
}

/** open the user menu at the top right */
export async function openUserMenu(page: Page) {
  await page.getByTestId("AccountCircleIcon").click();
  await expect(page.getByRole("menuitem", { name: "Sign out" })).toBeVisible();
}

export async function clickUserMenu(page: Page, item: string) {
  await openUserMenu(page);
  await page.getByRole("menuitem", { name: item }).click();
}

/** create a workspace from the dialog of the workspace page */
export async function createWorkspaceFromDialog(
  page: Page,
  wsName: string,
  template: string,
  vars: Record<string, string> = {}
) {
  await page.getByRole("button", { name: "Create Workspace" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Workspace Name").fill(wsName);
  await dialog.getByRole("combobox", { name: "Template" }).click();
  // the accessible name of the option is the template description (tooltip)
  await page.getByRole("option").filter({ has: page.getByText(template, { exact: true }) }).click();
  for (const [name, value] of Object.entries(vars)) {
    await dialog.getByLabel(name).fill(value);
  }
  await dialog.getByRole("button", { name: "Create" }).click();
}

/** the row of the user on the users page */
export const userRow = (page: Page, userName: string) =>
  page.getByRole("row").filter({ has: page.getByText(userName, { exact: true }) });

/** open the users page, and search the user (the list has 10 users per page) */
export async function searchUser(page: Page, userName: string) {
  await page.goto("/#/user");
  await page.getByPlaceholder("Search").fill(userName);
  await expect(userRow(page, userName)).toBeVisible();
}

/** click an item of the menu of the user on the users page */
export async function clickUserRowMenu(page: Page, userName: string, item: string) {
  await searchUser(page, userName);
  await userRow(page, userName).getByTestId("MoreVertIcon").click();
  await page.getByRole("menuitem", { name: item }).click();
}

/**
 * Toggle a role of the user with "Change Role..." on the users page, and submit.
 * The roles of the users in the list are shown as chips; others are added as a custom role.
 */
export async function toggleRole(page: Page, userName: string, role: string) {
  await clickUserRowMenu(page, userName, "Change Role...");
  const dialog = page.getByRole("dialog");
  await expect(dialog.getByText("Roles", { exact: true })).toBeVisible();
  const chip = dialog.locator(".MuiChip-root").filter({ hasText: new RegExp(`^${role}$`) });
  if (await chip.count()) {
    await chip.click();
  } else {
    await dialog.getByText("Add Custom Role").locator("..").getByRole("button").click();
    const input = dialog.getByLabel("Custom Role", { exact: true });
    await input.fill(role);
    await input.locator("..").getByRole("button").click();
  }
  await dialog.getByRole("button", { name: "Update" }).click();
}
