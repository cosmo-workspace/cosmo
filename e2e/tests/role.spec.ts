import { Page } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import {
  getUser,
  getUserRoles,
  waitRunning,
  waitStopped,
  waitURL,
  workspaceExists,
  workspaceOf,
} from "../lib/cosmoctl";
import { statusOf } from "../lib/http";
import {
  clickWorkspaceMenu,
  createWorkspaceFromDialog,
  expectNotification,
  expectStatus,
  expectWhoami,
  expectWorkspacePage,
  signIn,
  toggleRole,
  userRow,
  workspaceCard,
} from "../lib/ui";

/** as admin, switch the user of the workspace page */
async function changeUser(page: Page, userName: string) {
  await page.getByRole("button", { name: "Change User" }).click();
  await page.getByRole("menuitem").filter({ has: page.getByText(userName, { exact: true }) }).click();
  await expect(page.getByRole("button", { name: "Change User" })).toContainText(userName);
}

async function openNavigation(page: Page) {
  await page.getByTestId("MenuIcon").click();
  await expect(page.getByRole("menuitem", { name: "Workspaces" })).toBeVisible();
}

/** the status code of the URL, polled until it matches */
async function expectStatusCode(url: string, status: number) {
  await expect.poll(() => statusOf(url), { timeout: 60 * 1000 }).toBe(status);
}

test("ROLE-01 user without roles cannot open the users page", async ({ page, userA }) => {
  await test.step("1", async () => {
    await signIn(page, userA);
    await openNavigation(page);
    await check.ui(() => expect(page.getByRole("menuitem", { name: "Users" })).toHaveCount(0));
    await page.keyboard.press("Escape");
  });
  await test.step("2", async () => {
    await page.goto("/#/user");
    await check.access(async () => {
      // redirected to the workspace page
      await expect(page).toHaveURL(/#\/workspace/);
      await expectWorkspacePage(page);
    });
  });
});

test("ROLE-02 admin operates workspaces of another user", async ({ page, admin, userA, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "role02");
  const mainURL = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    await signIn(page, admin);
    await changeUser(page, userA.name);
    await check.ui(() => expectStatus(page, ws.name, "Running"));
  });
  await test.step("2", async () => {
    await clickWorkspaceMenu(page, ws.name, "Stop workspace...");
    await page.getByRole("dialog").getByRole("button", { name: "Stop" }).click();
    await check.ui(() => expectStatus(page, ws.name, "Stopped"));
    await check.cluster(() => waitStopped(ws));
    // the route is removed while the workspace is stopped
    await check.access(() => expectStatusCode(mainURL, 404));
  });
  await test.step("3", async () => {
    await clickWorkspaceMenu(page, ws.name, "Start workspace...");
    await page.getByRole("dialog").getByRole("button", { name: "Start" }).click();
    await check.ui(async () => {
      await expectStatus(page, ws.name, "Running");
      await expect(workspaceCard(page, ws.name)).toBeVisible();
    });
    await check.cluster(() => waitRunning(ws));
    await check.access(async () => {
      const pageA = await (await newContext()).newPage();
      await signIn(pageA, userA);
      await expectWhoami(pageA, mainURL, { name: "main" });
    });
  });
});

test("ROLE-06 group admin gives only the roles of the group", async ({ page, groupAdmin, users }) => {
  // a user of this test, as the test changes the roles: the group member of the worker is used by other tests
  const member = users.create("gmember", { roles: ["team-developer"] });

  await test.step("1", () => signIn(page, groupAdmin));
  await test.step("2", async () => {
    await toggleRole(page, member.name, "cosmo-admin");
    await check.ui(async () => {
      await expectNotification(page, "denied to access 'cosmo' group");
      // the dialog stays open after the error
      await expect(page.getByRole("dialog")).toBeVisible();
    });
    await check.cluster(() => expect(getUserRoles(member.name)).toEqual(["team-developer"]));
  });
  await test.step("3", async () => {
    await page.getByRole("dialog").getByRole("button", { name: "Cancel" }).click();
    await toggleRole(page, member.name, "team-viewer");
    await check.cluster(() =>
      expect.poll(() => getUserRoles(member.name).sort()).toEqual(["team-developer", "team-viewer"])
    );
  });
});

