import { Page } from "@playwright/test";
import { statusOf } from "../lib/http";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import {
  Workspace,
  getUser,
  stopWorkspace,
  upsertNetworkRule,
  userNamespace,
  workspacePhase,
  waitRunning,
  waitStopped,
  waitURL,
  workspaceDeletePolicy,
  workspaceExists,
  waitMainURL,
  workspaceOf,
} from "../lib/cosmoctl";
import { kubectl } from "../lib/kube";
import {
  clickWorkspaceMenu,
  createWorkspaceFromDialog,
  expectNotification,
  expectStatus,
  openWorkspaceMenu,
  expectWhoami,
  signIn,
  whoami,
  workspaceCard,
} from "../lib/ui";

/** the Workspace resource, read with kubectl */
function workspaceResource(ws: Workspace): any {
  return JSON.parse(kubectl(["get", "workspace", "-n", userNamespace(ws.owner), ws.name, "-o", "json"]));
}

test("WS-01 create a workspace", async ({ page, userA, workspaces }) => {
  const ws = workspaceOf(userA.name, "ws01");

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await createWorkspaceFromDialog(page, ws.name, "e2e-whoami");
    // delete it after the test
    workspaces.track(ws);
    await check.ui(() => expectStatus(page, ws.name, "Running"));
    await check.cluster(() => expect(workspaceResource(ws).spec.template.name).toBe("e2e-whoami"));
    await check.access(async () => {
      await waitRunning(ws);
      await expectWhoami(page, await waitURL(ws, /^https:\/\/main-/), { name: "main" });
    });
  });
});

test("WS-02 open the main URL as the owner", async ({ page, userA, workspaces }) => {
  await workspaces.create(userA, "ws02");
  let url = "";

  await test.step("1", async () => {
    await signIn(page, userA);
    url = await check.ui(async () => {
      const link = workspaceCard(page, "ws02").getByRole("link", { name: "ws02", exact: true });
      await expect(link).toHaveAttribute("href", /^https:\/\/main-/);
      return (await link.getAttribute("href"))!;
    });
  });
  await test.step("2", () => check.access(() => expectWhoami(page, url, { name: "main", user: userA.name })));
});

test("WS-03 stop a workspace", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws03");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await clickWorkspaceMenu(page, ws.name, "Stop workspace...");
    await page.getByRole("dialog").getByRole("button", { name: "Stop" }).click();
    await check.ui(() => expectStatus(page, ws.name, "Stopped"));
    await check.cluster(() => waitStopped(ws));
    await check.access(() =>
      expect(async () => {
        await page.goto(url);
        await expect(page.locator("body")).not.toContainText(whoami.marker, { timeout: 1000 });
      }).toPass({ timeout: 60 * 1000 })
    );
  });
});

test("WS-04 start a stopped workspace", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws04");
  const url = await waitURL(ws, /^https:\/\/main-/);
  stopWorkspace(ws);
  await waitStopped(ws);

  await test.step("1", async () => {
    await signIn(page, userA);
    await check.ui(() => expectStatus(page, ws.name, "Stopped"));
  });
  await test.step("2", async () => {
    await clickWorkspaceMenu(page, ws.name, "Start workspace...");
    await page.getByRole("dialog").getByRole("button", { name: "Start" }).click();
    await check.ui(() => expectStatus(page, ws.name, "Running"));
    await check.access(() => expectWhoami(page, url, { name: "main", user: userA.name }));
  });
});

test("WS-05 delete a workspace", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws05");

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await clickWorkspaceMenu(page, ws.name, "Remove workspace...");
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("checkbox").check();
    await dialog.getByRole("button", { name: "Delete" }).click();
    await check.ui(() => expect(workspaceCard(page, ws.name)).toHaveCount(0, { timeout: 60 * 1000 }));
    await check.cluster(() => expect.poll(() => workspaceExists(ws), { timeout: 60 * 1000 }).toBe(false));
  });
});

test("WS-06 create a workspace with a name already used", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws06", { running: false });
  const uid = workspaceResource(ws).metadata.uid;

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    // another template, so that an overwrite of the workspace would change it
    await createWorkspaceFromDialog(page, ws.name, "e2e-whoami-vars");
    await check.ui(async () => {
      await expectNotification(page, `"${ws.name}" already exists`);
      await expect(workspaceCard(page, ws.name)).toHaveCount(1);
    });
    await check.cluster(() => {
      const resource = workspaceResource(ws);
      expect(resource.metadata.uid).toBe(uid);
      expect(resource.spec.template.name).toBe("e2e-whoami");
    });
  });
});

