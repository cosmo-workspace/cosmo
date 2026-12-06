import { Page } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import {
  upsertNetworkRule,
  userNamespace,
  waitRunning,
  waitSharedWith,
  waitStopped,
  waitURL,
  workspaceURLs,
} from "../lib/cosmoctl";
import { kubectl } from "../lib/kube";
import { statusOf, waitRouted } from "../lib/http";
import {
  clickWorkspaceMenu,
  expandNetworkRules,
  expectNotification,
  expectSignInPage,
  expectStatus,
  openWorkspaceMenu,
  expectWhoami,
  signIn,
  whoami,
  workspaceCard,
} from "../lib/ui";

/** add a network rule for the port from the workspace card */
async function addNetworkRule(
  page: Page,
  wsName: string,
  port: number,
  opts: { public?: boolean; shareWith?: string[]; hostPrefix?: string; path?: string } = {}
) {
  const table = await expandNetworkRules(page, wsName);
  await table.getByTestId("AddTwoToneIcon").click();

  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("Port Number").fill(String(port));
  if (opts.hostPrefix || opts.path) {
    await dialog.getByRole("button", { name: "openHttpOptions" }).click();
    if (opts.hostPrefix) await dialog.getByLabel("Custom Host Prefix").fill(opts.hostPrefix);
    if (opts.path) await dialog.getByLabel("HTTP Path").fill(opts.path);
  }
  if (opts.public) {
    await selectAccessMode(page, "Public");
  }
  for (const user of opts.shareWith ?? []) {
    await dialog.getByText("Allowed users").locator("..").getByRole("button").click();
    const input = dialog.getByLabel("User name");
    await input.fill(user);
    await input.locator("..").getByRole("button").click();
    await expect(dialog.getByRole("button", { name: user })).toBeVisible();
  }
  await dialog.getByRole("button", { name: "ADD" }).click();
}

/**
 * expect that the dialog is closed and the rule is listed, and return its URL.
 * A rule without a custom host prefix is served on "port<number>-...".
 */
async function expectRuleListed(page: Page, wsName: string, hostPrefix: string): Promise<string> {
  await expect(page.getByRole("dialog")).toBeHidden();
  const table = await expandNetworkRules(page, wsName);
  const link = table.getByRole("link", { name: new RegExp(`^https://${hostPrefix}-`) });
  // The URL is shown after the controller-manager writes it to the status of the workspace: the dashboard reads the
  // workspace again every 6 seconds until all the rules have URLs, for 2 minutes. The default wait (10 seconds) is
  // short when the controller-manager is busy.
  await expect(link).toBeVisible({ timeout: 60 * 1000 });
  return (await link.getAttribute("href"))!;
}

async function selectAccessMode(page: Page, mode: "Public" | "Private") {
  await page.getByRole("dialog").getByRole("combobox").click();
  await page.getByRole("option").filter({ hasText: mode }).click();
}

/** the row of the network rule whose URL starts with the prefix */
async function ruleRow(page: Page, wsName: string, urlPrefix: string) {
  const table = await expandNetworkRules(page, wsName);
  return table.getByRole("row").filter({ has: page.getByRole("link", { name: new RegExp(`^${urlPrefix}`) }) });
}

/** the status code of the URL, polled until it matches */
async function expectStatusCode(url: string, status: number) {
  await expect.poll(() => statusOf(url), { timeout: 60 * 1000 }).toBe(status);
}

test("NET-01 workspace URL without signing in", async ({ userA, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "net01");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", async () => {
    const anonymous = await (await newContext()).newPage();
    await anonymous.goto(url);
    await check.access(() => expect(anonymous).toHaveURL(/\/\/dashboard\..*#\/signin/));
    await check.access(() => expect(anonymous.locator("body")).not.toContainText(whoami.marker));
  });
});

test("NET-02 workspace URL of another user", async ({ page, userA, userB, workspaces }) => {
  const ws = await workspaces.create(userA, "net02");
  const url = await waitURL(ws, /^https:\/\/main-/);

  await test.step("1", () => signIn(page, userB));
  await test.step("2", async () => {
    const res = await page.goto(url);
    await check.access(() => expect(res?.status()).toBe(403));
    await check.access(() => expect(page.locator("body")).not.toContainText(whoami.marker));
  });
});

