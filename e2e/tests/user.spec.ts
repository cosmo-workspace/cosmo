import { Page } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import {
  configMapValue,
  dashboardCan,
  existsInUserNamespace,
  getUser,
  getUserRoles,
  setWorkspaceDeletePolicy,
  userNamespace,
  workspaceExists,
} from "../lib/cosmoctl";
import {
  clickUserRowMenu,
  expectNotification,
  searchUser,
  signIn,
  signInError,
  submitSignIn,
  toggleRole,
  userRow,
} from "../lib/ui";

/**
 * Create a user from the users page, and return the default password if shown.
 * The default password is kept only in memory.
 */
async function createUserFromDialog(
  page: Page,
  name: string,
  opts: { customRoles?: string[]; addons?: string[] } = {}
): Promise<string | undefined> {
  await page.goto("/#/user");
  await page.getByRole("button", { name: "Add new user" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("User ID").fill(name);
  for (const role of opts.customRoles ?? []) {
    await dialog.getByText("Add Custom Role").locator("..").getByRole("button").click();
    const input = dialog.getByLabel("Custom Role", { exact: true });
    await input.fill(role);
    await input.locator("..").getByRole("button").click();
  }
  for (const addon of opts.addons ?? []) {
    // the accessible name of the checkbox is the tooltip, so click the label
    await dialog.getByText(addon, { exact: true }).click();
  }
  await dialog.getByRole("button", { name: "Confirm" }).click();
  await page.getByRole("dialog").filter({ hasText: "Create?" }).getByRole("button", { name: "Create" }).click();

  const passwordDialog = page.getByRole("dialog").filter({ hasText: "Default Password" });
  await expect(passwordDialog.or(userRow(page, name))).toBeVisible();
  if (!(await passwordDialog.isVisible())) return undefined;
  const password = await passwordDialog.getByLabel("Default Password").inputValue();
  await passwordDialog.getByRole("button", { name: "OK" }).click();
  return password;
}

test("USER-01 create a user with password authentication", async ({ page, admin, users, newContext }) => {
  const name = users.newName("user01");
  users.track(name);
  let password: string | undefined;

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    password = await createUserFromDialog(page, name);
    await check.ui(() => expect(password).toBeTruthy());
    await check.ui(() => searchUser(page, name));
  });
  await test.step("3", async () => {
    // the new user is asked to change the default password (AUTH-10)
    const pageN = await (await newContext()).newPage();
    await pageN.goto("/#/signin");
    await submitSignIn(pageN, name, password!);
    await check.access(() => expect(pageN.getByRole("dialog").filter({ hasText: "Change Password" })).toBeVisible());
  });
});

test("USER-02 create a user with roles and addons", async ({ page, admin, users }) => {
  const name = users.newName("user02");
  users.track(name);

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await createUserFromDialog(page, name, { customRoles: ["e2e-role"], addons: ["e2e-addon"] });
    await check.cluster(() => expect.poll(() => getUserRoles(name)).toEqual(["e2e-role"]));
    await check.cluster(() =>
      expect.poll(() => existsInUserNamespace(name, "configmap", "e2e-addon"), { timeout: 60 * 1000 }).toBe(true)
    );
  });
});

test("USER-03 create a user with a name already used", async ({ page, admin, users }) => {
  const user = users.create("user03");
  const before = getUser(user.name);

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await page.goto("/#/user");
    await page.getByRole("button", { name: "Add new user" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("User ID").fill(user.name);
    // another display name, so that an overwrite of the user would change it
    await dialog.getByLabel("Display Name (optional)").fill("E2E Overwritten");
    await dialog.getByRole("button", { name: "Confirm" }).click();
    await page.getByRole("dialog").filter({ hasText: "Create?" }).getByRole("button", { name: "Create" }).click();
    await check.ui(() => expectNotification(page, `"${user.name}" already exists`));
    await check.cluster(() => {
      const after = getUser(user.name);
      expect(after?.metadata?.uid).toBe(before?.metadata?.uid);
      expect(after?.spec).toEqual(before?.spec);
      expect(after?.spec?.displayName).not.toBe("E2E Overwritten");
    });
  });
});

