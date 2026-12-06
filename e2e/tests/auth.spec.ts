import { Page } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import { getUser, waitURL } from "../lib/cosmoctl";
import {
  clickUserMenu,
  expectNotification,
  openUserMenu,
  signInError,
  expectSignInPage,
  expectWhoami,
  expectWorkspacePage,
  signIn,
  signOut,
  submitSignIn,
  whoami,
} from "../lib/ui";

test("AUTH-01 sign in with the correct password", async ({ page, userA }) => {
  await test.step("1", async () => {
    await page.goto("/#/signin");
    await submitSignIn(page, userA.name, userA.password);
    await check.access(() => expectWorkspacePage(page));
  });
});

test("AUTH-02 sign in with a wrong password", async ({ page, userA }) => {
  await test.step("1", async () => {
    await page.goto("/#/signin");
    await submitSignIn(page, userA.name, `wrong-${userA.password}`);
    // only the message, without the code of the error such as "[permission_denied] forbidden: "
    await check.ui(() =>
      expect(page.locator("#notistack-snackbar").filter({ hasText: signInError }).first()).toHaveText(signInError),
    );
    await check.access(() => expectSignInPage(page));
  });
});

test("AUTH-05 sign out", async ({ page, userA }) => {
  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await clickUserMenu(page, "Sign out");
    await check.access(() => expectSignInPage(page));
  });
  await test.step("3", async () => {
    await page.goto("/#/workspace");
    await check.access(() => expectSignInPage(page));
  });
  await test.step("4", async () => {
    await page.goBack();
    await page.reload();
    await check.access(() => expectSignInPage(page));
  });
});

test("AUTH-06 workspace URL is denied after signing out", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "auth06");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    await signIn(page, userA);
    await check.access(() => expectWhoami(page, url, { user: userA.name }));
  });
  await test.step("2", async () => {
    await page.goto("/");
    await expectWorkspacePage(page);
    await signOut(page);
  });
  await test.step("3", async () => {
    await page.goto(url);
    await check.access(() => expect(page).toHaveURL(/\/\/dashboard\..*#\/signin/));
    await check.access(() => expect(page.locator("body")).not.toContainText(whoami.marker));
  });
});

test("AUTH-14 sign in from a workspace URL returns to the workspace", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "auth14");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    await page.goto(url);
    await check.access(() => expect(page).toHaveURL(/\/\/dashboard\..*#\/signin\?redirect_to=/));
  });
  await test.step("2", async () => {
    await submitSignIn(page, userA.name, userA.password);
    await check.access(async () => {
      await expect(page).toHaveURL(url);
      await expect(page.locator("body")).toContainText(whoami.user(userA.name));
    });
  });
});

test("AUTH-15 sign in does not redirect to another domain", async ({ page, userA }) => {
  const evil = "https://evil.test/";
  let requested = false;
  await page.route(`${evil}**`, (route) => {
    requested = true;
    return route.fulfill({ body: "evil" });
  });

  await test.step("1", async () => {
    await page.goto(`/#/signin?redirect_to=${encodeURIComponent(evil)}`);
    const login = page.waitForResponse(/Login$/);
    await submitSignIn(page, userA.name, userA.password);
    await check.access(async () => expect((await login).ok()).toBe(true));
    // the sign in succeeds, and the page ignores the redirect URL with a message
    // the notification first, which disappears after a while
    await check.ui(async () => {
      await expectNotification(page, "The redirect URL is not allowed");
      await expectWorkspacePage(page);
    });
    await check.access(() => expect(requested).toBe(false));
  });
});

test("AUTH-03 sign in as a user who does not exist", async ({ page, users }) => {
  await test.step("1", async () => {
    await page.goto("/#/signin");
    await submitSignIn(page, users.newName("nouser"), "password-of-nobody");
    await check.ui(() => expectNotification(page, signInError));
    await check.access(() => expectSignInPage(page));
  });
});