test("NET-03 add a network rule", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "net03");
  let url = "";

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await addNetworkRule(page, ws.name, 8081);
    url = await check.ui(() => expectRuleListed(page, ws.name, "port8081"));
  });
  await test.step("3", () => check.access(() => expectWhoami(page, url, { name: "sub", user: userA.name })));
});

test("NET-04 add a network rule with a custom host prefix", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "net04");
  let url = "";

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await addNetworkRule(page, ws.name, 8081, { hostPrefix: "custom" });
    url = await check.ui(async () => {
      const u = await expectRuleListed(page, ws.name, "custom");
      expect(u).toMatch(/^https:\/\/custom-net04-/);
      return u;
    });
  });
  await test.step("3", () => check.access(() => expectWhoami(page, url, { name: "sub", user: userA.name })));
});

test("NET-05 add a network rule with an HTTP path", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "net05");
  let url = "";

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await addNetworkRule(page, ws.name, 8081, { path: "/sub" });
    url = await check.ui(async () => {
      const u = await expectRuleListed(page, ws.name, "port8081");
      expect(u).toMatch(/^https:\/\/port8081-net05-.*\/sub$/);
      return u;
    });
  });
  await test.step("3", () => check.access(() => expectWhoami(page, `${url}/foo`, { name: "sub", user: userA.name })));
  await test.step("4", () => check.access(() => expectStatusCode(new URL("/", url).toString(), 404)));
});

test("NET-06 add a public network rule", async ({ page, userA, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "net06");
  let url = "";

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await addNetworkRule(page, ws.name, 8081, { public: true });
    url = await check.ui(async () => {
      const u = await expectRuleListed(page, ws.name, "port8081");
      await expect(
        (await expandNetworkRules(page, ws.name)).getByRole("row").filter({ hasText: u }).getByTestId("PublicOutlinedIcon")
      ).toBeVisible();
      return u;
    });
  });
  await test.step("3", async () => {
    const anonymous = await (await newContext()).newPage();
    await check.access(() => expectWhoami(anonymous, url, { name: "sub" }));
  });
});

test("NET-07 share a network rule with another user", async ({ page, userA, userB, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "net07");
  let sharedURL = "";
  const pageB = await (await newContext()).newPage();
  const card = workspaceCard(pageB, ws.name);

  await test.step("1", async () => {
    await signIn(page, userA);
    await addNetworkRule(page, ws.name, 8081, { shareWith: [userB.name] });
    sharedURL = await check.ui(() => expectRuleListed(page, ws.name, "port8081"));
  });
  await test.step("2", async () => {
    await waitSharedWith(userB.name, ws);
    await signIn(pageB, userB);
    await check.ui(async () => {
      await expect(card.getByText(`shared by ${userA.name}`)).toBeVisible();
      await expect(card.getByText("readonly", { exact: true })).toBeVisible();
    });
    await check.ui(async () => {
      const table = await expandNetworkRules(pageB, ws.name);
      await expect(table.getByRole("link")).toHaveCount(1);
      await expect(table.getByRole("link")).toHaveAttribute("href", sharedURL);
    });
  });
  await test.step("3", () =>
    check.ui(async () => {
      // user B cannot start or stop it: the whole menu is disabled
      await expect(card.getByRole("button").filter({ has: pageB.getByTestId("MoreVertTwoToneIcon") })).toBeDisabled();
      await card.getByText(ws.name, { exact: true }).click();
      await expect(pageB.getByRole("dialog")).toBeHidden();
    })
  );
  await test.step("4", () => check.access(() => expectWhoami(pageB, sharedURL, { name: "sub" })));
});

test("NET-08 user shared the main rule can start and stop", async ({ page, userA, userB, workspaces }) => {
  const ws = await workspaces.create(userA, "net08");
  upsertNetworkRule(ws, 8080, { hostPrefix: "main", shareWith: [userB.name] });
  const mainURL = await waitURL(ws, /^https:\/\/main-/);
  await waitSharedWith(userB.name, ws);
  const card = workspaceCard(page, ws.name);

  await test.step("1", async () => {
    await signIn(page, userB);
    await check.ui(async () => {
      await expect(card.getByText(`shared by ${userA.name}`)).toBeVisible();
      await expect(card.getByText("readonly", { exact: true })).toHaveCount(0);
    });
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
    await check.ui(() => expectStatus(page, ws.name, "Running"));
    await check.cluster(() => waitRunning(ws));
    await check.access(() => expectWhoami(page, mainURL, { name: "main" }));
  });
});

