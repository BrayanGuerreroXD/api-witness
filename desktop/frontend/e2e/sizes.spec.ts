import AxeBuilder from "@axe-core/playwright";
import { expect, type Page, test } from "@playwright/test";

const folder = "test-results/sizes";

/** The usable window on a 1920 × 1080 laptop at 150% and 200%, and the minimum. */
const sizes = [
  { width: 1280, height: 672 },
  { width: 960, height: 492 },
  { width: 800, height: 480 },
];

/** No sideways scrolling, every button reachable, no serious audit finding. */
async function check(page: Page, screen: string) {
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - innerWidth);
  expect(overflow, screen).toBeLessThanOrEqual(0);

  const root = (await page.getByRole("dialog").count()) ? "dialog[open]" : "body";
  const unreachable = await page.locator(`${root} button:not(:disabled)`).evaluateAll((buttons) => {
    const bad: string[] = [];
    for (const button of buttons as HTMLElement[]) {
      // Rows of a windowed list outside its view are built ahead of scrolling.
      if (button.closest("[aria-setsize], [role=listbox]")) continue;
      button.scrollIntoView({ block: "center", inline: "center" });
      const box = button.getBoundingClientRect();
      if (box.width <= 1) continue;
      const hit = document.elementFromPoint(box.left + box.width / 2, box.top + box.height / 2);
      if (!hit || !button.contains(hit)) bad.push(button.textContent || button.ariaLabel || "?");
    }
    return bad;
  });
  expect(unreachable, screen).toEqual([]);

  const { violations } = await new AxeBuilder({ page }).analyze();
  const serious = violations
    .filter((v) => v.impact === "serious" || v.impact === "critical")
    .map((v) => `${v.id}: ${v.nodes.map((n) => n.target.join(" ")).join(", ")}`);
  expect(serious, screen).toEqual([]);
}

for (const size of sizes) {
  test(`TestDK_15_every screen and dialog fits ${size.width}x${size.height}`, async ({ page }) => {
    test.setTimeout(120_000);
    await page.setViewportSize(size);
    await page.goto("/");

    const button = (name: string | RegExp) => page.getByRole("button", { name, exact: true });
    const nav = (name: string) =>
      page.getByRole("navigation", { name: "Sections" }).getByRole("button", { name }).click();
    const look = async (name: string) => {
      await page.screenshot({ path: `${folder}/${size.width}-${name}.png` });
      await check(page, name);
    };
    const close = async () => {
      await page.keyboard.press("Escape");
      await expect(page.getByRole("dialog")).toBeHidden();
    };

    await look("picker");
    await page.getByRole("button", { name: /^users-mvc/ }).click();
    await expect(page.getByRole("region", { name: "Next action" })).toBeVisible();
    await look("overview");

    await nav("API");
    await page.getByRole("option", { name: /^GET \/api\/users 1 gap$/ }).click();
    await look("api");
    await button("Investigate").click();
    await expect(page.getByRole("region", { name: "What happens" })).toBeVisible();
    await look("investigate");
    await button("Accept and investigate").click();
    await expect(button("View trace")).toBeVisible();
    await look("verdict");
    await button("View trace").click();
    await expect(page.locator(".cm-cited").first()).toBeVisible();
    await look("trace");
    await close();

    await nav("Scenarios");
    await look("scenarios");
    await button("Edit").click();
    await look("editor");
    await page.getByLabel("Name", { exact: true }).fill("Changed");
    await nav("Runs");
    await look("unsaved");
    await button("Discard changes").click();

    await nav("Scenarios");
    await button("Run").click();
    await expect(button("Send these requests")).toBeVisible();
    await look("run-plan");
    await close();
    await button("Export to Postman").click();
    await button("Write files").click();
    await look("export");
    await close();
    await button("New scenario").click();
    await look("new-scenario");
    await close();
    await page.getByRole("button", { name: /Reject a duplicate email/ }).click();
    await button("Reject draft").click();
    await look("reject");
    await close();

    await nav("Runs");
    await expect(page.getByRole("region", { name: "Timeline" })).toBeVisible();
    await look("runs");
    await page.getByRole("button", { name: /^Approvals/ }).click();
    await expect(page.getByRole("dialog").getByRole("article")).toBeVisible();
    await look("approvals");
    await close();

    await nav("Settings");
    await button("Edit local").click();
    await look("settings");
    await button("Delete history").click();
    await look("delete-history");
  });
}
