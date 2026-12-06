import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import { Workspace, deleteWorkspacePods, userNamespace, waitRunning, waitStopped, waitURL } from "../lib/cosmoctl";
import { kubectl, restartDeployment, waitLeader } from "../lib/kube";
import {
  clickWorkspaceMenu,
  expectStatus,
  expectWhoami,
  expectWorkspacePage,
  signIn,
  workspaceCard,
} from "../lib/ui";

// these tests restart the components of COSMO, so run them one by one after the other tests
test.describe.configure({ mode: "serial" });

test("RES-01 restart the dashboard", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "res01");

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    restartDeployment("cosmo-dashboard");
    await check.access(() =>
      expect(async () => {
        await page.reload();
        await expectWorkspacePage(page);
      }).toPass({ timeout: 60 * 1000 })
    );
    // Right after the restart, a request can still go to the old pod, which is stopping, and the page reads the list
    // again only after 30 seconds: reload until the workspace is listed.
    await check.ui(() =>
      expect(async () => {
        try {
          await expect(workspaceCard(page, ws.name)).toBeVisible({ timeout: 5 * 1000 });
        } catch (e) {
          await page.reload();
          throw e;
        }
      }).toPass({ timeout: 60 * 1000 })
    );
  });
});

test("RES-02 restart the controller-manager", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "res02");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    await signIn(page, userA);
    await check.access(() => expectWhoami(page, url, { name: "main" }));
  });
  await test.step("2", async () => {
    restartDeployment("cosmo-controller-manager");
    await check.access(() => expectWhoami(page, url, { name: "main" }));
  });
  await test.step("3", async () => {
    // the old controller-manager releases the leader lease when it stops, so the new one gets it at once (it tries
    // every 2 to 4 seconds) instead of after the lease expires (15 seconds). The old pod is gone (restartDeployment).
    await check.cluster(() => waitLeader(10));
    await page.goto("/");
    await clickWorkspaceMenu(page, ws.name, "Stop workspace...");
    await page.getByRole("dialog").getByRole("button", { name: "Stop" }).click();
    await check.ui(() => expectStatus(page, ws.name, "Stopped"));
    await check.cluster(() => waitStopped(ws));
  });
  await test.step("4", async () => {
    await clickWorkspaceMenu(page, ws.name, "Start workspace...");
    await page.getByRole("dialog").getByRole("button", { name: "Start" }).click();
    await check.ui(() => expectStatus(page, ws.name, "Running"));
    await check.cluster(() => waitRunning(ws));
  });
});

test("RES-03 restart Traefik", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "res03");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    await signIn(page, userA);
    await check.access(() => expectWhoami(page, url, { user: userA.name }));
  });
  await test.step("2", async () => {
    restartDeployment("cosmo-traefik");
    // the same session works after the restart
    await check.access(() => expectWhoami(page, url, { user: userA.name }));
  });
});

/** the pods of the workspace: their UIDs, and whether they are ready */
function podsOf(ws: Workspace): { uid: string; ready: boolean }[] {
  const pods = JSON.parse(
    kubectl(["get", "pod", "-n", userNamespace(ws.owner), "-l", `cosmo-workspace.github.io/instance=${ws.name}`, "-o", "json"])
  );
  return pods.items.map((p: any) => ({
    uid: p.metadata.uid,
    ready: !p.metadata.deletionTimestamp && p.status?.conditions?.some((c: any) => c.type === "Ready" && c.status === "True"),
  }));
}

test("RES-04 delete the pod of a workspace", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "res04");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    const oldPods = podsOf(ws).map((p) => p.uid);
    deleteWorkspacePods(ws);
    await check.cluster(async () => {
      // another pod than the deleted one is ready
      await expect
        .poll(() => podsOf(ws).some((p) => !oldPods.includes(p.uid) && p.ready), { timeout: 3 * 60 * 1000 })
        .toBe(true);
      await waitRunning(ws);
    });
    await check.ui(() => expectStatus(page, ws.name, "Running"));
    await check.access(() => expectWhoami(page, url, { name: "main" }));
  });
});