test("USER-05 change the display name of a user", async ({ page, admin, users }) => {
  const user = users.create("user05");

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await clickUserRowMenu(page, user.name, "Change DisplayName...");
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("User Name").fill("E2E Changed Name");
    await dialog.getByRole("button", { name: "Update" }).click();
    await check.ui(async () => {
      await expect(dialog).toBeHidden();
      await expect(userRow(page, user.name)).toContainText("E2E Changed Name");
    });
    await check.cluster(() => expect(getUser(user.name)?.spec?.displayName).toBe("E2E Changed Name"));
  });
});

test("USER-06 give and remove the cosmo-admin role", async ({ page, admin, users, newContext }) => {
  const user = users.create("user06");
  const pageU = await (await newContext()).newPage();

  const hasUsersMenu = async () => {
    await pageU.goto("/#/workspace");
    await pageU.reload();
    await pageU.getByTestId("MenuIcon").click();
    await expect(pageU.getByRole("menuitem", { name: "Workspaces" })).toBeVisible();
    const visible = await pageU.getByRole("menuitem", { name: "Users" }).isVisible();
    await pageU.keyboard.press("Escape");
    return visible;
  };

  await test.step("1", async () => {
    await signIn(page, admin);
    await toggleRole(page, user.name, "cosmo-admin");
    await check.cluster(() => expect.poll(() => getUserRoles(user.name)).toEqual(["cosmo-admin"]));
    await check.ui(() => expect(userRow(page, user.name)).toContainText("cosmo-admin"));
  });
  await test.step("2", async () => {
    await signIn(pageU, user);
    const visible = await hasUsersMenu();
    await check.ui(() => expect(visible).toBe(true));
  });
  await test.step("3", async () => {
    await toggleRole(page, user.name, "cosmo-admin");
    await check.cluster(() => expect.poll(() => getUserRoles(user.name)).toEqual([]));
  });
  await test.step("4", async () => {
    const visible = await hasUsersMenu();
    await check.ui(() => expect(visible).toBe(false));
  });
});

test("USER-07 give a custom role", async ({ page, admin, users }) => {
  const user = users.create("user07");

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await toggleRole(page, user.name, "e2e-custom-role");
    await check.ui(() => expect(userRow(page, user.name)).toContainText("e2e-custom-role"));
    await check.cluster(() => expect(getUserRoles(user.name)).toEqual(["e2e-custom-role"]));
  });
});

test("USER-08 add and remove an addon", async ({ page, admin, users }) => {
  const user = users.create("user08");

  const toggleAddon = async () => {
    await clickUserRowMenu(page, user.name, "Change Addons...");
    const dialog = page.getByRole("dialog");
    // the accessible name of the checkbox is the tooltip, so click the label
    await dialog.getByText("e2e-addon", { exact: true }).click();
    await dialog.getByRole("button", { name: "Update" }).click();
    await expect(dialog).toBeHidden();
  };

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await toggleAddon();
    await check.ui(() => expect(userRow(page, user.name)).toContainText("e2e-addon"));
    await check.cluster(() =>
      expect.poll(() => existsInUserNamespace(user.name, "configmap", "e2e-addon"), { timeout: 60 * 1000 }).toBe(true)
    );
  });
  await test.step("3", async () => {
    await toggleAddon();
    await check.cluster(() =>
      expect.poll(() => existsInUserNamespace(user.name, "configmap", "e2e-addon"), { timeout: 60 * 1000 }).toBe(false)
    );
  });
});