test("AUTH-07 sign in returns to the page opened before", async ({ page, userA }) => {
  await test.step("1", async () => {
    await page.goto("/#/event");
    await check.access(() => expectSignInPage(page));
  });
  await test.step("2", async () => {
    await submitSignIn(page, userA.name, userA.password);
    await check.ui(async () => {
      await expect(page).toHaveURL(/#\/event/);
      await expect(page.getByRole("heading", { name: "Events" })).toBeVisible();
    });
  });
});

test("AUTH-09 reload keeps the session", async ({ page, userA }) => {
  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await page.reload();
    await check.access(() => expectWorkspacePage(page));
  });
});

/** fill and submit the password change dialog */
async function changePassword(page: Page, current: string, newPassword: string, confirm = newPassword) {
  const dialog = page.getByRole("dialog").filter({ hasText: "Change Password" });
  await dialog.getByLabel("Current password").fill(current);
  await dialog.getByLabel("New password").fill(newPassword);
  await dialog.getByLabel("Confirm password").fill(confirm);
  await dialog.getByRole("button", { name: "Change Password" }).click();
}

/** sign in from the sign in page, without checking the result */
async function trySignIn(page: Page, name: string, password: string) {
  await page.goto("/#/signin");
  await page.reload();
  await submitSignIn(page, name, password);
}

test("AUTH-10 user with the default password is asked to change it", async ({ page, users }) => {
  const user = users.createWithDefaultPassword("default");
  const newPassword = `new-${user.password}`;
  const dialog = page.getByRole("dialog").filter({ hasText: "Change Password" });

  await test.step("1", async () => {
    await page.goto("/#/signin");
    await submitSignIn(page, user.name, user.password);
    await check.ui(() => expect(dialog).toBeVisible());
  });
  await test.step("2", async () => {
    await changePassword(page, user.password, newPassword);
    await check.ui(() => expect(dialog).toBeHidden());
  });
  await test.step("3", async () => {
    await signOut(page);
    await trySignIn(page, user.name, user.password);
    await check.access(() => expectNotification(page, signInError));
  });
  await test.step("4", async () => {
    await trySignIn(page, user.name, newPassword);
    await check.access(() => expectWorkspacePage(page));
  });
});

test("AUTH-11 change the password", async ({ page, users }) => {
  const user = users.create("passwd");
  const newPassword = `new-${user.password}`;

  await test.step("1", async () => {
    await signIn(page, user);
    await clickUserMenu(page, "Change Password...");
    await changePassword(page, user.password, newPassword);
    await check.ui(() => expect(page.getByRole("dialog")).toBeHidden());
  });
  await test.step("2", async () => {
    await signOut(page);
    await trySignIn(page, user.name, user.password);
    await check.access(() => expectNotification(page, signInError));
  });
  await test.step("3", async () => {
    await trySignIn(page, user.name, newPassword);
    await check.access(() => expectWorkspacePage(page));
  });
});

test("AUTH-13 change the password with a wrong current password", async ({ page, users }) => {
  const user = users.create("passwd");
  const newPassword = `new-${user.password}`;

  await test.step("1", async () => {
    await signIn(page, user);
    await clickUserMenu(page, "Change Password...");
    await changePassword(page, `wrong-${user.password}`, newPassword);
    await check.ui(() => expectNotification(page, signInError));
    await check.ui(() => expect(page.getByRole("dialog").filter({ hasText: "Change Password" })).toBeVisible());
  });
  await test.step("2", async () => {
    await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();
    await signOut(page);
    await trySignIn(page, user.name, newPassword);
    await check.access(() => expectNotification(page, signInError));
  });
  await test.step("3", async () => {
    await trySignIn(page, user.name, user.password);
    await check.access(() => expectWorkspacePage(page));
  });
});

test("AUTH-16 change the display name", async ({ page, users }) => {
  const user = users.create("dname");

  await test.step("1", () => signIn(page, user));
  await test.step("2", async () => {
    await clickUserMenu(page, "Change DisplayName...");
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("User Name").fill("E2E Display Name");
    await dialog.getByRole("button", { name: "Update" }).click();
    await check.ui(async () => {
      await expect(dialog).toBeHidden();
      await openUserMenu(page);
      await expect(page.getByRole("menu")).toContainText("E2E Display Name");
    });
    await check.cluster(() =>
      expect.poll(() => getUser(user.name)?.spec?.displayName, { timeout: 30 * 1000 }).toBe("E2E Display Name")
    );
  });
});
