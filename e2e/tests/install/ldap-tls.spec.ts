import { Page } from "@playwright/test";
import { test } from "../../fixtures";
import { Account } from "../../lib/cosmoctl";
import { check } from "../../lib/check";
import { expectWorkspacePage, submitSignIn } from "../../lib/ui";

/** submit the sign in form as the LDAP user, without checking the result */
async function submitAs(page: Page, ldapUser: Account) {
  await page.goto("/#/signin");
  await submitSignIn(page, ldapUser.name, ldapUser.password);
}

test("LDAP-10 LDAP user signs in over LDAPS", async ({ page, ldapUser }) => {
  test.skip(process.env.E2E_INSTALL !== "ldaps", "needs COSMO installed with LDAPS: make test-ldaps");

  await test.step("1", async () => {
    await submitAs(page, ldapUser);
    await check.access(() => expectWorkspacePage(page));
  });
});

test("LDAP-11 LDAP user signs in over StartTLS", async ({ page, ldapUser }) => {
  test.skip(process.env.E2E_INSTALL !== "starttls", "needs COSMO installed with StartTLS: make test-starttls");

  await test.step("1", async () => {
    await submitAs(page, ldapUser);
    await check.access(() => expectWorkspacePage(page));
  });
});

test("LDAP-12 LDAP user signs in over LDAPS with a port number in the URL", async ({ page, ldapUser }) => {
  test.skip(process.env.E2E_INSTALL !== "ldaps-port", "needs COSMO installed with LDAPS on 1636: make test-ldaps-port");
  test.fail(true, "known issue: the dashboard verifies the certificate with the host and the port of the URL");

  await test.step("1", async () => {
    await submitAs(page, ldapUser);
    await check.access(() => expectWorkspacePage(page));
  });
});