test("USER-09 delete a user who has a workspace", async ({ page, admin, users, workspaces, newContext }) => {
  const user = users.create("user09");
  const ws = await workspaces.create(user, "user09", { running: false });

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await clickUserRowMenu(page, user.name, "Remove User...");
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("checkbox").check();
    await dialog.getByRole("button", { name: "Delete" }).click();
    await check.ui(() => expect(userRow(page, user.name)).toHaveCount(0));
    await check.cluster(() => expect.poll(() => getUser(user.name), { timeout: 60 * 1000 }).toBeUndefined());
    await check.cluster(() => expect.poll(() => workspaceExists(ws), { timeout: 2 * 60 * 1000 }).toBe(false));
  });
  await test.step("3", async () => {
    const pageU = await (await newContext()).newPage();
    await pageU.goto("/#/signin");
    await submitSignIn(pageU, user.name, user.password);
    await check.access(() => expectNotification(pageU, signInError));
  });
});

test("USER-10 protect a user with the delete policy", async ({ page, admin, users }) => {
  const user = users.create("user10");

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await clickUserRowMenu(page, user.name, "Manage Delete Policy...");
    const dialog = page.getByRole("dialog");
    // the accessible name of the radio is the tooltip, so click the label
    await dialog.getByText("Keep", { exact: true }).click();
    await dialog.getByRole("button", { name: "Update" }).click();
    await check.ui(() => expect(dialog).toBeHidden());
    // the column of the delete policy is hidden by default
    await check.cluster(() =>
      expect
        .poll(() => getUser(user.name)?.metadata?.annotations?.["cosmo-workspace.github.io/delete-policy"])
        .toBe("keep")
    );
  });
  await test.step("3", async () => {
    await userRow(page, user.name).getByTestId("MoreVertIcon").click();
    await check.ui(() => expect(page.getByRole("menuitem", { name: "Remove User..." })).toBeDisabled());
  });
});

test("USER-12 default addon is applied to a new user", async ({ page, admin, users }) => {
  const name = users.newName("user12");
  users.track(name);

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await createUserFromDialog(page, name);
    await check.cluster(() =>
      expect
        .poll(() => existsInUserNamespace(name, "configmap", "e2e-default-addon"), { timeout: 60 * 1000 })
        .toBe(true)
    );
    await check.ui(async () => {
      await searchUser(page, name);
      await expect(userRow(page, name)).toContainText("e2e-default-addon");
    });
  });
});

test("USER-13 user information dialog", async ({ page, admin, users, workspaces }) => {
  const user = users.create("user13", { addons: ["e2e-addon"] });
  const ws = await workspaces.create(user, "user13", { running: false });
  const dialog = page.getByRole("dialog").filter({ hasText: user.name });

  await test.step("1", async () => {
    await signIn(page, admin);
    await searchUser(page, user.name);
    await userRow(page, user.name).dblclick();
    await check.ui(() => expect(dialog).toContainText("kind: User"));
  });
  await test.step("2", async () => {
    await dialog.getByRole("tab", { name: "Addons" }).click();
    await check.ui(() => expect(dialog).toContainText("e2e-addon"));
  });
  await test.step("3", async () => {
    await dialog.getByRole("tab", { name: "Workspaces" }).click();
    await check.ui(() => expect(dialog).toContainText(ws.name));
  });
});

test("USER-14 add an addon with a variable", async ({ page, admin, users }) => {
  const user = users.create("user14");

  await test.step("1", () => signIn(page, admin));
  await test.step("2", async () => {
    await clickUserRowMenu(page, user.name, "Change Addons...");
    const dialog = page.getByRole("dialog");
    await dialog.getByText("e2e-addon-vars", { exact: true }).click();
    await dialog.getByLabel("E2E_VALUE").fill("e2e-value");
    await dialog.getByRole("button", { name: "Update" }).click();
    await check.ui(() => expect(dialog).toBeHidden());
    await check.cluster(() =>
      expect
        .poll(() => configMapValue(user.name, "e2e-addon-vars", "value"), { timeout: 60 * 1000 })
        .toBe("e2e-value")
    );
  });
});