test("ROLE-03 admin creates a workspace for another user", async ({ page, admin, userA, workspaces }) => {
  const ws = workspaceOf(userA.name, "role03");

  await test.step("1", async () => {
    await signIn(page, admin);
    await changeUser(page, userA.name);
  });
  await test.step("2", async () => {
    await createWorkspaceFromDialog(page, ws.name, "e2e-whoami");
    workspaces.track(ws);
    await check.ui(() => expectStatus(page, ws.name, "Running"));
    await check.cluster(() => expect(workspaceExists(ws)).toBe(true));
  });
});

test("ROLE-04 admin deletes a workspace of another user", async ({ page, admin, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "role04", { running: false });

  await test.step("1", async () => {
    await signIn(page, admin);
    await changeUser(page, userA.name);
  });
  await test.step("2", async () => {
    await clickWorkspaceMenu(page, ws.name, "Remove workspace...");
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("checkbox").check();
    await dialog.getByRole("button", { name: "Delete" }).click();
    await check.ui(() => expect(workspaceCard(page, ws.name)).toHaveCount(0, { timeout: 60 * 1000 }));
    await check.cluster(() => expect.poll(() => workspaceExists(ws), { timeout: 60 * 1000 }).toBe(false));
  });
});

test("ROLE-05 group admin manages only the users of the group", async ({ page, groupAdmin, groupMember, users }) => {
  const other = users.create("other");

  await test.step("1", async () => {
    await signIn(page, groupAdmin);
    await page.goto("/#/user");
    // the list is filtered by the roles of the group at first. It is paged, so the users are searched.
    await check.ui(async () => {
      await page.getByPlaceholder("Search").fill(groupMember.name);
      await expect(userRow(page, groupMember.name)).toBeVisible();
      await page.getByPlaceholder("Search").fill(other.name);
      await expect(userRow(page, other.name)).toHaveCount(0);
    });
  });
  await test.step("2", async () => {
    // other users are shown without the filter, but cannot be changed
    await page.getByRole("button", { name: "Clear Role Filter" }).click();
    await page.getByPlaceholder("Search").fill(other.name);
    await userRow(page, other.name).getByTestId("MoreVertIcon").click();
    await page.getByRole("menuitem", { name: "Change DisplayName..." }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("User Name").fill("changed by the group admin");
    await dialog.getByRole("button", { name: "Update" }).click();
    await check.ui(() => expectNotification(page, "invalid user authentication"));
    await check.cluster(() => expect(getUser(other.name)?.spec?.displayName).not.toBe("changed by the group admin"));
  });
});

test("ROLE-07 group admin changes the user of the workspace page", async ({ page, groupAdmin, groupMember, userA }) => {
  await test.step("1", async () => {
    await signIn(page, groupAdmin);
    await page.getByRole("button", { name: "Change User" }).click();
    const item = (name: string) => page.getByRole("menuitem").filter({ has: page.getByText(name, { exact: true }) });
    await check.ui(async () => {
      await expect(item(groupMember.name)).toBeVisible();
      await expect(item(groupAdmin.name)).toBeVisible();
      await expect(item(userA.name)).toHaveCount(0);
    });
  });
});

test("ROLE-08 templates page for a user without roles", async ({ page, userA }) => {
  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/template");
    await check.ui(() => expect(page.getByRole("row").filter({ hasText: "e2e-whoami" }).first()).toBeVisible());
  });
  await test.step("2", async () => {
    await page.getByRole("combobox").filter({ hasText: "WorkspaceTemplate" }).click();
    const options = await page.getByRole("option").allInnerTexts();
    await check.ui(() => expect(options.map((o) => o.trim())).toEqual(["WorkspaceTemplate"]));
  });
});