test("NET-09 shared user cannot delete the workspace", async ({ page, userA, userB, workspaces }) => {
  const ws = await workspaces.create(userA, "net09");
  upsertNetworkRule(ws, 8080, { hostPrefix: "main", shareWith: [userB.name] });
  await waitSharedWith(userB.name, ws);

  await test.step("1", async () => {
    await signIn(page, userB);
    await openWorkspaceMenu(page, ws.name);
    await check.ui(async () => {
      await expect(page.getByRole("menuitem", { name: "Manage Delete Policy..." })).toBeDisabled();
      await expect(page.getByRole("menuitem", { name: "Remove workspace..." })).toBeDisabled();
    });
  });
});

test("NET-10 URL not shared with the user", async ({ page, userA, userB, workspaces }) => {
  const ws = await workspaces.create(userA, "net10");
  upsertNetworkRule(ws, 8081, { shareWith: [userB.name] });
  const mainURL = await waitURL(ws, /^https:\/\/main-/);
  const sharedURL = await waitURL(ws, /^https:\/\/port8081-/);
  await waitRouted(sharedURL);

  await test.step("1", async () => {
    await signIn(page, userB);
    await check.access(() => expectWhoami(page, sharedURL, { name: "sub" }));
  });
  await test.step("2", async () => {
    const res = await page.goto(mainURL);
    await check.access(async () => {
      expect(res?.status()).toBe(403);
      await expect(page.locator("body")).not.toContainText(whoami.marker);
    });
  });
});

test("NET-11 change a public rule to private", async ({ page, userA, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "net11");
  upsertNetworkRule(ws, 8081, { public: true });
  const url = await waitURL(ws, /^https:\/\/port8081-/);
  await waitRouted(url);

  await test.step("1", async () => {
    await signIn(page, userA);
    await (await ruleRow(page, ws.name, "https://port8081-")).getByTestId("EditTwoToneIcon").click();
    await selectAccessMode(page, "Private");
    await page.getByRole("dialog").getByRole("button", { name: "UPDATE" }).click();
    await check.ui(() => expect(page.getByRole("dialog")).toBeHidden());
  });
  await test.step("2", async () => {
    const anonymous = await (await newContext()).newPage();
    await check.access(() =>
      expect(async () => {
        await anonymous.goto(url);
        await expectSignInPage(anonymous);
      }).toPass({ timeout: 60 * 1000 })
    );
  });
});

test("NET-12 remove a user from a shared rule", async ({ page, userA, userB, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "net12");
  upsertNetworkRule(ws, 8081, { shareWith: [userB.name] });
  const url = await waitURL(ws, /^https:\/\/port8081-/);
  await waitRouted(url);
  const pageB = await (await newContext()).newPage();

  await test.step("1", async () => {
    await signIn(page, userA);
    await (await ruleRow(page, ws.name, "https://port8081-")).getByTestId("EditTwoToneIcon").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("button", { name: userB.name }).getByTestId("CancelIcon").click();
    await dialog.getByRole("button", { name: "UPDATE" }).click();
    await check.ui(() => expect(dialog).toBeHidden());
  });
  await test.step("2", async () => {
    await signIn(pageB, userB);
    await check.ui(async () => {
      // the list is loaded: user B has no other workspaces
      await expect(pageB.getByText("No Workspaces found.")).toBeVisible();
      await expect(workspaceCard(pageB, ws.name)).toHaveCount(0);
    });
  });
  await test.step("3", () =>
    check.access(() =>
      expect(async () => {
        const res = await pageB.goto(url);
        expect(res?.status()).toBe(403);
      }).toPass({ timeout: 60 * 1000 })
    )
  );
});

