import { Page } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import { createWorkspace, deleteWorkspace, userNamespace } from "../lib/cosmoctl";
import { kubectl, waitFor } from "../lib/kube";
import { signIn } from "../lib/ui";

/** the rows of the events of the workspace on the events page */
const eventRows = (page: Page, wsName: string) => page.getByRole("row").filter({ hasText: wsName });

test("EVT-04 events of other users are not shown", async ({ page, userA, userB, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "evt04");

  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/event");
    await check.ui(() => expect(eventRows(page, ws.name).first()).toBeVisible());
  });
  await test.step("2", async () => {
    const pageB = await (await newContext()).newPage();
    await signIn(pageB, userB);
    await pageB.goto("/#/event");
    await expect(pageB.getByRole("heading", { name: "Events" })).toBeVisible();
    // the page keeps a connection to watch events, so wait for the grid instead of the network
    await expect(pageB.getByRole("grid")).toBeVisible();
    await pageB.waitForTimeout(3000);
    await check.ui(() => expect(eventRows(pageB, ws.name)).toHaveCount(0));
  });
});

test("EVT-01 events of a workspace", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "evt01");

  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/event");
    await check.ui(() => expect(eventRows(page, ws.name).first()).toBeVisible());
  });
});

test("EVT-02 event detail dialog", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "evt02");

  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/event");
    await eventRows(page, ws.name).first().click();
    const dialog = page.getByRole("dialog");
    await check.ui(async () => {
      await expect(dialog.getByLabel("Object.Name", { exact: true })).toHaveValue(new RegExp(ws.name));
      await expect(dialog.getByLabel("Object.Namespace", { exact: true })).toHaveValue(`cosmo-user-${userA.name}`);
      await expect(dialog.getByLabel("Reason", { exact: true })).not.toHaveValue("");
    });
  });
});

test("EVT-03 new events in the header", async ({ page, users }) => {
  // a new user: the events of the workspaces of the other tests would light the dot too
  const user = users.create("evt03");
  const bell = page.getByTestId("NotificationsIcon");

  await test.step("1", () => signIn(page, user));
  const ws = createWorkspace(user.name, "evt03");
  try {
    await test.step("2", () =>
      // a red dot on the bell (not the count)
      check.ui(() =>
        expect(bell.locator("xpath=..").locator(".MuiBadge-dot:not(.MuiBadge-invisible)")).toBeVisible({
          timeout: 60 * 1000,
        })
      )
    );
    await test.step("3", async () => {
      await bell.click();
      await check.ui(() =>
        expect(page.getByRole("menuitem").filter({ hasText: `${ws.name}-workspace` }).first()).toBeVisible()
      );
    });
  } finally {
    deleteWorkspace(ws);
  }
});

test("EVT-06 events of the resources of a workspace are linked to the workspace", async ({
  page,
  userA,
  workspaces,
}) => {
  const ws = await workspaces.create(userA, "evt06");
  // the kinds of the resources of the workspace, whose events the dashboard links with their labels
  const kinds = ["Deployment", "ReplicaSet", "Pod"];

  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/event");
    // The dashboard links an event to its workspace when it lists the event, and returns the link from the next list
    // on: an event listed for the first time has no link. Refresh the list until all the kinds are linked.
    await check.ui(() =>
      expect(async () => {
        await page.getByRole("button", { name: "Refresh" }).click();
        for (const kind of kinds) {
          const row = page.getByRole("row").filter({ hasText: `${kind}/${ws.name}-workspace` }).first();
          await expect(row.getByRole("gridcell").filter({ hasText: new RegExp(`^${ws.name}$`) })).toBeVisible({
            timeout: 3 * 1000,
          });
        }
      }).toPass({ timeout: 60 * 1000 })
    );
    await check.cluster(() =>
      waitFor(`the events of ${kinds.join(", ")} of ${ws.name} linked to it`, () => {
        type Event = {
          regarding: { kind: string; name: string };
          metadata: { annotations?: Record<string, string> };
        };
        const events: Event[] = JSON.parse(
          kubectl(["get", "events.events.k8s.io", "-n", userNamespace(userA.name), "-o", "json"])
        ).items;
        for (const kind of kinds) {
          const ofKind = events.filter(
            (e) => e.regarding.kind === kind && e.regarding.name.startsWith(`${ws.name}-workspace`)
          );
          expect(ofKind.length, `events of the ${kind}`).toBeGreaterThan(0);
          for (const e of ofKind) {
            expect(e.metadata.annotations?.["cosmo-workspace.github.io/instance"], `an event of ${kind}`).toBe(
              ws.name
            );
          }
        }
        return true;
      }, 60 * 1000)
    );
  });
});