test("WS-08 create a workspace with a variable", async ({ page, userA, workspaces }) => {
  const ws = workspaceOf(userA.name, "ws08");
  const dialog = page.getByRole("dialog");

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await page.getByRole("button", { name: "Create Workspace" }).click();
    await dialog.getByLabel("Workspace Name").fill(ws.name);
    await dialog.getByRole("combobox", { name: "Template" }).click();
    await page.getByRole("option", { name: "e2e-whoami-vars", exact: true }).click();
    await check.ui(() => expect(dialog.getByLabel("E2E_NAME")).toHaveValue("e2e-default-name"));
  });
  await test.step("3", async () => {
    await dialog.getByLabel("E2E_NAME").fill("e2e-custom-name");
    await dialog.getByRole("button", { name: "Create" }).click();
    workspaces.track(ws);
    await check.ui(() => expectStatus(page, ws.name, "Running"));
    await check.access(async () => {
      await waitRunning(ws);
      await expectWhoami(page, await waitURL(ws, /^https:\/\/main-/), { text: "Name: e2e-custom-name" });
    });
  });
});

async function changeDeletePolicy(page: Page, wsName: string, policy: "Keep" | "Delete") {
  await clickWorkspaceMenu(page, wsName, "Manage Delete Policy...");
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("radio", { name: policy }).check();
  await dialog.getByRole("button", { name: "Update" }).click();
  await expect(dialog).toBeHidden();
}

test("WS-09 protect a workspace with the delete policy", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws09", { running: false });
  const removeItem = page.getByRole("menuitem", { name: "Remove workspace..." });

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await changeDeletePolicy(page, ws.name, "Keep");
    await check.cluster(() => expect.poll(() => workspaceDeletePolicy(ws)).toBe("keep"));
    await openWorkspaceMenu(page, ws.name);
    await check.ui(() => expect(removeItem).toBeDisabled());
    await page.keyboard.press("Escape");
  });
  await test.step("3", async () => {
    await changeDeletePolicy(page, ws.name, "Delete");
    await check.cluster(() => expect.poll(() => workspaceDeletePolicy(ws)).not.toBe("keep"));
    await openWorkspaceMenu(page, ws.name);
    await check.ui(() => expect(removeItem).toBeEnabled());
  });
});

/** make the page see its tab hidden or visible, as when the user switches the tabs of the browser */
async function setTabVisibility(page: Page, state: "hidden" | "visible") {
  await page.evaluate((s) => {
    Object.defineProperty(document, "visibilityState", { configurable: true, get: () => s });
    Object.defineProperty(document, "hidden", { configurable: true, get: () => s === "hidden" });
    document.dispatchEvent(new Event("visibilitychange"));
  }, state);
}

/** the workspaces shared with the user, in the status of the User */
const sharedWorkspaces = (userName: string): { name: string; namespace: string }[] =>
  getUser(userName)?.status?.sharedWorkspaces ?? [];

// the dashboard refreshes the list every 30 seconds while the tab is visible
const refreshInterval = 30 * 1000;

test("WS-10 workspaces stopped outside of the dashboard", async ({ page, userA, userB, workspaces }) => {
  const own = await workspaces.create(userB, "ws10b");
  const shared = await workspaces.create(userA, "ws10a");
  upsertNetworkRule(shared, 8080, { hostPrefix: "main", shareWith: [userB.name] });
  // the dashboard lists the shared workspaces from the status of the user, which the controller-manager updates
  await expect
    .poll(() => sharedWorkspaces(userB.name), { timeout: 60 * 1000 })
    .toContainEqual(expect.objectContaining({ name: shared.name, namespace: userNamespace(shared.owner) }));
  // the clock of the page runs as usual, and the steps move it forward instead of waiting for the refresh
  await page.clock.install();

  await test.step("1", async () => {
    await signIn(page, userB);
    await check.ui(async () => {
      await expect(workspaceCard(page, shared.name).getByText(`shared by ${userA.name}`)).toBeVisible();
      await expectStatus(page, shared.name, "Running");
      await expectStatus(page, own.name, "Running");
    });
  });
  await test.step("2", async () => {
    stopWorkspace(shared);
    await waitStopped(shared);
    await page.clock.fastForward(refreshInterval);
    await check.ui(() => expect(workspaceCard(page, shared.name).getByText("Stopped", { exact: true })).toBeVisible());
  });
  await test.step("3", async () => {
    await setTabVisibility(page, "hidden");
    stopWorkspace(own);
    await waitStopped(own);
    await page.clock.fastForward(refreshInterval + 5 * 1000);
    // a refresh, if any, would take less than this
    await page.waitForTimeout(3 * 1000);
    await check.ui(() => expect(workspaceCard(page, own.name).getByText("Running", { exact: true })).toBeVisible());
  });
  await test.step("4", async () => {
    await setTabVisibility(page, "visible");
    await check.ui(() => expect(workspaceCard(page, own.name).getByText("Stopped", { exact: true })).toBeVisible());
  });
});