test("NET-13 change the port of a network rule", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "net13");
  upsertNetworkRule(ws, 8081, { hostPrefix: "custom" });
  await waitRouted(await waitURL(ws, /^https:\/\/custom-/));
  let url = "";

  await test.step("1", async () => {
    await signIn(page, userA);
    await (await ruleRow(page, ws.name, "https://custom-")).getByTestId("EditTwoToneIcon").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("Port Number").fill("8080");
    await dialog.getByRole("button", { name: "UPDATE" }).click();
    url = await check.ui(async () => {
      await expect(dialog).toBeHidden();
      const row = await ruleRow(page, ws.name, "https://custom-");
      await expect(row).toContainText("8080");
      return (await row.getByRole("link").getAttribute("href"))!;
    });
  });
  await test.step("2", () => check.access(() => expectWhoami(page, url, { name: "main" })));
});

test("NET-14 delete a network rule", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "net14");
  upsertNetworkRule(ws, 8081);
  const url = await waitURL(ws, /^https:\/\/port8081-/);
  await waitRouted(url);

  await test.step("1", async () => {
    await signIn(page, userA);
    await (await ruleRow(page, ws.name, "https://port8081-")).getByTestId("DeleteTwoToneIcon").click();
    await page.getByRole("dialog").getByRole("button", { name: "DELETE" }).click();
    await check.ui(async () => expect(await ruleRow(page, ws.name, "https://port8081-")).toHaveCount(0));
    await check.access(() => expectStatusCode(url, 404));
  });
});

test("NET-16 add a network rule with the same host prefix", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "net16");
  upsertNetworkRule(ws, 8081, { hostPrefix: "dup" });
  await waitURL(ws, /^https:\/\/dup-/);

  await test.step("1", async () => {
    await signIn(page, userA);
    await addNetworkRule(page, ws.name, 8080, { hostPrefix: "dup" });
    await check.ui(async () => {
      await expectNotification(page, "duplicate network rules");
      await expect(page.getByRole("dialog")).toBeVisible();
    });
    await check.cluster(() => expect(workspaceURLs(ws).filter((u) => u.startsWith("https://dup-"))).toHaveLength(1));
  });
});

test("NET-17 sharing headers sent by the browser", async ({ page, userA, userB, workspaces, newContext }) => {
  const ws = await workspaces.create(userA, "net17");
  const mainURL = await waitURL(ws, /^https:\/\/main-/);
  const sharingHeader = { [`X-Cosmo-UserName-${userB.name}`]: "1" };
  // whoami shows the request headers in the canonical form (X-Cosmo-Username-...)
  const sharingHeaderShown = new RegExp(`x-cosmo-username-${userB.name}:`, "i");

  await test.step("1", () => signIn(page, userB));
  await test.step("2", async () => {
    await page.setExtraHTTPHeaders(sharingHeader);
    const res = await page.goto(mainURL);
    await check.access(async () => {
      expect(res?.status()).toBe(403);
      await expect(page.locator("body")).not.toContainText(whoami.marker);
    });
  });
  await test.step("3", async () => {
    const pageA = await (await newContext()).newPage();
    await signIn(pageA, userA);
    await pageA.setExtraHTTPHeaders(sharingHeader);
    await check.access(async () => {
      await expectWhoami(pageA, mainURL, { name: "main", user: userA.name });
      await expect(pageA.locator("body")).not.toContainText(sharingHeaderShown);
    });
  });
});

test("NET-18 a rule with a path on the host of another rule", async ({ page, userA, workspaces }) => {
  const ws = await workspaces.create(userA, "net18");
  const mainURL = await waitURL(ws, /^https:\/\/main-/);
  upsertNetworkRule(ws, 8081, { hostPrefix: "main", path: "/api" });
  const apiURL = await waitURL(ws, /^https:\/\/main-.*\/api$/);

  await test.step("1", () => signIn(page, userA));
  await test.step("2", async () => {
    await check.cluster(() => {
      const ir = JSON.parse(
        kubectl(["get", "ingressroutes.traefik.io", "-n", userNamespace(ws.owner), ws.name, "-o", "json"])
      );
      const routes: { match: string; priority?: number }[] = ir.spec.routes;
      expect(routes.find((r) => r.match.includes("PathPrefix(`/api`)"))).toBeDefined();
      expect(routes.map((r) => r.priority)).toEqual(routes.map(() => undefined));
    });
    // `/api/`, not `/api`: whoami answers `/api` itself with JSON
    await check.access(() => expectWhoami(page, `${apiURL}/`, { name: "sub", user: userA.name }));
  });
  await test.step("3", () => check.access(() => expectWhoami(page, mainURL, { name: "main", user: userA.name })));
});
