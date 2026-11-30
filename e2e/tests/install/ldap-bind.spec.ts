import { test } from "../../fixtures";
import { check } from "../../lib/check";
import { expectWorkspacePage, submitSignIn } from "../../lib/ui";

test("LDAP-09 LDAP user signs in with the bind mode", async ({ page, ldapUser }) => {
  test.skip(process.env.E2E_INSTALL !== "ldap-bind", "needs COSMO installed in the bind mode: make test-ldap-bind");
  test.fail(true, "known issue: the chart passes dashboard.auth.ldap.baseDn instead of bindDn to --ldap-binddn");

  await test.step("1", async () => {
    await page.goto("/#/signin");
    await submitSignIn(page, ldapUser.name, ldapUser.password);
    await check.access(() => expectWorkspacePage(page));
  });
});
