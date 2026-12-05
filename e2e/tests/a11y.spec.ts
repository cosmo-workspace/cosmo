import AxeBuilder from "@axe-core/playwright";
import { Page } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import { signIn, workspaceCard } from "../lib/ui";

/** Check the page with axe. Violations of the impact "serious" or "critical" fail the test. */
async function checkA11y(page: Page, name: string) {
  // The loading indicator of the dashboard (a Backdrop with a CircularProgress) fades out after a page is loaded.
  // Wait until it is hidden, so the result does not depend on the timing (#918).
  await expect(page.locator(".MuiBackdrop-root:has(.MuiCircularProgress-root)")).toBeHidden();
  const results = await new AxeBuilder({ page }).analyze();
  const violations = results.violations
    .filter((v) => v.impact === "serious" || v.impact === "critical")
    .map((v) => `${v.id} (${v.impact}): ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`);
  expect(violations, `accessibility violations on ${name}`).toEqual([]);
}

test("A11Y-01 sign in page", async ({ page }) => {
  await test.step("1", async () => {
    await page.goto("/#/signin");
    await expect(page.getByLabel("User ID")).toBeVisible();
    await check.ui(() => checkA11y(page, "the sign in page"));
  });
});

test("A11Y-02 workspace page and the create workspace dialog", async ({ page, userA, workspaces }) => {
  await workspaces.create(userA, "a11y02", { running: false });
  const card = workspaceCard(page, "a11y02");

  await test.step("1", async () => {
    await signIn(page, userA);
    await expect(card).toBeVisible();
    await check.ui(() => checkA11y(page, "the workspace page"));
  });
  await test.step("2", async () => {
    // the card may be expanded by default
    for (const name of ["Network Rules", "Events"]) {
      const toggle = card.getByRole("button", { name });
      if ((await toggle.getAttribute("aria-expanded")) !== "true") await toggle.click();
      await expect(toggle).toHaveAttribute("aria-expanded", "true");
    }
    await expect(card.getByRole("table")).toBeVisible();
    await expect(card.getByRole("grid")).toBeVisible();
    await check.ui(() => checkA11y(page, "the network rules and the events of a workspace"));
  });
  await test.step("3", async () => {
    await page.getByRole("button", { name: "Create Workspace" }).click();
    await page.getByRole("dialog").getByRole("combobox", { name: "Template" }).click();
    // axe finds a low contrast of the options while the menu fades in
    await expect(page.locator(".MuiMenu-paper")).toHaveCSS("opacity", "1");
    await check.ui(() => expect(page.getByRole("option", { name: "e2e-whoami", exact: true })).toBeVisible());
    await check.ui(() => checkA11y(page, "the create workspace dialog"));
  });
});

test("A11Y-03 users page", async ({ page, admin }) => {
  await test.step("1", async () => {
    await signIn(page, admin);
    await page.goto("/#/user");
    // wait for the users, so that the loading indicator is not opened after the check of it
    await expect(page.getByRole("gridcell").first()).toBeVisible();
    await check.ui(() => checkA11y(page, "the users page"));
  });
});

test("A11Y-04 events page and templates page", async ({ page, userA }) => {
  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/event");
    await expect(page.getByRole("heading", { name: "Events" })).toBeVisible();
    await check.ui(() => checkA11y(page, "the events page"));
  });
  await test.step("2", async () => {
    await page.goto("/#/template");
    await expect(page.getByRole("grid")).toBeVisible();
    await check.ui(() => checkA11y(page, "the templates page"));
  });
});
