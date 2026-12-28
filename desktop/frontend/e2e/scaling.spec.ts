import { expect, type Page, test } from "@playwright/test";

const folder = "test-results/scaling";

/** The smallest window of the spec (DK-15), in the pixels of the page. */
const viewport = { width: 1024, height: 700 };

/** Nothing sticks out of the window, and no text is cut without a way to it. */
async function fits(page: Page, screen: string) {
  const problems = await page.evaluate(() => {
    const out: string[] = [];
    const root = document.documentElement;
    if (root.scrollWidth > innerWidth) out.push(`page scrolls: ${root.scrollWidth}`);
    for (const element of document.querySelectorAll<HTMLElement>(
      document.querySelector("dialog[open]")
        ? "dialog[open] button, dialog[open] h2, dialog[open] h3"
        : "header button, header span, nav button, main button, main h1, main h2",
    )) {
      const box = element.getBoundingClientRect();
      if (box.width <= 1 || element.closest(".sr-only")) continue;
      const style = getComputedStyle(element);
      const cut = element.scrollWidth > element.clientWidth + 1 && style.overflow === "hidden";
      // Truncated text is allowed only with its full text in a title.
      if (cut && !element.closest("[title]")) out.push(`cut: ${element.textContent}`);
      // A control in view must not lie under something else.
      const x = box.left + box.width / 2;
      const y = box.top + box.height / 2;
      if (element.matches("button") && x < innerWidth && y > 0 && y < innerHeight) {
        const top = document.elementFromPoint(x, y);
        const scroller = element.closest(".overflow-auto")?.getBoundingClientRect();
        const inView = !scroller || (y > scroller.top && y < scroller.bottom);
        if (inView && top && !element.contains(top)) out.push(`covered: ${element.textContent}`);
      }
      if (box.right > innerWidth + 1) out.push(`outside: ${element.textContent}`);
    }
    return out;
  });
  expect(problems, screen).toEqual([]);
}

async function walk(page: Page, name: string) {
  await page.goto("/");
  await fits(page, "picker");
  await page.getByRole("button", { name: /^users-mvc/ }).click();
  const nav = page.getByRole("navigation", { name: "Sections" });
  for (const section of ["Overview", "API", "Scenarios", "Runs", "Settings"]) {
    await nav.getByRole("button", { name: section }).click();
    await page.waitForTimeout(150);
    await page.screenshot({ path: `${folder}/${name}-${section}.png` });
    await fits(page, section);
  }
  await page.getByRole("button", { name: /^Approvals/ }).click();
  await page.screenshot({ path: `${folder}/${name}-Approvals.png` });
  await fits(page, "Approvals");
}

for (const scale of [1, 1.5, 2]) {
  test.describe(`Windows scaling ${scale * 100}%`, () => {
    test.use({ viewport, deviceScaleFactor: scale });
    test("fits the smallest window", async ({ page }) => walk(page, `scale-${scale * 100}`));
  });
}

test.describe("text at 200%", () => {
  test.use({ viewport });
  test("fits the smallest window", async ({ page }) => {
    await page.addInitScript(() => {
      addEventListener("DOMContentLoaded", () => {
        document.documentElement.style.fontSize = "200%";
      });
    });
    await walk(page, "text-200");
  });
});