/** open a WebSocket to the echo endpoint of whoami from the page, and return the echoed message or the error */
function echoOverWebSocket(page: Page, url: string) {
  const wsURL = new URL("/echo", url.replace(/^https:/, "wss:")).toString();
  return page.evaluate(
    (u) =>
      new Promise<string>((resolve) => {
        const ws = new WebSocket(u);
        ws.onopen = () => ws.send("hello from e2e");
        ws.onmessage = (e) => {
          resolve(`message: ${e.data}`);
          ws.close();
        };
        ws.onerror = () => resolve("error");
        setTimeout(() => resolve("timeout"), 10 * 1000);
      }),
    wsURL
  );
}

test("WS-16 WebSocket to the workspace", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws16");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    await signIn(page, userA);
    await check.access(() => expectWhoami(page, url));
  });
  await test.step("2", async () => {
    const message = await echoOverWebSocket(page, url);
    await check.access(() => expect(message).toBe("message: hello from e2e"));
  });
});

test("WS-17 WebSocket to the workspace without signing in", async ({ userA, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "ws17");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    const anonymous = await (await newContext()).newPage();
    // a page of the same site, to open the WebSocket from
    await anonymous.goto("/#/signin");
    const message = await echoOverWebSocket(anonymous, url);
    await check.access(() => expect(message).toBe("error"));
  });
});

test("WS-11 workspace information dialog", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws11");
  const dialog = page.getByRole("dialog").filter({ hasText: ws.name });

  await test.step("1", async () => {
    await signIn(page, userA);
    // the header of the card, except the link, opens the dialog
    await workspaceCard(page, ws.name).getByText("e2e-whoami", { exact: true }).click();
    await check.ui(() => expect(dialog).toContainText("kind: Workspace"));
  });
  await test.step("2", async () => {
    await dialog.getByRole("tab", { name: "Instance" }).click();
    await check.ui(() => expect(dialog).toContainText("kind: Instance"));
  });
  await test.step("3", async () => {
    await dialog.getByRole("tab", { name: "IngressRoute" }).click();
    await check.ui(() => expect(dialog).toContainText("kind: IngressRoute"));
  });
});

test("WS-13 URL of a stopped workspace", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws13");
  const url = await waitURL(ws, /^https:\/\/main-/);
  stopWorkspace(ws);
  await waitStopped(ws);

  await test.step("1", async () => {
    await signIn(page, userA);
    await check.access(async () => {
      // the route is removed while the workspace is stopped
      await expect.poll(() => statusOf(url), { timeout: 60 * 1000 }).toBe(404);
      const res = await page.goto(url);
      expect(res?.status()).toBe(404);
      await expect(page.locator("body")).toContainText("404 page not found");
    });
  });
});

test("WS-14 stop one of two workspaces", async ({ page, userA, workspaces }) => {
  const ws1 = await workspaces.create(userA, "ws14a");
  const ws2 = await workspaces.create(userA, "ws14b");

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await clickWorkspaceMenu(page, ws1.name, "Stop workspace...");
    await page.getByRole("dialog").getByRole("button", { name: "Stop" }).click();
    await check.ui(() => expectStatus(page, ws1.name, "Stopped"));
    await check.ui(() => expect(workspaceCard(page, ws2.name).getByText("Running", { exact: true })).toBeVisible());
    await check.cluster(() => expect(workspacePhase(ws2)).toBe("Running"));
  });
});

test("WS-15 workspace with warning events", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "ws15", { template: "e2e-broken", running: false });
  const card = workspaceCard(page, ws.name);

  await test.step("1", async () => {
    await signIn(page, userA);
    // a red dot on the status
    await check.ui(() =>
      expect(async () => {
        await page.getByRole("button", { name: "Refresh" }).click();
        await expect(card.locator(".MuiBadge-dot:not(.MuiBadge-invisible)")).toBeVisible({ timeout: 2000 });
      }).toPass({ timeout: 2 * 60 * 1000 })
    );
  });
});

test("WS-18 real workspace: code-server", async ({ page, userA, workspaces }) => {
  // the image of code-server is large, and pulled at the first time
  test.setTimeout(15 * 60 * 1000);
  const ws = await workspaces.create(userA, "ws18", { template: "code-server-example", running: false });
  await waitRunning(ws, 12 * 60 * 1000);
  const url = await waitMainURL(ws);

  await test.step("1", async () => {
    await signIn(page, userA);
    await check.access(() =>
      expect(async () => {
        await page.goto(url);
        await expect(page.locator(".monaco-workbench")).toBeVisible({ timeout: 10 * 1000 });
      }).toPass({ timeout: 2 * 60 * 1000 })
    );
  });
});
