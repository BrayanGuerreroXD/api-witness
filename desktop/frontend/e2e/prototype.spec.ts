import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

const folder = "test-results/screens";

/** No serious or critical accessibility issue (AC-DK-5). */
async function audit(page: Page, screen: string) {
  const { violations } = await new AxeBuilder({ page }).analyze();
  const serious = violations
    .filter((v) => v.impact === "serious" || v.impact === "critical")
    .map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`);
  expect(serious, screen).toEqual([]);
}

for (const colorScheme of ["light", "dark"] as const) {
  test(`TestAC_DK_5_walks every screen in the ${colorScheme} theme`, async ({ page }) => {
    test.setTimeout(120_000); // every screen is audited and captured
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto("/");

    const nav = page.getByRole("navigation", { name: "Sections" });
    const open = (name: string) => nav.getByRole("button", { name }).click();
    const button = (name: string | RegExp) => page.getByRole("button", { name, exact: true });
    const capture = async (name: string) => {
      await audit(page, name);
      await page.screenshot({ path: `${folder}/${name}-${colorScheme}.png` });
    };
    const dialog = page.getByRole("dialog");
    const closeDialog = async () => {
      await page.keyboard.press("Escape");
      await expect(dialog).toBeHidden();
    };

    await capture("01-picker");
    await page.getByRole("button", { name: /^users-mvc/ }).click();
    await expect(page.getByRole("region", { name: "Next action" })).toBeVisible();
    await capture("02-overview");

    await open("API");
    await page.getByRole("option", { name: /^POST \/api\/users$/ }).click();
    await button("409").click();
    await expect(page.locator(".cm-cited").first()).toContainText("existsByEmail");
    await capture("03-api");
    await button("Gaps without an operation (1)").click();
    await page.getByRole("button", { name: /UserService\.java:31-33$/ }).click();
    await capture("04-gaps");

    await open("Scenarios");
    await button("status is 201").click();
    await capture("05-scenario");
    await button("Edit").click();
    await capture("06-editor");
    await button("Steps").click();
    await button("YAML").click();
    await capture("07-yaml");
    await button("Run").click();
    await expect(dialog.getByRole("button", { name: "Send these requests" })).toBeVisible();
    await capture("08-run-plan");
    await closeDialog();
    await button("Export to Postman").click();
    await button("Write files").click();
    await capture("09-export");
    await closeDialog();
    await button("New scenario").click();
    await capture("10-new-scenario");
    await closeDialog();
    await page.getByRole("button", { name: /Reject a duplicate email/ }).click();
    await capture("11-draft");

    await open("Runs");
    await expect(page.getByRole("region", { name: "Diagnosis" })).toBeVisible();
    await capture("12-run-failure");

    await page.getByRole("button", { name: /^Approvals/ }).click();
    await expect(dialog.getByText(/fetch-user: body name/)).toBeVisible();
    await capture("13-approvals");
    await closeDialog();

    await open("Settings");
    await button("Edit local").click();
    await capture("14-settings");
  });
}

test("the main path works with the keyboard alone and at the smallest window", async ({ page }) => {
  await page.setViewportSize({ width: 1024, height: 700 });
  await page.goto("/");

  const press = async (name: string | RegExp) => {
    await page.getByRole("button", { name }).first().focus();
    await page.keyboard.press("Enter");
  };
  await press(/^users-mvc/);
  const nav = page.getByRole("navigation", { name: "Sections" });
  await nav.getByRole("button", { name: "API" }).focus();
  await page.keyboard.press("Enter");
  await page.getByRole("searchbox").focus();
  for (let i = 0; i < 3; i++) await page.keyboard.press("ArrowDown");
  await expect(page.getByRole("heading", { level: 1 })).toContainText("/api/users/{id}");
  await press("404");
  await expect(page.locator(".cm-cited").first()).toContainText("NOT_FOUND");

  // No column of a fact table may be squeezed to a few letters.
  const widths = await page
    .locator("main tbody tr > *")
    .evaluateAll((cells) => cells.map((cell) => cell.clientWidth));
  expect(Math.min(...widths)).toBeGreaterThanOrEqual(56);

  await nav.getByRole("button", { name: "Scenarios" }).focus();
  await page.keyboard.press("Enter");
  await press(/^Edit$/);
  await page.getByLabel("Name", { exact: true }).focus();
  await page.keyboard.type("!");
  await page.keyboard.press("Control+s");
  await expect(page.getByText("Unsaved changes")).toBeHidden();
  await press(/^Run$/);
  await press("Send these requests");
  await expect(page.getByRole("region", { name: "Timeline" })).toBeVisible();

  const overflow = await page.evaluate(() => document.body.scrollWidth - window.innerWidth);
  expect(overflow).toBeLessThanOrEqual(0);
  await page.screenshot({ path: `${folder}/15-runs-1024.png` });
});