test("USER-15 delete a user who has a protected workspace", async ({ page, admin, users, workspaces }) => {
  const user = users.create("user15");
  const ws = await workspaces.create(user, "user15", { running: false });
  setWorkspaceDeletePolicy(ws, "keep");

  await test.step("1", () => signIn(page, admin));
  const dialog = page.getByRole("dialog");
  await test.step("2", async () => {
    await clickUserRowMenu(page, user.name, "Remove User...");
    await check.ui(() =>
      expect(dialog.getByRole("alert")).toContainText(
        `The workspaces of the user are deleted too, even the ones with the delete policy keep: ${ws.name}.`
      )
    );
  });
  await test.step("3", async () => {
    await dialog.getByRole("checkbox").check();
    await dialog.getByRole("button", { name: "Delete" }).click();
    await check.ui(() => expectNotification(page, "Successfully deleted"));
    await check.cluster(() => expect.poll(() => getUser(user.name), { timeout: 60 * 1000 }).toBeUndefined());
    // the delete policy of a workspace does not protect it from the deletion of its user (#906)
    await check.cluster(() => expect.poll(() => workspaceExists(ws), { timeout: 2 * 60 * 1000 }).toBe(false));
  });
});

test("USER-17 the dashboard can use only the secrets of the users", async ({ users }) => {
  const user = users.create("user17");
  const ns = userNamespace(user.name);
  const secrets = ["secrets/password", "secrets/cosmo-user-creds"];
  const userSecrets = (namespace: string) => [
    ...secrets.flatMap((s) => ["get", "update"].map((v) => `${v} ${s}: ${dashboardCan(v, s, namespace)}`)),
    `create secrets: ${dashboardCan("create", "secrets", namespace)}`,
  ];
  const allowed = (value: boolean) => [
    ...secrets.flatMap((s) => ["get", "update"].map((v) => `${v} ${s}: ${value}`)),
    `create secrets: ${value}`,
  ];

  await test.step("1", async () => {
    // the controller-manager creates the RoleBinding after the user
    await check.cluster(() => expect.poll(() => userSecrets(ns), { timeout: 30 * 1000 }).toEqual(allowed(true)));
    await check.cluster(() => {
      expect(["get", "update"].map((v) => dashboardCan(v, "secrets/other", ns))).toEqual([false, false]);
      expect(userSecrets("cosmo-system")).toEqual(allowed(false));
      expect(dashboardCan("list", "secrets")).toBe(false);
    });
  });
  await test.step("2", async () => {
    const writes = ["create", "update", "delete"];
    const can = (resources: string[], verbs: string[], namespace?: string) =>
      resources.flatMap((r) => verbs.map((v) => `${v} ${r}: ${dashboardCan(v, r, namespace)}`));
    const cannot = (resources: string[], verbs: string[]) =>
      resources.flatMap((r) => verbs.map((v) => `${v} ${r}: false`));

    await check.cluster(() => {
      // the full names, to pin the API groups
      const rbac = ["namespaces", "roles.rbac.authorization.k8s.io", "rolebindings.rbac.authorization.k8s.io"];
      const bind = ["roles.rbac.authorization.k8s.io", "clusterroles.rbac.authorization.k8s.io"];
      expect(can(rbac, writes, ns)).toEqual(cannot(rbac, writes));
      expect(can(rbac, writes)).toEqual(cannot(rbac, writes));
      expect(can(bind, ["bind"], ns)).toEqual(cannot(bind, ["bind"]));
      expect(can(bind, ["bind"])).toEqual(cannot(bind, ["bind"]));
    });
    await check.cluster(() => {
      const templates = ["instances", "templates", "clusterinstances", "clustertemplates"].map(
        (r) => `${r}.cosmo-workspace.github.io`
      );
      expect(can(templates, writes)).toEqual(cannot(templates, writes));
      const used = ["users", "workspaces"].map((r) => `${r}.cosmo-workspace.github.io`);
      expect(can(used, writes)).toEqual(used.flatMap((r) => writes.map((v) => `${v} ${r}: true`)));
      expect(can(used, ["patch"])).toEqual(cannot(used, ["patch"]));
    });
  });
});
