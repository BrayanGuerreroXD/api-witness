import AxeBuilder from "@axe-core/playwright";
import { expect, type Locator, type Page, test } from "@playwright/test";

const folder = "test-results/access";
const sections = ["Overview", "API", "Scenarios", "Runs", "Settings"];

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

/** Reaches a control with Tab alone and fails if it cannot be reached. */
async function tabTo(page: Page, target: Locator, back = false) {
  await expect(target).toBeVisible();
  for (let i = 0; i < 200; i++) {
    if (await target.evaluate((element) => element === document.activeElement)) return;
    await page.keyboard.press(back ? "Shift+Tab" : "Tab");
  }
  throw new Error(`Tab never reached ${target}`);
}

async function press(page: Page, target: Locator, key = "Enter") {
  await tabTo(page, target);
  await page.keyboard.press(key);
}

const nav = (page: Page, name: string) =>
  page.getByRole("navigation", { name: "Sections" }).getByRole("button", { name });
const button = (page: Page, name: string | RegExp) =>
  page.getByRole("button", { name, exact: true });
const openProject = (page: Page) => page.getByRole("button", { name: /^users-mvc/ }).click();

for (const colorScheme of ["light", "dark"] as const) {
  for (const state of ["empty", "error", "loading"]) {
    test(`TestAC_DK_5_${state} states have no serious issue in ${colorScheme}`, async ({
      page,
    }) => {
      test.setTimeout(90_000);
      await page.emulateMedia({ colorScheme });
      await page.goto(`/?fake=${state}`);
      await audit(page, `${state} picker`);
      if (state === "empty") return; // no project: the picker is the whole window
      await openProject(page);
      for (const section of sections) {
        await nav(page, section).click();
        await audit(page, `${state} ${section}`);
      }
    });
  }

  test(`TestAC_DK_5_investigation states have no serious issue in ${colorScheme}`, async ({
    page,
  }) => {
    test.setTimeout(90_000);
    await page.emulateMedia({ colorScheme, reducedMotion: "reduce" });
    for (const outcome of ["", "rejected"]) {
      await page.goto(`/?fake=${outcome}`);
      // The window reopens the last project; start at the picker again.
      await page.evaluate(() => localStorage.clear());
      await page.reload();
      await openProject(page);
      await nav(page, "API").click();
      await page.getByRole("option", { name: /^GET \/api\/users 1 gap$/ }).click();
      await button(page, "Investigate").click();
      await expect(page.getByRole("region", { name: "What happens" })).toBeVisible();
      await audit(page, "consent");
      await page.screenshot({ path: `${folder}/consent-${colorScheme}.png` });
      await button(page, "Accept and investigate").click();
      await expect(button(page, "Stop investigation")).toBeVisible();
      await audit(page, "investigating");
      await expect(page.getByRole("dialog")).toBeVisible();
      await audit(page, `verdict ${outcome}`);
      await page.screenshot({ path: `${folder}/verdict-${outcome || "accepted"}.png` });
      if (outcome) continue;
      await button(page, "View trace").click();
      await expect(page.locator(".cm-cited").last()).toBeVisible();
      await audit(page, "trace");
      await page.screenshot({ path: `${folder}/trace-${colorScheme}.png` });
    }
  });
}

test("TestAC_DK_5_every flow works with the keyboard alone", async ({ page }) => {
  test.setTimeout(120_000);
  await page.goto("/");
  await press(page, page.getByRole("button", { name: /^users-mvc/ }));

  // Investigate a gap and read its trace.
  await press(page, nav(page, "API"));
  await tabTo(page, page.getByRole("searchbox"));
  await page.keyboard.press("ArrowDown");
  await expect(page.getByRole("heading", { level: 1 })).toContainText("/api/users");
  await press(page, button(page, "Investigate"));
  await press(page, button(page, "Accept and investigate"));
  await press(page, button(page, "View trace"));
  await expect(page.getByRole("region", { name: "Links" })).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByRole("dialog")).toBeHidden();

  // Write a scenario, save it and run it.
  await press(page, nav(page, "Scenarios"));
  await press(page, button(page, "New scenario"));
  await tabTo(page, page.getByLabel("Scenario name"));
  await page.keyboard.type("Keyboard only");
  await press(page, page.getByRole("checkbox", { name: "POST /api/users" }), "Space");
  await press(page, button(page, "Create"));
  await press(page, button(page, "Save"));
  await expect(page.getByText("Unsaved changes")).toBeHidden();
  await press(page, button(page, "Run"));
  await press(page, button(page, "Send these requests"));
  await expect(page.getByRole("region", { name: "Timeline" })).toBeVisible();

  // Export, then approve a draft.
  await press(page, nav(page, "Scenarios"));
  await press(page, button(page, "Export to Postman"));
  await press(page, button(page, "Write files"));
  await expect(page.getByRole("region", { name: "Files written" })).toBeVisible();
  await page.keyboard.press("Escape");
  const list = page.getByRole("list", { name: "Scenarios" });
  await tabTo(page, list.locator("button[tabindex='0']"));
  await page.keyboard.press("Home");
  await page.keyboard.press("ArrowDown");
  await press(page, button(page, "Approve draft"));
  await expect(button(page, "Approve draft")).toBeHidden();

  // Decide the request of an agent and change a setting.
  await press(page, page.getByRole("button", { name: /^Approvals/ }));
  await tabTo(page, page.getByLabel(/to approve$/));
  await page.keyboard.type("K7Q2");
  await press(page, button(page, "Approve run"));
  await expect(page.getByRole("region", { name: "Timeline" })).toBeVisible();
  await press(page, nav(page, "Settings"));
  await press(page, button(page, "New environment"));
  await tabTo(page, page.getByLabel("Environment name"));
  await page.keyboard.type("staging");
  await press(page, button(page, "Save environment"));
  await expect(button(page, "Edit staging")).toBeVisible();
});

test("focus returns to the control that opened a dialog", async ({ page }) => {
  await page.goto("/");
  await openProject(page);
  const approvals = page.getByRole("button", { name: /^Approvals/ });
  await approvals.focus();
  await page.keyboard.press("Enter");
  await page.keyboard.press("Escape");
  await expect(approvals).toBeFocused();
});
