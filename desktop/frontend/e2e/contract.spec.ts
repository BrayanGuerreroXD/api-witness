import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

/** No serious or critical issue of the WCAG 2.2 A and AA rules (AC-DK-5). */
async function audit(page: Page, state: string) {
  const { violations } = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa", "best-practice"])
    .analyze();
  const serious = violations
    .filter((v) => v.impact === "serious" || v.impact === "critical")
    .map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`);
  expect(serious, state).toEqual([]);
}

for (const colorScheme of ["light", "dark"] as const) {
  test(`TestAC_DK_5_the contract comparison has no serious issue in ${colorScheme}`, async ({
    page,
  }) => {
    await page.emulateMedia({ colorScheme });
    await page.setViewportSize({ width: 960, height: 492 });
    await page.goto("/");
    await page.getByRole("button", { name: /^users-mvc/ }).click();
    await page
      .getByRole("navigation", { name: "Sections" })
      .getByRole("button", { name: "API" })
      .click();
    await page.getByRole("button", { name: "Compare with OpenAPI" }).click();
    await audit(page, "no contract");
    await page.getByLabel("OpenAPI file").fill("openapi.yaml");
    await page.keyboard.press("Enter");
    await expect(page.getByRole("region", { name: "Different (1)" })).toBeVisible();
    await audit(page, "report");
    // Nothing runs past the small window.
    const overflow = await page.evaluate(
      () => document.documentElement.scrollWidth - window.innerWidth,
    );
    expect(overflow).toBeLessThanOrEqual(0);
    await page.screenshot({ path: `test-results/access/contract-${colorScheme}.png` });
  });
}

test("TestAC_DK_5_a cut comparison has no serious issue", async ({ page }) => {
  await page.setViewportSize({ width: 960, height: 492 });
  await page.goto("/?fake=large");
  await page.getByRole("button", { name: /^users-mvc/ }).click();
  await page
    .getByRole("navigation", { name: "Sections" })
    .getByRole("button", { name: "API" })
    .click();
  await page.getByRole("button", { name: "Compare with OpenAPI" }).click();
  await expect(page.getByRole("button", { name: /^Show more/ }).first()).toBeVisible();
  await audit(page, "cut report");
});
