import { Page } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import { createLdapUser, getUser, waitURL } from "../lib/cosmoctl";
import { addLdapUser, changeLdapPassword } from "../lib/ldap";
import {
  expectNotification,
  expectSignInPage,
  expectWhoami,
  expectWorkspacePage,
  openUserMenu,
  searchUser,
  signIn,
  signInError,
  submitSignIn,
} from "../lib/ui";

/** open the sign in page, and submit the name and the password, without checking the result */
async function submitFromSignInPage(page: Page, name: string, password: string) {
  await page.goto("/#/signin");
  await submitSignIn(page, name, password);
}

test("LDAP-01 LDAP user signs in with the LDAP password", async ({ page, ldapUser }) => {
  await test.step("1", async () => {
    await submitFromSignInPage(page, ldapUser.name, ldapUser.password);
    await check.access(() => expectWorkspacePage(page));
  });
});

test("LDAP-02 LDAP user signs in with a wrong password", async ({ page, ldapUser }) => {
  await test.step("1", async () => {
    await submitFromSignInPage(page, ldapUser.name, `wrong-${ldapUser.password}`);
    await check.ui(() => expectNotification(page, signInError));
    await check.access(() => expectSignInPage(page));
  });
});

test("LDAP-03 user only in LDAP cannot sign in", async ({ page, ldapOnlyUser }) => {
  await test.step("1", async () => {
    await submitFromSignInPage(page, ldapOnlyUser.name, ldapOnlyUser.password);
    await check.ui(() => expectNotification(page, signInError));
    await check.access(() => expectSignInPage(page));
    // authentication by LDAP alone does not create a COSMO user
    await check.cluster(() => expect(getUser(ldapOnlyUser.name)).toBeUndefined());
  });
});

test("LDAP-04 ldap user who is not in LDAP cannot sign in", async ({ page, users }) => {
  const name = users.newName("noldap");
  createLdapUser(name);
  users.track(name);

  await test.step("1", async () => {
    await submitFromSignInPage(page, name, "password-of-nobody");
    await check.ui(() => expectNotification(page, signInError));
    await check.access(() => expectSignInPage(page));
  });
});

test("LDAP-05 LDAP user opens a workspace", async ({ page, ldapUser, workspaces }) => {
  const ws = await workspaces.create(ldapUser, "ldap05");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", () => signIn(page, ldapUser));
  await test.step("2", () => check.access(() => expectWhoami(page, url, { name: "main", user: ldapUser.name })));
});

test("LDAP-06 LDAP user cannot change the password", async ({ page, ldapUser }) => {
  await test.step("1", async () => {
    await signIn(page, ldapUser);
    await openUserMenu(page);
    await check.ui(() => expect(page.getByRole("menuitem", { name: "Change Password..." })).toHaveCount(0));
  });
});

test("LDAP-07 admin creates an LDAP user", async ({ page, admin, users, newContext }) => {
  const ldap = addLdapUser(users.newName("ldap07"));
  users.track(ldap.name, { ldap: true });

  await test.step("1", async () => {
    await signIn(page, admin);
    await page.goto("/#/user");
    await page.getByRole("button", { name: "Add new user" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("User ID").fill(ldap.name);
    await dialog.getByLabel("Auth Type").click();
    await page.getByRole("option", { name: "ldap" }).click();
    await dialog.getByRole("button", { name: "Confirm" }).click();
    await page.getByRole("dialog").filter({ hasText: "Create?" }).getByRole("button", { name: "Create" }).click();

    // no default password for LDAP users (after the user is created)
    await check.ui(async () => {
      await expectNotification(page, "Successfully created");
      await expect(page.getByRole("dialog").filter({ hasText: "Default Password" })).toHaveCount(0);
    });
    // the list is paged, so the user is searched
    await check.ui(() => searchUser(page, ldap.name));
    await check.cluster(() => expect(getUser(ldap.name)?.spec?.authType).toBe("ldap"));
  });
  await test.step("2", async () => {
    const pageL = await (await newContext()).newPage();
    await submitFromSignInPage(pageL, ldap.name, ldap.password);
    await check.access(() => expectWorkspacePage(pageL));
  });
});

test("LDAP-08 password changed in LDAP", async ({ page, users }) => {
  const user = users.createLdap("ldap08");
  const newPassword = changeLdapPassword(user.name);

  await test.step("1", async () => {
    await submitFromSignInPage(page, user.name, user.password);
    await check.ui(() => expectNotification(page, signInError));
  });
  await test.step("2", async () => {
    await page.reload();
    await submitSignIn(page, user.name, newPassword);
    await check.access(() => expectWorkspacePage(page));
  });
});
