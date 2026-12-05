import { Page } from "@playwright/test";
import { expect, test } from "../fixtures";
import { check } from "../lib/check";
import { signIn } from "../lib/ui";

/** the template names in the create workspace dialog */
async function templateOptions(page: Page): Promise<string[]> {
  await page.getByRole("button", { name: "Create Workspace" }).click();
  const dialog = page.getByRole("dialog");
  await dialog.getByRole("combobox", { name: "Template" }).click();
  await expect(page.getByRole("option").first()).toBeVisible();
  const options = await page.getByRole("option").allInnerTexts();
  await page.keyboard.press("Escape");
  return options.map((o) => o.split("\n")[0].trim());
}

/** the row of the template on the templates page */
const templateRow = (page: Page, name: string) =>
  page.getByRole("row").filter({ has: page.getByText(name, { exact: true }) });

test("TPL-03 template only for a role", async ({ page, userA, groupMember, newContext }) => {
  await test.step("1", async () => {
    await signIn(page, userA);
    const options = await templateOptions(page);
    await check.ui(() => {
      expect(options).toContain("e2e-whoami");
      expect(options).not.toContain("e2e-restricted");
    });
  });
  await test.step("2", async () => {
    const pageM = await (await newContext()).newPage();
    await signIn(pageM, groupMember);
    const options = await templateOptions(pageM);
    await check.ui(() => expect(options).toContain("e2e-restricted"));
  });
});

test("TPL-01 templates page", async ({ page, userA }) => {
  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/template");
    // the columns are the name, the description, the available roles and the dependencies
    const row = templateRow(page, "e2e-whoami");
    await check.ui(async () => {
      await expect(row.getByRole("gridcell", { name: "whoami workspace for E2E tests" })).toBeVisible();
      await expect(row.getByRole("gridcell", { name: "all" })).toBeVisible();
      const headers = (await page.getByRole("columnheader").allInnerTexts()).map((v) => v.trim()).filter((v) => v);
      expect(headers).toEqual(["Name", "Description", "Available UserRoles", "Dependencies"]);
    });
    // templates for other roles are not listed (TPL-03)
    await check.ui(() => expect(templateRow(page, "e2e-restricted")).toHaveCount(0));
  });
});

test("TPL-02 user addon templates for admin", async ({ page, admin }) => {
  await test.step("1", async () => {
    await signIn(page, admin);
    await page.goto("/#/template");
    await page.getByRole("combobox").filter({ hasText: "WorkspaceTemplate" }).click();
    await page.getByRole("option", { name: "UserAddon" }).click();
    const row = templateRow(page, "e2e-addon");
    await check.ui(() => expect(row.getByRole("gridcell", { name: "user addon for E2E tests" })).toBeVisible());
  });
});

test("TPL-04 template that requires an addon", async ({ page, userA, users, newContext }) => {
  const withAddon = users.create("tpl04", { addons: ["e2e-addon"] });

  await test.step("1", async () => {
    await signIn(page, userA);
    const options = await templateOptions(page);
    await check.ui(() => expect(options).not.toContain("e2e-requires-addon"));
  });
  await test.step("2", async () => {
    const pageW = await (await newContext()).newPage();
    await signIn(pageW, withAddon);
    const options = await templateOptions(pageW);
    await check.ui(() => expect(options).toContain("e2e-requires-addon"));
  });
});

test("TPL-05 live manifest of a template", async ({ page, userA }) => {
  await test.step("1", async () => {
    await signIn(page, userA);
    await page.goto("/#/template");
    await templateRow(page, "e2e-whoami").click();
    const dialog = page.getByRole("dialog");
    await check.ui(async () => {
      await expect(dialog.getByRole("tab", { name: "Live Template" })).toBeVisible();
      await expect(dialog).toContainText("name: e2e-whoami");
    });
  });
});
