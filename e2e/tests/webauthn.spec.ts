import { Locator, Page } from "@playwright/test";
import { Account } from "../lib/cosmoctl";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import { clickUserMenu, expectNotification, expectSignInPage, expectWorkspacePage, signIn, signOut } from "../lib/ui";

/** add a virtual authenticator of Chromium to the page, which works as a platform authenticator */
async function addVirtualAuthenticator(page: Page) {
  const cdp = await page.context().newCDPSession(page);
  await cdp.send("WebAuthn.enable");
  await cdp.send("WebAuthn.addVirtualAuthenticator", {
    options: {
      protocol: "ctap2",
      transport: "internal",
      hasResidentKey: true,
      hasUserVerification: true,
      isUserVerified: true,
      automaticPresenceSimulation: true,
    },
  });
}

/** open the dialog of the credentials from the user menu */
async function openCredentials(page: Page) {
  await clickUserMenu(page, "Manage WebAuthn Credentials...");
  return page.getByRole("dialog").filter({ hasText: "WebAuthn Credentials" });
}

/** register a credential from the user menu, and return the dialog */
async function registerCredential(page: Page) {
  const dialog = await openCredentials(page);
  await dialog.getByRole("button", { name: "Register" }).click();
  await expectNotification(page, "Successfully registered new credential");
  return dialog;
}

/** remove a credential with its delete button, and confirm it in the confirmation of the dashboard */
async function removeCredential(page: Page, deleteButton: Locator) {
  await deleteButton.click();
  const confirmation = page.getByRole("dialog", { name: /Remove Credential/ });
  await confirmation.getByRole("checkbox", { name: "Confirm the removal" }).check();
  await confirmation.getByRole("button", { name: "Remove" }).click();
  await expect(confirmation).toHaveCount(0);
}

/** open the sign in page, which checks the credential in localStorage when it is loaded */
async function openSignInPage(page: Page) {
  await page.goto("/#/signin");
  await page.reload();
}

/** sign in with WebAuthn: the sign in page asks only the user ID when a credential is registered */
async function signInWithWebAuthn(page: Page, user: Account) {
  await openSignInPage(page);
  await page.getByLabel("User ID").fill(user.name);
  await expect(page.getByLabel("Password", { exact: true })).toHaveCount(0);
  await page.getByTestId("FingerprintIcon").click();
}

test("WA-01 register a WebAuthn credential", async ({ page, users, newContext }) => {
  const user = users.create("wa01");
  await addVirtualAuthenticator(page);

  await test.step("1", () => signIn(page, user));
  await test.step("2", async () => {
    const dialog = await openCredentials(page);
    await dialog.getByRole("button", { name: "Register" }).click();
    await check.ui(() => expectNotification(page, "Successfully registered new credential"));
    await check.ui(async () => {
      await expect(dialog.getByText("No credentials")).toHaveCount(0);
      await expect(dialog.getByRole("button", { name: "delete" })).toHaveCount(1);
    });
  });
  await test.step("3", async () => {
    // another browser, without the credential in its localStorage
    const page2 = await (await newContext()).newPage();
    await signIn(page2, user);
    const dialog = await openCredentials(page2);
    await check.ui(() => expect(dialog.getByRole("button", { name: "delete" })).toHaveCount(1));
  });
});

test("WA-02 sign in with a WebAuthn credential", async ({ page, users }) => {
  const user = users.create("wa02");
  await addVirtualAuthenticator(page);

  await test.step("1", async () => {
    await signIn(page, user);
    const dialog = await registerCredential(page);
    await dialog.getByRole("button", { name: "Close" }).click();
    await signOut(page);
  });
  await test.step("2", async () => {
    await openSignInPage(page);
    await page.getByLabel("User ID").fill(user.name);
    await check.ui(() => expect(page.getByLabel("Password", { exact: true })).toHaveCount(0));
    await page.getByTestId("FingerprintIcon").click();
    await check.access(() => expectWorkspacePage(page));
  });
});

test("WA-03 remove a WebAuthn credential", async ({ page, users }) => {
  const user = users.create("wa03");
  await addVirtualAuthenticator(page);
  let credId: string | null = null;
  const dialog = page.getByRole("dialog").filter({ hasText: "WebAuthn Credentials" });

  await test.step("1", async () => {
    await signIn(page, user);
    await registerCredential(page);
    credId = await page.evaluate(() => localStorage.getItem("credId"));
    expect(credId).toBeTruthy();
  });
  await test.step("2", async () => {
    await removeCredential(page, dialog.getByRole("button", { name: "delete" }));
    await check.ui(() => expect(dialog.getByText("No credentials")).toBeVisible());
  });
  await test.step("3", async () => {
    await dialog.getByRole("button", { name: "Close" }).click();
    await signOut(page);
    await check.ui(() => expect(page.getByLabel("Password", { exact: true })).toBeVisible());
  });
  await test.step("4", async () => {
    // the credential is not accepted even if the browser still offers it
    await page.evaluate((id) => localStorage.setItem("credId", id!), credId);
    await signInWithWebAuthn(page, user);
    await check.ui(() => expectNotification(page, "Found no credentials for user"));
    await check.access(() => expectSignInPage(page));
  });
});

test("WA-04 register two credentials", async ({ page, users, newContext }) => {
  const user = users.create("wa04");
  await addVirtualAuthenticator(page);
  // another device: another browser with its own authenticator
  const page2 = await (await newContext()).newPage();
  await addVirtualAuthenticator(page2);
  const dialog = page2.getByRole("dialog").filter({ hasText: "WebAuthn Credentials" });
  const deleteButtons = dialog.getByRole("button", { name: "delete" });

  await test.step("1", async () => {
    await signIn(page, user);
    await (await registerCredential(page)).getByRole("button", { name: "Close" }).click();
  });
  await test.step("2", async () => {
    await signIn(page2, user);
    await registerCredential(page2);
    await check.ui(() => expect(deleteButtons).toHaveCount(2));
  });
  await test.step("3", async () => {
    await removeCredential(page2, deleteButtons.first());
    await check.ui(() => expect(deleteButtons).toHaveCount(1));
  });
  await test.step("4", async () => {
    await removeCredential(page2, deleteButtons.first());
    await check.ui(() => expect(dialog.getByText("No credentials")).toBeVisible());
  });
});
