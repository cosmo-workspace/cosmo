import AxeBuilder from "@axe-core/playwright";
import { Page, TestInfo } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import { signIn, workspaceCard } from "../lib/ui";

/**
 * Check the page with axe. Violations of the impact "serious" or "critical"
 * fail the test, except the known ones.
 *
 * The known violations are issues of COSMO (or of MUI). Some of them depend on the data on the page
 * (e.g. the chips of the status), so a known violation that is not found does not fail the test:
 * it is reported as an annotation ("fixed"), and is removed from the list when it is fixed.
 */
async function checkA11y(page: Page, testInfo: TestInfo, name: string, known: string[]) {
  // The loading indicator of the dashboard (a Backdrop with a CircularProgress) fades out after a page is loaded,
  // and axe finds the progress bar in it while it fades out. Wait until it is hidden, so the result does not
  // depend on the timing (#918). So axe does not check the progress bar of the loading indicator, which has no
  // accessible name (aria-progressbar-name) like the one in the status chips of the workspaces.
  await expect(page.locator(".MuiBackdrop-root:has(.MuiCircularProgress-root)")).toBeHidden();
  const results = await new AxeBuilder({ page }).analyze();
  const violations = results.violations.filter((v) => v.impact === "serious" || v.impact === "critical");
  const ids = violations.map((v) => v.id);

  const unknown = violations
    .filter((v) => !known.includes(v.id))
    .map((v) => `${v.id} (${v.impact}): ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`);
  expect(unknown, `new accessibility violations on ${name}`).toEqual([]);
  const fixed = known.filter((id) => !ids.includes(id));
  if (fixed.length) {
    testInfo.annotations.push({ type: "fixed", description: `${name}: ${fixed.join(", ")} not found` });
  }
}

// known violations, as of the version 1.0.0-rc8
const known = {
  /** icon buttons without an accessible name (e.g. the menu button of the header) */
  buttonName: "button-name",
  /** MUI DataGrid */
  gridChildren: "aria-required-children",
  /** chips of the status */
  contrast: "color-contrast",
  /**
   * the spinner in the status chip of a workspace that is not Running, Stopped or in an error (and whose
   * progress is 100 or less). A11Y-02 finds it only while its workspace is still starting.
   */
  progressbarName: "aria-progressbar-name",
  /** tooltips on elements without a role (e.g. "Collapse all") */
  prohibitedAttr: "aria-prohibited-attr",
  /** the select of the template type */
  inputFieldName: "aria-input-field-name",
};

test("A11Y-01 sign in page", async ({ page }, testInfo) => {
  await test.step("1", async () => {
    await page.goto("/#/signin");
    await expect(page.getByLabel("User ID")).toBeVisible();
    await check.ui(() => checkA11y(page, testInfo, "the sign in page", [known.buttonName]));
  });
});

test("A11Y-02 workspace page and the create workspace dialog", async ({ page, userA, workspaces }, testInfo) => {
  await workspaces.create(userA, "a11y02", { running: false });

  await test.step("1", async () => {
    await signIn(page, userA);
    await expect(workspaceCard(page, "a11y02")).toBeVisible();
    await check.ui(() =>
      checkA11y(page, testInfo, "the workspace page", [
        known.buttonName,
        known.contrast,
        known.progressbarName,
        known.prohibitedAttr,
      ])
    );
  });
  await test.step("2", async () => {
    await page.getByRole("button", { name: "Create Workspace" }).click();
    await page.getByRole("dialog").getByRole("combobox", { name: "Template" }).click();
    await expect(page.getByRole("option").first()).toBeVisible();
    // known issue not found by axe: the accessible name of a template option is its description
    await check.ui(() => checkA11y(page, testInfo, "the create workspace dialog", [known.buttonName, known.contrast]));
  });
});

test("A11Y-03 users page", async ({ page, admin }, testInfo) => {
  await test.step("1", async () => {
    await signIn(page, admin);
    await page.goto("/#/user");
    // wait for the users, so that the loading indicator is not opened after the check of it
    await expect(page.getByRole("gridcell").first()).toBeVisible();
    await check.ui(() =>
      checkA11y(page, testInfo, "the users page", [known.buttonName, known.gridChildren, known.contrast])
    );
  });
});

test("A11Y-04 events page and templates page", async ({ page, userA }, testInfo) => {
  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/event");
    await expect(page.getByRole("heading", { name: "Events" })).toBeVisible();
    await check.ui(() =>
      checkA11y(page, testInfo, "the events page", [known.buttonName, known.gridChildren, known.contrast])
    );
  });
  await test.step("2", async () => {
    await page.goto("/#/template");
    await expect(page.getByRole("grid")).toBeVisible();
    await check.ui(() =>
      checkA11y(page, testInfo, "the templates page", [
        known.buttonName,
        known.gridChildren,
        known.inputFieldName,
        known.prohibitedAttr,
      ])
    );
  });
});
