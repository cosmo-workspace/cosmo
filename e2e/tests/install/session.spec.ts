import { expect, test } from "../../fixtures";
import { check } from "../../lib/check";
import { waitURL } from "../../lib/cosmoctl";
import { expectSignInPage, expectWhoami, signIn, whoami } from "../../lib/ui";

test("AUTH-17 session expires", async ({ page, userA, workspaces }) => {
  test.skip(process.env.E2E_INSTALL !== "session", "needs COSMO installed with a session of 1 minute: make test-session");
  const ws = await workspaces.create(userA, "auth17");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    await signIn(page, userA);
    await check.access(() => expectWhoami(page, url, { user: userA.name }));
  });
  // the session lifetime is 1 minute
  await test.step("2", () => page.waitForTimeout(75 * 1000));
  await test.step("3", async () => {
    await page.goto(url);
    await check.access(() => expect(page).toHaveURL(/\/\/dashboard\..*#\/signin/));
    await check.access(() => expect(page.locator("body")).not.toContainText(whoami.marker));
  });
  await test.step("4", async () => {
    await page.goto("/#/workspace");
    await page.reload();
    await check.access(() => expectSignInPage(page));
  });
});
