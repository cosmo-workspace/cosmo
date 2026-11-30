import { BrowserContext } from "@playwright/test";
import path from "node:path";
import { expect, test } from "../../fixtures";
import { check } from "../../lib/check";
import {
  Account,
  Workspace,
  createUser,
  createWorkspace,
  deleteUser,
  existsInUserNamespace,
  stopWorkspace,
  upsertNetworkRule,
  waitRunning,
  waitStopped,
  waitURL,
  workspaceOf,
  workspacePhase,
} from "../../lib/cosmoctl";
import { dashboardURL, userPrefix } from "../../lib/env";
import { waitRouted } from "../../lib/http";
import { run } from "../../lib/kube";
import {
  clickWorkspaceMenu,
  createWorkspaceFromDialog,
  expectStatus,
  expectWhoami,
  expectWorkspacePage,
  signIn,
  workspaceCard,
} from "../../lib/ui";

// The data is prepared with the release installed by `make test-upgrade`,
// then COSMO is upgraded to the local source in beforeAll.
test.describe.configure({ mode: "serial" });
test.skip(process.env.E2E_INSTALL !== "upgrade", "needs the release of COSMO installed: make test-upgrade");

let running: Workspace;
let stopped: Workspace;
let publicURL: string;
let sharedURL: string;
let addonUser: Account;
/** a browser context signed in before the upgrade */
let signedIn: BrowserContext;

test.beforeAll(async ({ userA, userB, runId, browser }) => {
  // with the old version
  running = createWorkspace(userA.name, "upg-running");
  await waitRunning(running);
  upsertNetworkRule(running, 8081, { hostPrefix: "pub", public: true });
  upsertNetworkRule(running, 8081, { hostPrefix: "shared", shareWith: [userB.name] });
  publicURL = await waitURL(running, /^https:\/\/pub-/);
  sharedURL = await waitURL(running, /^https:\/\/shared-/);
  await waitRouted(publicURL);
  await waitRouted(sharedURL);

  stopped = createWorkspace(userA.name, "upg-stopped");
  await waitRunning(stopped);
  stopWorkspace(stopped);
  await waitStopped(stopped);

  addonUser = createUser(`${userPrefix}${runId}-addon`, { addons: ["e2e-addon"] });
  await expect.poll(() => existsInUserNamespace(addonUser.name, "configmap", "e2e-addon")).toBe(true);

  signedIn = await browser.newContext({ baseURL: dashboardURL, ignoreHTTPSErrors: true });
  await signIn(await signedIn.newPage(), userA);

  // upgrade to the local source (the images are built by `make test-upgrade`)
  run("make", ["-C", path.join(__dirname, "..", ".."), "install"]);
});

test.afterAll(async () => {
  await signedIn?.close();
  if (addonUser) deleteUser(addonUser.name);
});

test("UPG-01 data of the old version remains after the upgrade", async ({ page, userA, userB, newContext }) => {
  await test.step("1", async () => {
    await check.cluster(() => {
      expect(workspacePhase(running)).toBe("Running");
      expect(workspacePhase(stopped)).toBe("Stopped");
    });
    await check.cluster(() => expect(existsInUserNamespace(addonUser.name, "configmap", "e2e-addon")).toBe(true));
  });
  await test.step("2", async () => {
    await signIn(page, userA);
    await check.ui(async () => {
      await expectStatus(page, running.name, "Running");
      await expectStatus(page, stopped.name, "Stopped");
    });
    const mainURL = await waitURL(running, /^https:\/\/main-/);
    await check.access(() => expectWhoami(page, mainURL, { name: "main", user: userA.name }));
  });
  await test.step("3", async () => {
    const anonymous = await (await newContext()).newPage();
    await check.access(() => expectWhoami(anonymous, publicURL, { name: "sub" }));
  });
  await test.step("4", async () => {
    const pageB = await (await newContext()).newPage();
    await signIn(pageB, userB);
    await check.access(() => expectWhoami(pageB, sharedURL, { name: "sub" }));
  });
});

test("UPG-02 session of the old version after the upgrade", async () => {
  await test.step("1", async () => {
    const page = await signedIn.newPage();
    await page.goto("/");
    await check.access(() => expectWorkspacePage(page));
    await check.ui(() => expect(workspaceCard(page, running.name)).toBeVisible());
  });
});

test("UPG-03 start and create workspaces after the upgrade", async ({ page, userA }) => {
  await test.step("1", async () => {
    await signIn(page, userA);
    await clickWorkspaceMenu(page, stopped.name, "Start workspace...");
    await page.getByRole("dialog").getByRole("button", { name: "Start" }).click();
    await check.ui(() => expectStatus(page, stopped.name, "Running"));
    await check.cluster(() => waitRunning(stopped));
  });
  await test.step("2", async () => {
    await createWorkspaceFromDialog(page, "upg-new", "e2e-whoami");
    await check.ui(() => expectStatus(page, "upg-new", "Running"));
    await check.cluster(() => waitRunning(workspaceOf(userA.name, "upg-new")));
  });
});
