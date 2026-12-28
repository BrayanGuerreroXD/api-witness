import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

const folder = "test-results/prototype";

/** No serious or critical accessibility issue (AC-DK-5). */
async function audit(page: Page, screen: string) {
  const { violations } = await new AxeBuilder({ page }).analyze();
  const serious = violations
    .filter((v) => v.impact === "serious" || v.impact === "critical")
    .map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`);
  expect(serious, screen).toEqual([]);
}

for (const colorScheme of ["light", "dark"] as const) {
  test(`TestAC_DK_5_walks the prototype in the ${colorScheme} theme`, async ({ page }) => {
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width: 1280, height: 800 });
    await page.goto("/");

    const nav = page.getByRole("navigation", { name: "Sections" });
    const open = (name: string) => nav.getByRole("button", { name }).click();
    const capture = async (name: string) => {
      await audit(page, name);
      await page.screenshot({ path: `${folder}/${name}-${colorScheme}.png` });
    };

    await capture("00-picker");
    await page.getByRole("button", { name: /^users-mvc/ }).click();
    await expect(page.getByRole("region", { name: "Next action" })).toBeVisible();
    await capture("01-overview");

    await open("API");
    await page.getByRole("option", { name: /^POST \/api\/users$/ }).click();
    await page.getByRole("button", { name: "409" }).click();
    await expect(page.locator(".cm-cited").first()).toContainText("existsByEmail");
    await capture("02-api");

    await page.getByRole("option", { name: /^GET \/api\/users 1 gap$/ }).click();
    await page.getByRole("button", { name: "PageResponse<UserResponse>.items" }).first().click();
    await capture("03-api-gap-and-trace");

    await open("Scenarios");
    await page.getByRole("button", { name: "status is 201" }).click();
    await capture("04-scenario-steps");
    await page.getByRole("button", { name: "YAML", exact: true }).click();
    await capture("05-scenario-yaml");
    await page.getByRole("button", { name: /Reject a duplicate email/ }).click();
    await capture("06-scenario-draft");

    await open("Runs");
    await expect(page.getByRole("region", { name: "Diagnosis" })).toBeVisible();
    await capture("07-run-failure");

    await page.getByRole("button", { name: /^Approvals/ }).click();
    await capture("08-approvals");
    await page.keyboard.press("Escape");
    await expect(page.getByRole("dialog")).toBeHidden();

    await open("Settings");
    await capture("09-settings");
  });
}

test("the main path works with the keyboard alone and at the smallest window", async ({ page }) => {
  await page.setViewportSize({ width: 1024, height: 700 });
  await page.goto("/");

  await page.getByRole("button", { name: /^users-mvc/ }).focus();
  await page.keyboard.press("Enter");
  const nav = page.getByRole("navigation", { name: "Sections" });
  await nav.getByRole("button", { name: "API" }).focus();
  await page.keyboard.press("Enter");
  await page.getByRole("searchbox").focus();
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowDown");
  await page.keyboard.press("ArrowDown");
  await expect(page.getByRole("heading", { level: 1 })).toContainText("/api/users/{id}");
  await page.getByRole("button", { name: "404" }).focus();
  await page.keyboard.press("Enter");
  await expect(page.locator(".cm-cited").first()).toContainText("NOT_FOUND");

  // No column of a fact table may be squeezed to a few letters.
  const widths = await page
    .locator("main tbody tr > *")
    .evaluateAll((cells) => cells.map((cell) => cell.clientWidth));
  expect(Math.min(...widths)).toBeGreaterThanOrEqual(56);

  const overflow = await page.evaluate(() => document.body.scrollWidth - window.innerWidth);
  expect(overflow).toBeLessThanOrEqual(0);
  await page.screenshot({ path: `${folder}/10-api-1024.png` });
});
