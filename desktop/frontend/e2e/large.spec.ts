import { expect, type Locator, type Page, test } from "@playwright/test";

/** Scrolls a list to its end in steps and returns the slowest frame in ms. */
const slowestFrame = (list: Locator) =>
  list.evaluate(async (element) => {
    let slowest = 0;
    let previous = performance.now();
    for (let i = 0; i < 60; i++) {
      element.scrollTop += element.scrollHeight / 60;
      await new Promise(requestAnimationFrame);
      const now = performance.now();
      slowest = Math.max(slowest, now - previous);
      previous = now;
    }
    return slowest;
  });

/** Time from a click until the locator shows. */
async function timed(page: Page, action: () => Promise<unknown>, shown: Locator) {
  const start = await page.evaluate(() => performance.now());
  await action();
  await expect(shown).toBeVisible();
  return (await page.evaluate(() => performance.now())) - start;
}

test("TestAC_DK_6_1000 operations and 5000 scenarios stay responsive", async ({ page }) => {
  await page.goto("/?fake=large");
  await page.getByRole("button", { name: /^users-mvc/ }).click();
  const nav = page.getByRole("navigation", { name: "Sections" });
  const times: Record<string, number> = {};

  times.operations = await timed(
    page,
    () => nav.getByRole("button", { name: "API" }).click(),
    page.getByRole("option", { name: "GET /api/items/0", exact: true }),
  );
  times.operationFilter = await timed(
    page,
    () => page.getByRole("searchbox").fill("items/999"),
    page.getByRole("option", { name: "GET /api/items/999", exact: true }),
  );
  times.operation = await timed(
    page,
    () => page.getByRole("option", { name: "GET /api/items/999", exact: true }).click(),
    page.getByRole("heading", { level: 1, name: /items\/999$/ }),
  );
  await page.getByRole("searchbox").fill("");
  times.operationFrame = await slowestFrame(page.getByRole("listbox"));

  times.scenarios = await timed(
    page,
    () => nav.getByRole("button", { name: "Scenarios" }).click(),
    page.getByText("5000 of 5000 scenarios"),
  );
  times.scenarioFilter = await timed(
    page,
    () => page.getByRole("searchbox").fill("Scenario 4321"),
    page.getByText("1 of 5000 scenarios"),
  );
  await page.getByRole("searchbox").fill("");
  const list = page.getByRole("list", { name: "Scenarios" }).locator("..");
  times.scenarioFrame = await slowestFrame(list);

  console.log(
    Object.entries(times)
      .map(([name, ms]) => `${name} ${Math.round(ms)} ms`)
      .join(", "),
  );
  for (const [name, ms] of Object.entries(times)) {
    expect(ms, name).toBeLessThan(name.endsWith("Frame") ? 200 : 1000);
  }
});

test("TestAC_DK_6_a comparison of thousands of statements stays responsive", async ({ page }) => {
  await page.goto("/?fake=large");
  await page.getByRole("button", { name: /^users-mvc/ }).click();
  await page
    .getByRole("navigation", { name: "Sections" })
    .getByRole("button", { name: "API" })
    .click();
  const times: Record<string, number> = {};
  const group = page.getByRole("region", { name: "Only in code (1265)" });

  times.comparison = await timed(
    page,
    () => page.getByRole("button", { name: "Compare with OpenAPI" }).click(),
    group,
  );
  await expect(group.getByRole("listitem")).toHaveCount(20);
  times.more = await timed(
    page,
    () => group.getByRole("button", { name: "Show more (1245 hidden)" }).click(),
    group.getByRole("button", { name: "Show more (1225 hidden)" }),
  );
  const scroller = page.getByRole("heading", { name: "OpenAPI comparison" }).locator("../..");
  times.comparisonFrame = await slowestFrame(scroller);

  console.log(
    Object.entries(times)
      .map(([name, ms]) => `${name} ${Math.round(ms)} ms`)
      .join(", "),
  );
  for (const [name, ms] of Object.entries(times)) {
    expect(ms, name).toBeLessThan(name.endsWith("Frame") ? 200 : 1000);
  }
});
